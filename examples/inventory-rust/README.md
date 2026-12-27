# Inventory and one-time exports in Rust

The command in [src/main.rs](src/main.rs) checks access before printing stock,
product codes or a report. A separate pair of handlers in
[src/exports.rs](src/exports.rs) shows how an authenticated web application can
approve a single export.

## Build and test

Use a stable Rust toolchain with the 2024 edition. Cargo resolves
`ukku-runtime` 0.3.0 and Tokio 1.55.0 from crates.io. The command uses a
single-threaded Tokio runtime. Run these commands from this directory.

```sh
cargo build
cargo test
```

The tests use synthetic decisions and records. They run without a license,
a sandbox or a running validator. They cover reads, ownership checks, a
changed operation ID, expiry, failed validation and concurrent redemptions.

## Configure a protected read

On the authenticated activation page, generate an enrollment key and choose
**Download ukku.json**. Mount this private file read-only on the backend.
Give each replica a unique stable ID and private persistent storage. The
managed SDK creates the replica key and renews its lease until shutdown.
Keep the same state and ID across restarts.

Grant the indicated scope to both the license and the corresponding API key.
Leave one-time authorization optional for these reads. Put only the key
value in each private key file. Use a separate publishable catalog key
without browser-origin or per-IP restrictions for this command-line client.

| Command | Key file | Key kind | Scope |
| --- | --- | --- | --- |
| `inventory` | `consumer.key` | Secret | `inventory:read` |
| `catalog` | `catalog.key` | Publishable | `catalog:read` |
| `report` | `consumer.key` | Secret | `reports:read` |

Replace the paths and replica ID below. The key directory defaults to the
current directory. Set `UKKU_CREDENTIALS` separately to the activation file.
Keep all keys, credentials and state outside the source tree.

```sh
export UKKU_EXAMPLE_BUNDLE_DIR="$HOME/.config/ukku/inventory"
export UKKU_CREDENTIALS="$UKKU_EXAMPLE_BUNDLE_DIR/ukku.json"
export UKKU_INSTANCE_ID=inventory-a
export UKKU_STATE_DIR="$HOME/.local/state/ukku/inventory"

./target/debug/ukku-inventory-example inventory
./target/debug/ukku-inventory-example catalog
./target/debug/ukku-inventory-example report
```

An allowed inventory read prints the following CSV.

```csv
SKU,Quantity
A100,12
```

The catalog prints only `SKU` and `A100` on separate lines. The report
prints `{"report":"ready"}`. On denial, missing input or validation failure
the command exits nonzero and prints no protected data.

## Online and Outpost settings

Use the same commands in either mode. Authenticated activation supplies the
default HTTPS origin and response keys in `ukku.json`. Leave URL and trust
overrides unset. For Outpost, save `license.json` separately for **Export for
Outpost** and have the operator keep the matching signed policy snapshot
current. Validation failures stop the command. It never switches validators.

For a private CA, set `UKKU_VALIDATOR_CA_FILE` to the CA certificate in PEM
format. Keep certificate and hostname verification enabled. For an approved
alternative, set `UKKU_VALIDATOR_URL` to the exact HTTPS origin without a
trailing slash. For a new Outpost origin the operator runs
`ukku-outpost authorize-url LICENSE_ID URL` on the trusted host with the
active license version ID. Set `UKKU_VALIDATOR_APPROVAL` to that output
alongside the URL. Restart after changes. Remove both variables to restore
the default.

For manual response key provisioning or rotation, obtain the public JSON
from the ukku administrator through an authenticated channel separate from the validation service. For Outpost, the operator uses `ukku-outpost response-jwks`
on the trusted host and checks the keys against the verified license. Set
`UKKU_RUNTIME_RESPONSE_JWKS` to the JSON and restart. Never discover trust
from a validation response.

## Approve one export

Mount the two handlers in an authenticated HTTPS application. Start the
managed runtime once, share it across requests and close it after draining.
Use a separate publishable key with the storefront's allowed origin and
**Require one-time authorization**. Grant `exports:create` to the key and
license.

1. Check access to the selected SKU. Save it with a unique server-generated
   export ID, owner, consumer, key and browser context. On both requests,
   take the user from the session, the consumer from trusted application
   state, the key from `X-API-Key`, the origin from `Origin` and the address
   from the connection or a trusted proxy. Reject missing or duplicate
   headers and never accept a replacement selection.
2. On `POST /exports/authorize`, use the saved export ID as the operation ID.
   The example limits each user to one approval attempt per minute. The
   SDK checks the issuance response and returns a token valid for 60 seconds.
   Send it with `Cache-Control: no-store`. Keep it in memory and out of logs,
   prompts and URLs. Issuing the token starts no work.
3. On `POST /exports`, read the token from `X-Export-Token`. Recheck ownership
   and redeem it with the original context. Only success queues the saved SKU.
   If a response is lost, check job status before requesting another token.

The handlers store jobs and rate limits in process memory. In production,
use a shared durable store with a unique constraint on the export ID and
an atomic enqueue operation. Keep the token out of persistent storage.

For help adapting this project, use the [ukku integration skill](https://ukku.io/SKILL.md).
