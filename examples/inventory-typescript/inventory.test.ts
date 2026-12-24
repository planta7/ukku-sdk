import { withLease } from './lease.ts'
import assert from 'node:assert/strict'
import { once } from 'node:events'
import test from 'node:test'
import { inventoryServer } from './inventory.ts'

for (const [label, status, decision] of [
  ['allowed', 200, { valid: true }],
  ['missing key', 401, null],
  ['malformed', 401, null],
  ['duplicate', 401, null],
  ['wrong scope in signed HTTP 200 decision', 403, { valid: false, reason: 'wrong_scope' }],
  ['publishable key with inventory scope', 403, { valid: false, reason: 'key_kind_mismatch' }],
  ['expired snapshot', 403, { valid: false, reason: 'snapshot_expired' }],
  ['rate limited', 429, { valid: false, reason: 'rate_limited', rateLimit: '0', retryAfterSeconds: 5 }],
  ['validation unavailable', 503, null],
] as const) {
  test(label, async () => {
    let calls = 0
    let reads = 0
    await using server = inventoryServer(async request => {
      calls++
      assert.deepEqual(request, { apiKey: 'example', keyKind: 'secret', scope: 'inventory:read' })
      if (!decision) throw new Error('unavailable')
      return decision
    }, () => {
      reads++
      return []
    })
    server.listen(0, '127.0.0.1')
    await once(server, 'listening')
    const address = server.address()
    assert(address && typeof address !== 'string')
    const response = await fetch(`http://127.0.0.1:${address.port}/inventory?scope=other`, {
      headers: label === 'missing key' ? {} : {
        Authorization: label === 'duplicate' ? 'Bearer a, Bearer b' :
          label === 'malformed' ? 'Basic example' : 'Bearer example',
      },
    })
    assert.equal(response.status, status)
    assert.equal(await response.text(), status === 200 ? '{"items":[]}' : '')
    assert.equal(calls, status === 401 ? 0 : 1)
    assert.equal(reads, status === 200 ? 1 : 0)
    if (status === 429) {
      assert.equal(response.headers.get('Retry-After'), '5')
      assert.equal(response.headers.get('RateLimit'), '0')
    }
  })
}

test('failed lease prevents readiness and closes client', async () => {
  const events: string[] = []
  await assert.rejects(withLease({
    async ensureLease() { throw new Error('lease unavailable') },
    async maintainLease() { events.push('renew') },
    async release() { events.push('release') },
    close() { events.push('close') },
  }, async () => { events.push('listen') }), /lease unavailable/)
  assert.deepEqual(events, ['close'])
})

test('drain before ending renewal and releasing the lease', async () => {
  const events: string[] = []
  await withLease({
    async ensureLease() { events.push('ensure') },
    async maintainLease({ signal }) {
      events.push('maintain')
      await once(signal, 'abort')
      events.push('stop')
    },
    async release() { events.push('release') },
    close() { events.push('close') },
  }, async () => { events.push('drain') })
  assert.deepEqual(events, ['ensure', 'maintain', 'drain', 'stop', 'release', 'close'])
})

test('catalog uses the browser origin and direct peer, and never reads stock', async () => {
  let reads = 0
  await using server = inventoryServer(async request => {
    assert.equal(request.keyKind, 'publishable')
    assert.equal(request.scope, 'catalog:read')
    assert.equal(request.clientIP, '127.0.0.1')
    if (request.origin !== 'https://shop.example') return { valid: false, reason: 'origin_denied' }
    if (request.apiKey === 'limited') return { valid: false, reason: 'ip_rate_limited' }
    return { valid: true }
  }, () => { reads++; return [] })
  server.listen(0, '127.0.0.1')
  await once(server, 'listening')
  const address = server.address()
  assert(address && typeof address !== 'string')
  for (const [origin, key, status] of [
    ['', 'example', 403], ['https://other.example', 'example', 403],
    ['https://shop.example', 'example', 200], ['https://shop.example', 'limited', 429],
  ] as const) {
    const response: Response = await fetch(`http://127.0.0.1:${address.port}/catalog?scope=inventory:read`, {
      headers: { Authorization: 'Bearer ' + key, 'X-Forwarded-For': '192.0.2.1', ...(origin && { Origin: origin }) },
    })
    assert.equal(response.status, status)
    assert.equal(await response.text(), status === 200 ? '{"items":[{"sku":"pen"}]}' : '')
  }
  assert.equal(reads, 0)
})
