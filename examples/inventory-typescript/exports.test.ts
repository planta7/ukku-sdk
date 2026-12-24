import assert from 'node:assert/strict'
import { once } from 'node:events'
import { createServer } from 'node:http'
import test from 'node:test'
import { exportHandler } from './exports.ts'

test('only the owner can redeem a current approval for the same export', async () => {
  let user: string | undefined
  let job = { id: 'export-1', ownerId: 'owner', consumerId: 'store' }
  let now = 0
  let checks = 0
  let queued = 0
  const tokens = new Map<string, { id: string, expires: number }>()
  await using server = createServer(exportHandler({
    async validate(input) {
      checks++
      assert.equal(input.keyKind, 'publishable')
      assert.equal(input.apiKey, 'example')
      assert.equal(input.scope, 'exports:create')
      assert.equal(input.consumerId, 'store')
      assert.equal(input.clientIP, '127.0.0.1')
      if (input.origin !== 'https://shop.example') return { valid: false, reason: 'origin_denied' }
      if (now === 1) return { valid: false, reason: 'ip_rate_limited', retryAfterSeconds: 2 }
      if (input.issueAuthorizationSeconds) {
        assert.equal(input.issueAuthorizationSeconds, 60)
        assert.equal(input.authorizationToken, undefined)
        const token = 'sample-' + checks
        tokens.set(token, { id: input.operationId!, expires: now + 60 })
        return { valid: false, reason: 'authorization_issued', authorization_token: token }
      }
      if (input.authorizationToken === 'timeout') throw new Error('Unavailable')
      const token = input.authorizationToken!
      const approval = tokens.get(token)
      if (!approval || approval.expires <= now || approval.id !== input.operationId) {
        return { valid: false, reason: 'authorization_invalid' }
      }
      tokens.delete(token)
      return { valid: true, reason: 'valid' }
    },
  }, {
    async authenticate() { return user },
    async approvedExport() { return job },
    async enqueueOnce(id) { assert.equal(id, 'export-1'); queued++ },
  }))
  server.listen(0, '127.0.0.1')
  await once(server, 'listening')
  const address = server.address()
  assert(address && typeof address !== 'string')
  const url = `http://127.0.0.1:${address.port}/exports`
  async function send(approve: boolean, token = '', origin = 'https://shop.example') {
    const response = await fetch(url + (approve ? '/authorize' : ''), {
      method: 'POST',
      headers: { 'X-API-Key': 'example', 'X-Export-Token': token, 'X-Forwarded-For': '192.0.2.1',
        ...(origin && { Origin: origin }) },
    })
    assert.equal(response.headers.get('Cache-Control'), 'no-store')
    return response
  }
  async function issue() {
    const response = await send(true)
    assert.equal(response.status, 200)
    const result = await response.json() as { token: string }
    return result.token
  }

  assert.equal((await send(true)).status, 401)
  user = 'other'
  assert.equal((await send(true)).status, 403)
  user = 'owner'
  assert.equal((await send(true, '', '')).status, 403)
  assert.equal((await send(true, '', 'null')).status, 403)
  job = { ...job, consumerId: '' }
  assert.equal((await send(true)).status, 403)
  job = { ...job, consumerId: 'store' }
  assert.equal((await send(false)).status, 403)
  assert.equal(checks, 0)
  assert.equal((await send(true, '', 'https://other.example')).status, 403)
  now = 1
  const limited = await send(true)
  assert.equal(limited.status, 429)
  assert.equal(limited.headers.get('Retry-After'), '2')
  now = 3
  const expired = await issue()
  now += 60
  assert.equal((await send(false, expired)).status, 403)
  const token = await issue()
  job = { ...job, id: 'export-2' }
  assert.equal((await send(false, token)).status, 403)
  job = { ...job, id: 'export-1' }
  user = 'other'
  assert.equal((await send(false, token)).status, 403)
  user = 'owner'
  assert.equal((await send(false, 'timeout')).status, 503)
  assert.equal(queued, 0)
  assert.equal((await send(false, token)).status, 202)
  assert.equal((await send(false, token)).status, 403)
  assert.equal(queued, 1)
})
