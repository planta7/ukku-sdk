# Protect inventory reads and exports in Java and Kotlin

The two command-line programs check a key with the [ukku runtime SDK](https://ukku.io/docs/sdks)
before printing sample data. The export handlers show how to approve a
single job in an authenticated HTTPS application.

| Language | Command | Export handlers |
| --- | --- | --- |
| Java | [Inventory.java](src/main/java/Inventory.java) | [Exports.java](src/main/java/Exports.java) |
| Kotlin | [Inventory.kt](src/main/kotlin/Inventory.kt) | [Exports.kt](src/main/kotlin/Exports.kt) |

## Try the local checks

From this directory, use Gradle with JDK 17 or newer.

```sh
gradle check installDist
```

The [checks](src/exportChecks/kotlin/ExportChecks.kt) run both languages
with synthetic data. They exercise key and scope selection, denial,
unavailable validation, ownership, expiry, changed requests and concurrent
replays. No license, keys or running validator are needed for these checks.

## Set up the application

On the authenticated activation page, generate the enrollment key in the
browser and choose **Download ukku.json**. Mount this single private file
read-only on the backend. The same setup works online and with Outpost.
For Outpost, save `license.json` separately for **Export for Outpost** and
have the operator load a matching signed policy snapshot before testing.

Set the paths for your installation. Create the private state directory
with write access for the application only.

```sh
export UKKU_CREDENTIALS=/private/ukku/ukku.json
export UKKU_INSTANCE_ID=inventory-a
export UKKU_STATE_DIR=/private/ukku/state
export UKKU_EXAMPLE_BUNDLE_DIR=/private/ukku/keys
```

Keep a unique stable instance ID and persistent state for each replica.
Run one command at a time for that ID. The SDK restores the instance key,
obtains and renews the lease and releases it on close. Keep all private
files outside source control, prompts and logs.

By default, the SDK uses the approved HTTPS origin and response keys in
`ukku.json`. Leave URL and trust overrides unset. For a validator with a
private certificate authority, set `UKKU_VALIDATOR_CA_FILE` to a trusted
PEM CA bundle. Hostname and certificate verification stay enabled.

### Optional operator overrides

Set `UKKU_VALIDATOR_URL` only for an exact approved HTTPS origin. If a
new Outpost origin needs authorization, the operator runs
`ukku-outpost authorize-url LICENSE_ID URL` on the trusted server with
the active license version ID. Set `UKKU_VALIDATOR_APPROVAL` to the
output alongside that URL. Remove both settings to restore the default.

For manual response key provisioning or rotation, get public keys through
an authenticated channel separate from the validation service. Use your ukku
administrator's JSON online or the output of `ukku-outpost response-jwks`
on the trusted Outpost host. Offline pins must match the signed license.
Set `UKKU_RUNTIME_RESPONSE_JWKS` to that JSON and restart after changes.
Never obtain signing trust by discovery or switch modes after a failure.

## Run a command

Grant the scope to both the license and the corresponding consumer API
key. Save each key as plain text in `UKKU_EXAMPLE_BUNDLE_DIR` (defaults
to the current directory). Leave one-time authorization optional for
these reads. Use a separate command-line catalog key without browser
origin or per-IP restrictions.

| Command | File | Kind | Scope | Output |
| --- | --- | --- | --- | --- |
| `inventory` | `consumer.key` | Secret | `inventory:read` | SKU and quantity in CSV |
| `catalog` | `catalog.key` | Publishable | `catalog:read` | SKU only in CSV |
| `report` | `consumer.key` | Secret | `reports:read` | `{"report":"ready"}` |

```sh
java -cp 'build/install/inventory-jvm/lib/*' Inventory inventory
java -cp 'build/install/inventory-jvm/lib/*' InventoryKt catalog
java -cp 'build/install/inventory-jvm/lib/*' InventoryKt report
```

Both entry points accept all three commands. An authorized inventory
request prints `SKU,Quantity` followed by `A100,12`. Missing credentials,
a negative decision even on HTTP 200, lease failure and unavailable
validation produce a nonzero exit status and no data.

## Approve one export

Wire the handlers into an authenticated HTTPS application. Use a separate
publishable storefront key with its permitted origin and **Require one-time
authorization** enabled. Grant `exports:create` to the license and key.
Start one managed client before serving traffic. Use `Exports.ukku(client)`
in Java or `KotlinExports.ukku(client)` in Kotlin, a per-user approval
limiter and a queue callback. Drain requests before closing the client.

1. Check the user's access. Build the request from the authenticated user,
   a consumer from trusted state, `X-API-Key`, the actual `Origin` header
   and the verified client address. Call `save` with the approved SKU list.
   It copies the selection and creates a unique export ID.
2. On `POST /exports/authorize`, rebuild the request and call `authorize`
   with that ID. The SDK checks the issuance response and returns a token
   valid for 60 seconds. Send it with `Cache-Control: no-store`. Keep it
   in memory and out of logs and URLs. Issuance alone starts no job.
3. On `POST /exports`, recheck the session and rebuild the same request,
   including the original `X-API-Key`. Pass the ID and `X-Export-Token`
   to `export`. Only verified redemption reserves the job and calls the
   queue with the saved selection.

The sample keeps reservations in one process. In production, persist
selections and job status in a shared store, enforce a unique job per
export ID and reconcile queue failures. If a response is lost, check
the job's status before requesting another token.

For help adapting this project, use the [ukku integration skill](https://ukku.io/SKILL.md).
