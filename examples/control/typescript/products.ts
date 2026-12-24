import { ControlClient } from '@ukku/control'

async function products() {
  const baseUrl = process.env.UKKU_CONTROL_URL
  const bearerToken = process.env.UKKU_OPERATOR_TOKEN
  const ukkuOrganization = process.env.UKKU_ORGANIZATION_ID
  if (!baseUrl || !bearerToken?.trim() || !ukkuOrganization?.trim()) throw new Error('Missing configuration')

  const client = new ControlClient({ baseUrl })
  const memberships = await client.listOrganizations({ bearerToken })
  if (!memberships.items?.some(org => org.id === ukkuOrganization && org.status === 'active')) {
    throw new Error('No active membership')
  }
  return client.listProducts({ ukkuOrganization, limit: 25 }, { bearerToken })
}

try {
  const page = await products()
  for (const product of page.items) console.log(product.slug)
} catch {
  console.error('Cannot list products. Check your session and administrator access to the selected organization.')
  process.exitCode = 1
}
