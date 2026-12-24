import { createServer } from 'node:http'

type Validate = (request: {
  apiKey: string
  scope: string
  keyKind: 'secret' | 'publishable'
  origin?: string
  clientIP?: string
}) => Promise<{
  valid: boolean
  reason?: string
  rateLimit?: string
  retryAfterSeconds?: number
}>

function readInventory() {
  return [{ sku: 'pen', quantity: 24 }]
}

export function inventoryServer(validate: Validate, read = readInventory) {
  return createServer(async (req, res) => {
    res.setHeader('Cache-Control', 'no-store')
    const path = req.url?.split('?')[0]
    if (path !== '/inventory' && path !== '/catalog') return res.writeHead(404).end()
    if (req.method !== 'GET') return res.writeHead(405, { Allow: 'GET' }).end()
    const headers = req.headersDistinct.authorization
    const key = headers?.length === 1 && /^Bearer +([a-z0-9._~+\/-]+=*)$/i.exec(headers[0])?.[1]
    if (!key) {
      return res.writeHead(401, { 'WWW-Authenticate': 'Bearer' }).end()
    }

    try {
      if (path === '/catalog' && (req.headersDistinct.origin?.length ?? 0) > 1) return res.writeHead(400).end()
      const decision = path === '/catalog'
        ? await validate({
            apiKey: key, keyKind: 'publishable', scope: 'catalog:read',
            origin: req.headers.origin, clientIP: req.socket.remoteAddress,
          })
        : await validate({ apiKey: key, keyKind: 'secret', scope: 'inventory:read' })
      if (decision.rateLimit) res.setHeader('RateLimit', decision.rateLimit)
      if (decision.valid !== true) {
        const limited = decision.reason === 'rate_limited' || decision.reason === 'ip_rate_limited'
        if (limited && decision.retryAfterSeconds) {
          res.setHeader('Retry-After', String(decision.retryAfterSeconds))
        }
        return res.writeHead(limited ? 429 : 403).end()
      }
    } catch {
      return res.writeHead(503).end()
    }
    const items = path === '/catalog' ? [{ sku: 'pen' }] : read()
    res.writeHead(200, { 'Content-Type': 'application/json' }).end(JSON.stringify({ items }))
  })
}
