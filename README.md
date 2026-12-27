![ukku SDK](ukku.svg)

**ukku helps you control access to your software.** Use a
[runtime SDK](https://ukku.io/docs/sdks) on your server to check API keys
online or offline with [Outpost](https://ukku.io/docs/outpost). Use a
[Control SDK](https://ukku.io/docs/control-sdks) to manage products,
licenses and API keys for an organization.

[ukku.io](https://ukku.io/) · [Documentation](https://ukku.io/docs) · [Runtime examples](#try-the-examples) · [Control](#control) · [Packages](#packages) · [OpenAPI](https://ukku.io/docs/openapi.yaml)

**[v0.3.0](https://github.com/planta7/ukku-sdk/tree/v0.3.0)** · [Go runtime](runtime/) · [Go Control](control/) · [C++ guide](cpp/README.md) · [Examples](examples/README.md) · [MIT license](LICENSE)

## Try the examples

[Download the examples and tests](https://ukku.io/ukku-examples.zip) and open
[`examples/README.md`](examples/README.md). Each project includes setup
instructions, a basic access check and an advanced example. Run the tests
locally with sample data, without a license or validator. For a live sandbox
in Go, TypeScript or Python, [download the report starter](https://ukku.io/ukku-report.zip).
Extract it in a private folder beside the trusted `ukku.json` from activation.
Run `bash report/start.sh go`, `bash report/start.sh ts` or `bash report/start.sh py`.
In a second terminal run `bash report/check.sh` in the same folder. It checks
`GET /report` on loopback port 8080. Expect 401 without a key and 200 after
entering the secret reader key with `reports:read` at the prompt.
[Follow the report guide](https://ukku.io/docs/example#starter) for setup.

| Language | Project under `examples/` | Inventory and catalog | Approve one export |
| --- | --- | --- | --- |
| Go | [`inventory-go`](examples/inventory-go/README.md) | [`inventory.go`](examples/inventory-go/inventory.go) | [`exports.go`](examples/inventory-go/exports.go) |
| TypeScript | [`inventory-typescript`](examples/inventory-typescript/README.md) | [`inventory.ts`](examples/inventory-typescript/inventory.ts) | [`exports.ts`](examples/inventory-typescript/exports.ts) |
| Python | [`inventory-python`](examples/inventory-python/README.md) | [`inventory.py`](examples/inventory-python/inventory.py) | [`exports.py`](examples/inventory-python/exports.py) |
| C++ | [`inventory-cpp`](examples/inventory-cpp/README.md) | [`inventory.hpp`](examples/inventory-cpp/inventory.hpp) | [`exports.hpp`](examples/inventory-cpp/exports.hpp) |
| Java | [`inventory-jvm`](examples/inventory-jvm/README.md#run-a-command) | [`src/main/java/Inventory.java`](examples/inventory-jvm/src/main/java/Inventory.java) | [`src/main/java/Exports.java`](examples/inventory-jvm/src/main/java/Exports.java) |
| Kotlin | [`inventory-jvm`](examples/inventory-jvm/README.md#run-a-command) | [`src/main/kotlin/Inventory.kt`](examples/inventory-jvm/src/main/kotlin/Inventory.kt) | [`src/main/kotlin/Exports.kt`](examples/inventory-jvm/src/main/kotlin/Exports.kt) |
| Rust | [`inventory-rust`](examples/inventory-rust/README.md) | [`src/main.rs`](examples/inventory-rust/src/main.rs) | [`src/exports.rs`](examples/inventory-rust/src/exports.rs) |
| .NET | [`inventory-dotnet`](examples/inventory-dotnet/README.md) | [`Inventory.cs`](examples/inventory-dotnet/Inventory.cs) | [`Exports.cs`](examples/inventory-dotnet/Exports.cs) |

To adapt an example with the [ukku-integration skill](https://ukku.io/SKILL.md),
choose a [starter prompt](https://ukku.io/docs/ai) and describe the operation
you want to protect. For a new project, see the
[SDK recipes](https://ukku.io/docs/sdk-recipes.md).

### Basic example · Check inventory and catalog access

[Configure a live runtime](examples/README.md#start-online-or-with-outpost) and grant both
scopes to the product and license. [Issue two API keys](https://ukku.io/docs/api-keys)
and leave one-time authorization optional for these reads.

| Operation | Key | Scope | Result |
| --- | --- | --- | --- |
| Inventory | Secret | `inventory:read` | Product codes and quantities |
| Catalog | Publishable | `catalog:read` | Product codes only |

- **Go, TypeScript and Python** serve `GET /inventory` and `GET /catalog`
  on `127.0.0.1:8080`. Send one `Authorization: Bearer <key>` header.
  Keep the secret key on the calling server. For the catalog test, allow
  `https://shop.example` on the key and send that origin with the request.
- **C++, Java, Kotlin, Rust and .NET** read keys from a private directory
  selected by `UKKU_EXAMPLE_BUNDLE_DIR`. The `inventory` command reads
  `consumer.key` and `catalog` reads `catalog.key`. Both print CSV.
  Use a separate catalog key without browser origin or per-IP restrictions.
  The `report` command reads `consumer.key`, requires `reports:read` on the
  secret key and license, and prints `{"report":"ready"}`. On failure expect
  a nonzero exit and no protected data.

Choose the key type and scope on the server. The default is `secret`.
Return data only after the SDK verifies a positive decision.

### Advanced example · Approve one export

A signed-in user approves a selection of inventory records and has 60 seconds
to start one export. You can run the [checks with sample approvals](examples/README.md#approve-one-export)
in any of the eight languages without a sandbox.

To use the handlers in your HTTPS application, grant `exports:create` to
the license and a separate publishable key. Allow the storefront’s origin
and select [Require one-time authorization](https://ukku.io/docs/api-keys#approve-one-operation).

1. On `POST /exports/authorize`, check the user’s access. Save the selection,
   user and consumer under a unique export ID. Ask ukku for a token.
   A successful request returns `authorization_issued` with `valid: false`.
   Check that the token is present and return it with `Cache-Control: no-store`.
2. On `POST /exports`, recheck ownership and validate the token from
   `X-Export-Token` for the same scope, consumer, origin and export ID.
   Omit the lifetime. Start the export only on verified success and use
   the export ID to prevent duplicate jobs.

Send the same key in `X-API-Key` on both requests. Pass the browser’s `Origin`
header and the verified client address to ukku. Keep the token in memory
and out of URLs and logs.

## Verify runtime responses

For online or offline validation, generate an enrollment key during
authenticated activation and choose **Download ukku.json**. Mount this
one file as a secret on your backend. It includes the signed license and
the private enrollment key. Keep it out of source control, logs and prompts.

```sh
export UKKU_CREDENTIALS=/run/secrets/ukku.json
export UKKU_INSTANCE_ID=replica-a
export UKKU_STATE_DIR=/var/lib/ukku
```

Start one managed client per replica before serving traffic. Use a unique,
stable instance ID and private, writable storage for this deployment.
Keep `instance.pem` and `lease.json` in the replica’s state subdirectory
across restarts. The SDK creates or restores the instance key, obtains a
lease and renews while idle. Drain requests before closing to release the
lease. Never share a replica’s key or lease.

- **Online validation** uses `https://api.ukku.io` and the trusted activation
  file’s hosted response keys. For rotation, separate files, missing keys or
  custom origins, get the public response keys from your ukku administrator
  through an authenticated channel separate from the validation service.
  Supply the JSON as `UKKU_RUNTIME_RESPONSE_JWKS` before startup.
  A custom validator also needs its exact HTTPS origin in `UKKU_VALIDATOR_URL`.

For [Outpost](https://ukku.io/docs/outpost), use the same startup. The
private `ukku.json` from authenticated activation includes the approved
origin and public response keys. Keep the file read-only. Save the separate
`license.json` for **Export for Outpost**. Never share `ukku.json` with
the server operator.

To select an approved alternative, set `UKKU_VALIDATOR_URL` to the exact
HTTPS origin. For a new address, also set `UKKU_VALIDATOR_APPROVAL` to
the output of `ukku-outpost authorize-url LICENSE_ID URL` on the trusted
host. Use the current license version ID. Restart after changes. Never
switch validators on failure. For manual Outpost setup, verify the license
independently, supply the approved origin and set `UKKU_RUNTIME_RESPONSE_JWKS`
to the matching JSON from `ukku-outpost response-jwks` on the trusted host.

For a protected socket in Go, TypeScript or Python, leave the URL unset
and supply `UKKU_VALIDATOR_SOCKET` and `UKKU_VALIDATOR_SOCKET_ORIGIN`.

Restart clients after key changes. Never establish trust from an unverified
license or validator discovery. Keep TLS verification enabled. Deny access
if verification fails. For external enrollment keys, keep the signer where
it is and use `license.json` with a client that supports signing callbacks.
See the [runtime setup guide](https://ukku.io/docs/sdks.md) for separate
files, external signers and manual lease management.

## Control

[List products](examples/control/README.md) in
[Go](examples/control/go/main.go), [TypeScript](examples/control/typescript/products.ts),
[Java](examples/control/jvm/src/main/java/Products.java),
[Kotlin](examples/control/jvm/src/main/kotlin/Products.kt),
[Rust](examples/control/rust/src/main.rs) or [.NET](examples/control/dotnet/Products.cs).
Each example lists up to 25 product slugs for the operator’s selected
organization. An empty list is a successful result.

Set `UKKU_CONTROL_URL` to `https://console.ukku.io`. Supply `UKKU_OPERATOR_TOKEN`
from your backend’s secret store and set `UKKU_ORGANIZATION_ID` to the
selected UUID. Discover memberships with `GET /organizations`. Check for
an exact UUID match and active status, then bind the organization once.
Use the products group for `GET /products`. The SDK supplies
`Ukku-Organization` on scoped calls. The operator needs permission to
read products and must complete passkey verification if required.

Use the same organization client’s licenses and keys groups for those
resources. List methods return one page. Use the collection’s iterator
to visit all pages. For automation, bind a service credential to its
issuing organization. Keep results, cursors and revisions separate by
identity and organization. For versioned edits, preserve the quoted `ETag`
as `If-Match`. On HTTP 412 reload and review the change. On HTTP 428
obtain the requested confirmation or justification and retain the original
revision. Never approve automatically. See the [Control API guide](https://ukku.io/docs/control).

## Packages

Install the packages your application needs. Runtime clients also manage
instance leases and read product configuration.

| Language | Runtime | Control |
| --- | --- | --- |
| [Go](#go) | `github.com/planta7/ukku-sdk/runtime` | `github.com/planta7/ukku-sdk/control` |
| [TypeScript](#typescript) | `@ukku/runtime` | `@ukku/control` |
| [Python](#python) | `ukku-runtime` on PyPI | — |
| [C++20](#c-runtime) | `ukku-runtime` for Conan | — |
| [Java and Kotlin](#java-and-kotlin) | `io.ukku:runtime` | `io.ukku:control` |
| [Rust](#rust) | `ukku-runtime` on crates.io | `ukku-control` |
| [.NET](#net) | `Ukku.Runtime` on NuGet | `Ukku.Control` |

### Go

Use Go 1.27.5 or later.

```sh
go get github.com/planta7/ukku-sdk/runtime@v0.3.0
go get github.com/planta7/ukku-sdk/control@v0.3.0
```

<details>
<summary>Check inventory and catalog access in Go</summary>

In [`examples/inventory-go/main.go`](examples/inventory-go/main.go), `ukku`
is the import name for `github.com/planta7/ukku-sdk/runtime`. With the
environment configured, start the managed client once.

```go
client, err := ukku.Start(ctx)
if err != nil {
    return err
}
defer client.Close()
```

Call `client.Require(ctx, key, "inventory:read")` and stop on any error.
For a decision, the server’s `secret` and `public` functions call
`client.Check` and `client.CheckPublic`. The handler in `inventory.go`
selects the method and scope for each route.

```go
var access ukku.Access
var err error
if r.URL.Path == "/inventory" {
	access, err = c.secret(r.Context(), key, "inventory:read")
} else {
	peer, parseErr := netip.ParseAddrPort(r.RemoteAddr)
	if parseErr != nil || len(r.Header.Values("Origin")) > 1 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	access, err = c.public(r.Context(), key, "catalog:read", ukku.CheckOptions{
		Origin: r.Header.Get("Origin"), ClientIP: peer.Addr().Unmap(),
	})
}
```

Proceed only when `err == nil` and `access.Allowed`. For rate limits
inspect `access.Reason` and `access.RetryAfter`. Use `client.Status()` for
diagnostics and `client.Config(ctx, key)` for effective configuration.
`client.Raw()` exposes the full API. For custom signers, use `ukku.NewClient`
with `ukku.Config` and independently supplied `ResponseJWKS`. Call
`EnsureLease` before readiness and `MaintainLease` while idle. Stop renewal
after draining requests, then call `Release`.

</details>

<details>
<summary>Approve one export in Go</summary>

In `exports.go`, derive the owner and consumer from trusted application
state. Use the actual origin, verified client address and a unique export
ID. The handler supplies this context to `IssueAuthorization`.

```go
func (c ExportContext) authorization(id string) ukku.Authorization {
	return ukku.Authorization{
		APIKey: c.APIKey, Scope: "exports:create", OperationID: id,
		Context: ukku.CheckOptions{Origin: c.Origin, ClientIP: c.Peer, ConsumerID: c.Consumer},
	}
}
```

After checking ownership and the user’s approval limit, issue the token.

```go
approval, err := s.client.IssueAuthorization(ctx, caller.authorization(id), 60)
if err != nil {
	return failedExport(err)
}
```

Return `approval.Token` only to the approved caller. On the second request,
recheck ownership, reserve the job and call
`s.client.RedeemAuthorization(ctx, caller.authorization(id), token)`.
Enqueue only on success. Run the checks in `examples/inventory-go`.

```sh
go mod download
go test ./...
```

</details>

<details>
<summary>List products in Go</summary>

In `examples/control/go/main.go` the selected `id` has type `control.UUID`.
The command stops on denial or a missing active membership.

```go
client, err := control.NewClient(baseURL, control.WithToken(token))
if err != nil {
	return false
}
memberships, err := client.Organizations().List(ctx)
if err != nil {
	return false
}
active := false
for _, membership := range memberships.Items {
	if membership.ID == id && membership.Status == control.OrganizationStatusActive {
		active = true
		break
	}
}
if !active {
	return false
}

org, err := client.Organization(id)
if err != nil {
	return false
}
limit := int64(25)
page, err := org.Products().List(ctx, control.ListProductsParams{Limit: &limit})
if err != nil {
	return false
}
for _, product := range page.Items[:min(len(page.Items), int(limit))] {
	fmt.Println(product.Slug)
}
return true
```

Use `org.Products().Iterate(ctx, control.ListProductsParams{})` to visit
all pages and check each returned error before using the product. For a
versioned read, supply `control.CallOptions{ResponseMetadata: &metadata}`
and use `metadata.Revision()` for the quoted tag. For a fixed token on
hosted ukku, use `control.Hosted(token)`. On a reviewed deployment edit,
prepare `change, err := metadata.Change(control.Approval{})` from the
original read. Check the error before `org.Licenses().Revoke(ctx, id, change)`.
Only pass confirmation or a reason after the operator approves.

</details>

### TypeScript

Use Node.js 22 or later for runtime checks. The HTTP and Control examples
use Node.js 26.15.1.

```sh
npm install --save-exact @ukku/runtime@0.3.0
npm install --save-exact @ukku/control@0.3.0
```

For runtime checks, import `{ ukku }` from `@ukku/runtime`, start with
`await ukku.start()` and close with `await client.close()` in `finally`.
For Control, import `{ ukku }` from `@ukku/control` and use
`ukku.create({ token })`. After checking active membership, use
`client.organization(id).products.list({ limit: 25 })`. See the
[Control SDKs](https://ukku.io/docs/sdks.md#control-sdks) for revision
handling with `ukku.change`.

### Python

Use Python 3.12 or later. Install the runtime in a virtual environment.

```sh
python -m pip install ukku-runtime==0.3.0
```

Import `ukku_runtime as ukku` and use `with ukku.start() as client:`
for managed startup and shutdown.

### C++ runtime

Install the **C++20 runtime** with Conan 2, a configured compiler profile
and CMake 4.5 or later. The source tree includes the pinned libcurl recipe.

```sh
git clone --branch v0.3.0 --depth 1 https://github.com/planta7/ukku-sdk.git
conan export ukku-sdk/cpp/packaging/libcurl
conan create ukku-sdk/cpp -s compiler.cppstd=20 --build=missing
```

Add `ukku-runtime/0.3.0` to your Conan requirements. Generate CMake
dependencies with `CMakeDeps`. Replace `my_app` with your CMake target.

```cmake
find_package(ukkuRuntime CONFIG REQUIRED)
target_link_libraries(my_app PRIVATE ukku::runtime)
```

Include `<ukku/runtime.hpp>` and use `auto client = ukku::runtime::start();`.
Call `client.close()` after draining requests.

### Java and Kotlin

Use Java 17 or later. Enable Maven Central and add the dependencies you
need to your Gradle Kotlin build.

```kotlin
implementation("io.ukku:runtime:0.3.0")
implementation("io.ukku:control:0.3.0")
```

Use `io.ukku.runtime.Ukku.start()` with Java try-with-resources or Kotlin
`use`. For Control, verify membership with `client.organizations().list().send()`
and call `client.organization(id).products().list().limit(25).send()`.

### Rust

Use Tokio and Cargo with the Rust 2024 edition.

```sh
cargo add ukku-runtime@=0.3.0 ukku-control@=0.3.0
```

Use `let client = ukku_runtime::start(Default::default()).await?;` and
`client.close().await?` even when a check fails. For Control, use
`client.organization(&id)?.products()` after verifying membership.

### .NET

Use C# with .NET 10 or later.

```sh
dotnet package add Ukku.Runtime --version 0.3.0
dotnet package add Ukku.Control --version 0.3.0
```

Use `await using var client = await RuntimeClient.StartAsync();`.
For Control, bind the verified organization and use
`client.Organization(id).Products`.

---

The public SDKs are licensed under the MIT License.
Copyright © 2026 Roberto García Manzano.
