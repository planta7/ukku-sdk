# ukku SDK examples

To adapt an example with the [ukku-integration skill](https://ukku.io/SKILL.md),
choose a [starter prompt](https://ukku.io/docs/ai)
and describe the operation you want to protect.

## List products

Use the [Control SDK](control/README.md) to list products for your selected
organization in [Go](control/README.md#go), [TypeScript](control/README.md#typescript),
[Java](control/README.md#java), [Kotlin](control/README.md#kotlin), [Rust](control/README.md#rust) or [.NET](control/README.md#net).

## Check an API key

Each example runs on a trusted server. Choose a language and use the same commands
for online validation or [offline validation with Outpost](#use-outpost).

| Language | Example | SDK |
| --- | --- | --- |
| [Go](inventory-go/README.md) | HTTP service | `github.com/planta7/ukku-sdk/runtime` |
| [TypeScript](inventory-typescript/README.md) | Node.js HTTP service | `@ukku/runtime` |
| [Python](inventory-python/README.md) | HTTP service | `ukku-runtime` |
| [C++](inventory-cpp/README.md) | CSV export | `ukku-runtime` for Conan |
| [Java](inventory-jvm/README.md#java) | CSV export | `io.ukku:runtime` |
| [Kotlin](inventory-jvm/README.md#kotlin) | CSV export | `io.ukku:runtime` |
| [Rust](inventory-rust/README.md) | CSV export | `ukku-runtime` |
| [.NET](inventory-dotnet/README.md) | CSV export | `Ukku.Runtime` |

### Prepare a sandbox

Add both scopes to the product and license. [Issue two API keys](https://ukku.io/docs/api-keys)
on the active deployment. Keep the keys in separate files outside the repository.

| Operation | Key | Scope | Result |
| --- | --- | --- | --- |
| Inventory | Secret | `inventory:read` | Product codes and quantities |
| Catalog | Publishable | `catalog:read` | Product codes only |

For the HTTP examples, allow `https://shop.example` on the catalog key to try the
origin check below. The command-line examples have no browser origin or client IP.
Use a separate catalog key without those restrictions for them. Leave one-time
authorization optional for these reads.

Follow the [activation steps](https://ukku.io/docs/example) to prepare a private
directory with `license.json`, `enrollment.pem` and a separate Ed25519 key at
`replica-a/instance.pem`. The license needs `runtime-instances:enroll`,
`runtime-instances:renew` and `api-keys:validate`. Keep the replica ID, instance
key and writable `replica-a/lease.json` together across restarts. Give each
running copy its own replica.

### Validate online

Get the public response keys from your ukku administrator through an authenticated
channel separate from the validation service. Save the JSON in a trusted file. Set
`UKKU_RUNTIME_RESPONSE_JWKS` to its contents before starting the example.
Restart after a key rotation.

```sh
export UKKU_EXAMPLE_BUNDLE_DIR=/srv/ukku/inventory
export UKKU_RUNTIME_INSTANCE_ID=replica-a
export UKKU_VALIDATOR_URL=https://api.ukku.io
export UKKU_RUNTIME_RESPONSE_JWKS="$(cat /srv/ukku/online-response.jwks)"
```

### Use Outpost

Use the activated license and enrollment key for your offline deployment.
Ask the operator to [configure Outpost](https://ukku.io/docs/outpost) with a
matching signed snapshot. Obtain the output of `ukku-outpost response-jwks`
from the trusted host through a secure channel. Use the exact HTTPS origin
for that installation.

```sh
export UKKU_EXAMPLE_BUNDLE_DIR=/srv/ukku/inventory-offline
export UKKU_RUNTIME_INSTANCE_ID=replica-a
export UKKU_VALIDATOR_URL=https://outpost.example.com
export UKKU_RUNTIME_RESPONSE_JWKS="$(cat /srv/ukku/outpost-response.jwks)"
```

Refresh the snapshot before it expires. If Outpost is unavailable or the response
cannot be verified, the example withholds the data. It never switches to online validation.

### Call the HTTP service

Start one service, then run these requests from a second terminal. Keep the secret
key on the calling server. The examples listen on loopback. Use HTTPS for remote clients.

```sh
printf 'Authorization: Bearer %s\n' "$(cat /secure/client/consumer.key)" |
  curl -i -H @- http://127.0.0.1:8080/inventory

printf 'Authorization: Bearer %s\n' "$(cat /secure/client/catalog.key)" |
  curl -i -H @- -H 'Origin: https://shop.example' http://127.0.0.1:8080/catalog
```

Expect 200 for both requests. Remove the Origin header with the origin restriction
in place and expect 403. A publishable key on `/inventory` also returns 403, even
if it has the inventory scope. A missing key returns 401, a rate limit returns 429
and a failed validation call returns 503.

## Advanced example

### Approve one export

A signed-in user selects inventory records and approves an export. Your server
checks that the user can access those records, then asks ukku for a one-time
token. The user has 60 seconds to start that export.

Choose a language to try the example with sample approvals. You can run
the checks without a sandbox.

| Language | Example | Instructions |
| --- | --- | --- |
| Go | [exports.go](inventory-go/exports.go) | [Go checks](inventory-go/README.md#approve-one-export) |
| TypeScript | [exports.ts](inventory-typescript/exports.ts) | [Node.js checks](inventory-typescript/README.md#approve-one-export) |
| Python | [exports.py](inventory-python/exports.py) | [Python checks](inventory-python/README.md#approve-one-export) |
| C++ | [exports.hpp](inventory-cpp/exports.hpp) | [C++ checks](inventory-cpp/README.md#approve-one-export) |
| Java | [Exports.java](inventory-jvm/src/main/java/Exports.java) | [JVM checks](inventory-jvm/README.md#approve-one-export) |
| Kotlin | [Exports.kt](inventory-jvm/src/main/kotlin/Exports.kt) | [JVM checks](inventory-jvm/README.md#approve-one-export) |
| Rust | [src/exports.rs](inventory-rust/src/exports.rs) | [Rust checks](inventory-rust/README.md#approve-one-export) |
| .NET | [Exports.cs](inventory-dotnet/Exports.cs) | [.NET checks](inventory-dotnet/README.md#approve-one-export) |

To use [one-time authorization](https://ukku.io/docs/api-keys#approve-one-operation)
in your application, grant `exports:create` to the license and a separate
publishable key. Set the storefront’s allowed origin and select
**Require one-time authorization**.

1. After checking access, save the approved selection, user and consumer on
   the server under a unique export ID.
2. Call `POST /exports/authorize` with the publishable key in `X-API-Key`.
   The server checks the approval and returns a token with
   `Cache-Control: no-store`. Keep the token in memory and out of URLs and logs.
3. Call `POST /exports` with the same key and the token in `X-Export-Token`.
   The server checks ownership again and validates the token before starting
   the export. Use the export ID to prevent duplicate jobs.

Use HTTPS for both requests. Pass the browser’s `Origin` header and the client
address your server verified to ukku. Limit approval requests per user. If a response
is lost, check the export’s status before requesting another token.
