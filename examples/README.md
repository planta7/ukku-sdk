# ukku SDK examples

Start with the local checks in a project guide. They use synthetic inputs
and require no live credentials. Choose a runtime project to protect an
operation in your application, or [list products with Control](control/README.md)
to read organization resources from a trusted backend.

| Language | Runtime guide | Basic example |
| --- | --- | --- |
| Go | [Inventory and exports](inventory-go/README.md) | HTTP |
| TypeScript on Node.js | [Inventory and exports](inventory-typescript/README.md) | HTTP |
| Python | [Inventory and exports](inventory-python/README.md) | HTTP |
| C++ | [Inventory and exports](inventory-cpp/README.md) | Command line |
| Java | [Inventory and exports](inventory-jvm/README.md) | Command line |
| Kotlin | [Inventory and exports](inventory-jvm/README.md) | Command line |
| Rust | [Inventory and exports](inventory-rust/README.md) | Command line |
| C# on .NET | [Inventory and exports](inventory-dotnet/README.md) | Command line |

## Protect a read

Grant each scope to the license and to the corresponding API key. Keep
the key type and scope fixed in the backend code.

- **Inventory** requires a secret key with `inventory:read` and returns
  stock levels. Keep the key on a trusted server.
- **Catalog** requires a publishable key with `catalog:read` and returns
  product codes only. For browser traffic, validate the actual origin
  and verified client address on the server. Give the CLI a separate
  key without browser origin or per-IP restrictions.

Use `GET /inventory` or `GET /catalog` on the local HTTP service, or run
the `inventory` or `catalog` command for CSV output. Leave one-time
authorization optional for these reads. Only a verified positive decision
permits work. A successful HTTP response can still contain a denial.

## Start online or with Outpost

On the authenticated activation page, generate the enrollment key in the
browser and choose **Download ukku.json**. Mount this single private file
read-only on the application server. For offline activation, also save
`license.json` separately for **Export for Outpost**. Transfer the signed
snapshot to the operator. Keep `ukku.json` with the application.

Set `UKKU_CREDENTIALS` to the private file path, `UKKU_INSTANCE_ID` to a
stable unique replica ID and `UKKU_STATE_DIR` to private persistent
storage. Keep credentials, keys and replica state outside source control.
The managed SDK starts with a lease, renews while idle and releases on
close. Start once before serving traffic, drain in-flight work and close
the client on shutdown.

The SDK uses the approved HTTPS origin and response keys supplied by
activation. Online validation defaults to `https://api.ukku.io`. With
[Outpost](https://ukku.io/docs/outpost), the SDK verifies the signed
license and its allowed origins and keys before enrollment. Use the same
startup in both modes. Keep the license and signed policy snapshot current.
Stop on validation failure without switching providers.

### Optional origin and trust settings

Leave URL and trust settings unset for normal use. To change the origin,
set `UKKU_VALIDATOR_URL` to an exact approved HTTPS origin. For a new
Outpost origin, the operator runs `ukku-outpost authorize-url LICENSE_ID URL`
on the trusted host with the current license version ID. Set
`UKKU_VALIDATOR_APPROVAL` to the output alongside that URL and restart.
Remove both overrides to return to the default.

For manual setup or rotation, obtain the public response keys from your
ukku administrator through an authenticated channel separate from the validation service.
For Outpost, use the JSON from `ukku-outpost response-jwks` on the trusted
host and verify that the keys match the signed license. Set
`UKKU_RUNTIME_RESPONSE_JWKS` to the JSON and restart. Keep TLS certificate
and hostname verification enabled. Never bootstrap trust from discovery
or an unverified license.

## Approve one export

Each project also includes handlers for an authenticated HTTPS application.
Use a separate publishable key restricted to the storefront origin. Enable
**Require one-time authorization** and grant `exports:create` to the license
and key.

1. Authenticate the user, check access and save the approved inventory
   selection, user and trusted consumer under a unique export ID.
2. On `POST /exports/authorize`, check ownership, limit approvals per user
   and issue a 60-second authorization. Return only the token with
   `Cache-Control: no-store`. Keep it out of logs and URLs.
3. On `POST /exports`, recheck ownership and redeem `X-Export-Token` with
   the same `X-API-Key`, origin, consumer, scope and export ID. Start the
   saved job only after verified redemption. Enforce one job per ID in a
   durable shared store.

See the [SDK guide](https://ukku.io/docs/sdks) for package installation
and the [API key guide](https://ukku.io/docs/api-keys) for policy options.

For help adapting this project, use the [ukku integration skill](https://ukku.io/SKILL.md).
