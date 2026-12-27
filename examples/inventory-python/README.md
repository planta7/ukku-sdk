# Inventory and catalog in Python

The local server uses ukku to decide which inventory data a caller can read.
[The read handlers](inventory.py) select the key type and scope for each route.
[The export handlers](exports.py) show how to approve a single export in an
authenticated application. The local server exposes only the two read routes.

| Route | Key type | Scope | Sample result |
| --- | --- | --- | --- |
| `GET /inventory` | Secret | `inventory:read` | `{"items":[{"sku":"A100","quantity":12}]}` |
| `GET /catalog` | Publishable | `catalog:read` | `{"products":["A100"]}` |

## Run the tests

Use Python 3.12 or newer with pip. The example pins the PyPI package `ukku-runtime`
to version 0.3.0. Run these commands from this directory. The tests use
synthetic decisions and export approvals. They need no license or sandbox.

```sh
python3 -m venv .venv
. .venv/bin/activate
python -m pip install .
python -m unittest discover
```

## Start the server

1. Grant each read scope to the license and to its corresponding key. Leave
   one-time authorization optional for both reads. Keep the secret key on a
   trusted server. For the command-line catalog check, use a separate
   publishable key without browser origin or per-IP restrictions.
2. On the authenticated activation page, generate the enrollment key and
   select **Download ukku.json**. Mount this private file read-only on the
   backend. For Outpost, also save `license.json` for **Export for Outpost**.
   The Outpost operator needs a matching activated license and a current
   signed policy snapshot.
3. Replace the sample paths below. Give each replica a unique, stable ID
   and private, persistent storage. Keep the credentials, keys and state
   outside the project. Preserve the ID and state across restarts.

```sh
export UKKU_CREDENTIALS=/private/inventory/ukku.json
export UKKU_INSTANCE_ID=inventory-a
export UKKU_STATE_DIR=/private/inventory/state
python inventory.py
```

[Startup](inventory.py) uses the same managed client online and with Outpost.
The SDK reads the approved origin and response keys from `ukku.json`, obtains
a lease before serving and renews it while idle. Stop with Ctrl+C to drain
requests and close the client. A failed check never switches validators.

The server listens on `127.0.0.1:8080`. Set `UKKU_EXAMPLE_PORT` before
starting to change the port. Use `0` for an available port and substitute
the printed address in the commands below.

## Check the routes

In another terminal on the same host, prepare two private files, each
containing one line in the form `Authorization: Bearer <key>`. Use the
secret key in `stock.header` and the publishable key in `catalog.header`.
Keep these files readable only by your account. This keeps the keys out
of command arguments and shell history.

```sh
curl -i http://127.0.0.1:8080/inventory
curl -i -H @/private/inventory/stock.header http://127.0.0.1:8080/inventory
curl -i -H @/private/inventory/catalog.header http://127.0.0.1:8080/catalog
```

Expect 401 on the first request and 200 with the corresponding sample data
on each authorized read. A denial returns 403, a rate limit returns 429
with `Retry-After` when supplied, and a validation failure returns 503.
The handlers check the verified decision even if the validator returns HTTP 200.

For a browser storefront, use HTTPS and a publishable key with the allowed
origin and per-IP policy. The catalog handler passes the actual `Origin`
and socket peer to the SDK. It ignores forwarding headers. Keep user
authentication and ownership checks in the application.

## Approve one export

Run the tests above to exercise both handlers. In an authenticated HTTPS
app, grant `exports:create` to the license and a separate publishable key.
Set the storefront's allowed origin and enable **Require one-time authorization**.

1. Create `Exports(client)` once. After checking access, call `save` with the
   authenticated user, the consumer from trusted state and the approved
   SKUs. Keep the resulting export ID. The caller cannot change the
   selection during redemption.
2. On `POST /exports/authorize`, call `authorize`. On both routes, derive
   the session again, pass the saved ID, read `X-API-Key` and the actual
   `Origin`, and supply the verified client address. The service checks
   ownership and limits approval attempts to one per user per minute.
   The SDK requests 60 seconds for this operation. Forward the returned
   token with `Cache-Control: no-store`. Keep it only in memory and out of
   URLs, logs and prompts. Issuance alone starts no work.
3. On `POST /exports`, call `submit` with the same context and the
   token from `X-Export-Token`. The SDK verifies redemption without a new
   lifetime. Only success queues the original selection and returns 202.
   Concurrent or repeated submissions return 409.

The sample queue and rate limit live in one process. In production, store
the approved selection and job in a shared database, reserve the ID
atomically and enforce a unique job per export. After a lost response,
check the job status before requesting another token.

## Optional validator settings

Leave the URL and trust settings unset for ordinary activation. Never
accept these settings from a request, edit `ukku.json` or disable TLS
verification.

- For an approved alternative, set `UKKU_VALIDATOR_URL` to its exact HTTPS
  origin. For a new origin, the operator runs
  `ukku-outpost authorize-url LICENSE_ID URL` on the trusted Outpost host
  using the active license version. Set `UKKU_VALIDATOR_APPROVAL` to the
  output alongside the URL and restart. Remove both to restore the default.
- For a private CA, set `UKKU_VALIDATOR_CA_FILE` to its PEM file. For
  mutual TLS, supply both `UKKU_VALIDATOR_CLIENT_CERT_FILE` and
  `UKKU_VALIDATOR_CLIENT_KEY_FILE`. Ordinary HTTPS uses system trust.
- For a protected Unix socket, set `UKKU_VALIDATOR_SOCKET` to its absolute
  path and `UKKU_VALIDATOR_SOCKET_ORIGIN` to the approved HTTPS signing
  origin. Unset the URL override and TLS file settings.
- For manual response key provisioning or rotation, get public keys through
  an authenticated channel separate from the validation service. Use the ukku
  administrator for hosted keys or `ukku-outpost response-jwks` on the
  trusted host for Outpost. Verify the signed license and match its offline
  pins. Set `UKKU_RUNTIME_RESPONSE_JWKS` to the public JSON and restart.
  Never bootstrap trust from discovery.

For help adapting this project, use the [ukku integration skill](https://ukku.io/SKILL.md).
