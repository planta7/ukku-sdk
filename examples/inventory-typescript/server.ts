import { once } from 'node:events'
import { readFile } from 'node:fs/promises'
import { join } from 'node:path'
import { FileStateStore, loadSigner, RuntimeClient } from '@ukku/runtime'
import { inventoryServer } from './inventory.ts'
import { withLease } from './lease.ts'

function required(name: string) {
  const value = process.env[name]?.trim()
  if (!value) throw new ConfigurationError(`Missing ${name}`)
  return value
}

class ConfigurationError extends Error {}

async function start() {
  const bundle = required('UKKU_EXAMPLE_BUNDLE_DIR')
  const replica = join(bundle, 'replica-a')
  const validatorUrl = required('UKKU_VALIDATOR_URL')
  const origin = new URL(validatorUrl)
  if (origin.protocol !== 'https:' || origin.origin !== validatorUrl) {
    throw new ConfigurationError('UKKU_VALIDATOR_URL must be an HTTPS origin')
  }
  const port = Number(required('UKKU_EXAMPLE_PORT'))
  if (!Number.isInteger(port) || port < 1 || port > 65535) throw new ConfigurationError('Invalid UKKU_EXAMPLE_PORT')
  const caFile = process.env.UKKU_VALIDATOR_CA_FILE
  const instanceId = required('UKKU_RUNTIME_INSTANCE_ID')
  const client = await RuntimeClient.create({
    validatorUrl,
    ...(caFile && { tls: { ca: await readFile(caFile) } }),
    licenseFile: join(bundle, 'license.json'),
    enrollmentSigner: await loadSigner(join(bundle, 'enrollment.pem')),
    instanceSigner: await loadSigner(join(replica, 'instance.pem')),
    instanceId,
    state: new FileStateStore(join(replica, 'lease.json')),
  })

  const shutdown = new AbortController()
  const stop = () => shutdown.abort()
  process.on('SIGINT', stop)
  process.on('SIGTERM', stop)
  await withLease(client, async failure => {
    const signal = AbortSignal.any([failure, shutdown.signal])
    if (signal.aborted) return
    await using server = inventoryServer(request => client.validate(request))
    server.listen(port, '127.0.0.1')
    await once(server, 'listening')
    if (!signal.aborted) {
      console.log(`Inventory listening on http://127.0.0.1:${port}`)
      await once(signal, 'abort')
    }
  })
}

start().catch(error => {
  console.error(error instanceof ConfigurationError ? error.message : 'Inventory service failed. Check configuration, validator connectivity and lease state.')
  process.exitCode = 1
})
