import type { IncomingMessage, ServerResponse } from 'node:http'
import type { RuntimeClient } from '@ukku/runtime'

type ApprovedExport = { id: string, ownerId: string, consumerId: string }

type Application = {
  authenticate(request: IncomingMessage): Promise<string | undefined>
  approvedExport(userId: string): Promise<ApprovedExport | undefined>
  enqueueOnce(operationId: string): Promise<void>
}

export function exportHandler(client: Pick<RuntimeClient, 'validate'>, app: Application) {
  return async (req: IncomingMessage, res: ServerResponse) => {
    res.setHeader('Cache-Control', 'no-store')
    const approving = req.url === '/exports/authorize'
    if (req.method !== 'POST' || (!approving && req.url !== '/exports')) return res.writeHead(404).end()

    try {
      const user = await app.authenticate(req)
      if (!user) return res.writeHead(401).end()
      const job = await app.approvedExport(user)
      if (!job?.id || job.ownerId !== user || !job.consumerId) return res.writeHead(403).end()

      const keys = req.headersDistinct['x-api-key']
      const origins = req.headersDistinct.origin
      const clientIP = req.socket.remoteAddress
      if (keys?.length !== 1 || !keys[0]) return res.writeHead(401).end()
      if (origins?.length !== 1 || !origins[0] || origins[0] === 'null' || !clientIP) return res.writeHead(403).end()
      const tokens = req.headersDistinct['x-export-token']
      const authorizationToken = tokens?.length === 1 ? tokens[0] : undefined
      if (!approving && !authorizationToken) return res.writeHead(403).end()

      const decision = await client.validate({
        apiKey: keys[0], keyKind: 'publishable', scope: 'exports:create',
        origin: origins[0], clientIP, consumerId: job.consumerId, operationId: job.id,
        ...(approving ? { issueAuthorizationSeconds: 60 } : { authorizationToken }),
      })
      if (decision.reason === 'ip_rate_limited' || decision.reason === 'rate_limited') {
        if (decision.retryAfterSeconds) res.setHeader('Retry-After', decision.retryAfterSeconds)
        return res.writeHead(429).end()
      }
      if (approving) {
        if (decision.valid || decision.reason !== 'authorization_issued' || !decision.authorization_token) {
          return res.writeHead(403).end()
        }
        return res.writeHead(200, { 'Content-Type': 'application/json' })
          .end(JSON.stringify({ token: decision.authorization_token }))
      }
      if (!decision.valid) return res.writeHead(403).end()
      await app.enqueueOnce(job.id)
      return res.writeHead(202).end()
    } catch {
      return res.writeHead(503).end()
    }
  }
}
