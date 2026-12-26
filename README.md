![ukku SDK](ukku.svg)

**ukku helps you control access to your software.** Use a
[runtime SDK](https://ukku.io/docs/sdks) on your server to check API keys
online or offline with [Outpost](https://ukku.io/docs/outpost). Use a
[Control SDK](https://ukku.io/docs/control-sdks) to manage products,
licenses and API keys for an organization.

[ukku.io](https://ukku.io/) · [Documentation](https://ukku.io/docs) · [Runtime examples](#try-the-examples) · [Control](#control) · [Packages](#packages) · [OpenAPI](https://ukku.io/docs/openapi.yaml)

**[v0.2.0](https://github.com/planta7/ukku-sdk/tree/v0.2.0)** · [Go runtime](runtime/) · [Go Control](control/) · [C++ guide](cpp/README.md) · [Examples](examples/README.md) · [MIT license](LICENSE)

## Try the examples

[Download the examples and tests](https://ukku.io/ukku-examples.zip) and open
[`examples/README.md`](examples/README.md). Each project includes setup
instructions, a basic access check and an advanced example.

| Language | Project under `examples/` | Inventory and catalog | Approve one export |
| --- | --- | --- | --- |
| Go | [`inventory-go`](examples/inventory-go/README.md) | [`inventory.go`](examples/inventory-go/inventory.go) | [`exports.go`](examples/inventory-go/exports.go) |
| TypeScript | [`inventory-typescript`](examples/inventory-typescript/README.md) | [`inventory.ts`](examples/inventory-typescript/inventory.ts) | [`exports.ts`](examples/inventory-typescript/exports.ts) |
| Python | [`inventory-python`](examples/inventory-python/README.md) | [`inventory.py`](examples/inventory-python/inventory.py) | [`exports.py`](examples/inventory-python/exports.py) |
| C++ | [`inventory-cpp`](examples/inventory-cpp/README.md) | [`inventory.hpp`](examples/inventory-cpp/inventory.hpp) | [`exports.hpp`](examples/inventory-cpp/exports.hpp) |
| Java | [`inventory-jvm`](examples/inventory-jvm/README.md#java) | [`src/main/java/Inventory.java`](examples/inventory-jvm/src/main/java/Inventory.java) | [`src/main/java/Exports.java`](examples/inventory-jvm/src/main/java/Exports.java) |
| Kotlin | [`inventory-jvm`](examples/inventory-jvm/README.md#kotlin) | [`src/main/kotlin/Inventory.kt`](examples/inventory-jvm/src/main/kotlin/Inventory.kt) | [`src/main/kotlin/Exports.kt`](examples/inventory-jvm/src/main/kotlin/Exports.kt) |
| Rust | [`inventory-rust`](examples/inventory-rust/README.md) | [`src/main.rs`](examples/inventory-rust/src/main.rs) | [`src/exports.rs`](examples/inventory-rust/src/exports.rs) |
| .NET | [`inventory-dotnet`](examples/inventory-dotnet/README.md) | [`Inventory.cs`](examples/inventory-dotnet/Inventory.cs) | [`Exports.cs`](examples/inventory-dotnet/Exports.cs) |

To adapt an example with the [ukku-integration skill](https://ukku.io/SKILL.md),
choose a
[starter prompt](https://ukku.io/docs/ai) and describe the operation you want to protect.

### Basic example · Check inventory and catalog access

[Prepare a sandbox](examples/README.md#prepare-a-sandbox) and grant both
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
- **C++, Java, Kotlin, Rust and .NET** write CSV. Save the secret key in `consumer.key`
  and the publishable key in `catalog.key` in the private bundle directory.
  Use a separate catalog key without browser origin or per-IP restrictions.
  Check the exit code before using the CSV.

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

The inventory and catalog examples use the same commands online and offline.
Set `UKKU_EXAMPLE_BUNDLE_DIR` to the private directory with `license.json`
and `enrollment.pem`. Set `UKKU_RUNTIME_INSTANCE_ID` to `replica-a`.
Keep the replica ID, `replica-a/instance.pem` and `replica-a/lease.json`
together across restarts. Use a separate ID, key and lease file for each running copy.

- For [online validation](examples/README.md#validate-online), set
  `UKKU_VALIDATOR_URL` to `https://api.ukku.io`. Get the public response keys
  from your ukku administrator through an authenticated channel separate from the validation service.
- For [offline validation with Outpost](examples/README.md#use-outpost),
  use the activated offline license and its enrollment key. Set
  `UKKU_VALIDATOR_URL` to the installation’s exact HTTPS origin. Ask the
  operator to send the output of `ukku-outpost response-jwks` from the
  trusted host through a secure channel.

Before startup, set `UKKU_RUNTIME_RESPONSE_JWKS` to the JSON key set.
Restart clients after a key rotation. Never establish trust from an
unverified license or from the validator’s discovery endpoint alone.
Deny access if verification fails. See the [runtime setup guide](https://ukku.io/docs/sdks.md)
for client configuration and lease management.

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
selected UUID. Check for an active membership with `GET /organizations`
before calling `GET /products`. You need administrator access. Complete
passkey verification if required.

For automation, use a service credential with its issuing organization.
Keep results, cursors and revisions separate by identity and organization.
See the [Control API guide](https://ukku.io/docs/control).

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
go get github.com/planta7/ukku-sdk/runtime@v0.2.0
go get github.com/planta7/ukku-sdk/control@v0.2.0
```

<details>
<summary>Check inventory and catalog access in Go</summary>

In [`examples/inventory-go/main.go`](examples/inventory-go/main.go), `ukku`
is the import name for `github.com/planta7/ukku-sdk/runtime`.
Create one client per replica with `ukku.NewClient`. Pass the validator
origin, activated license, enrollment signer, instance signer, stable
instance ID and persistent lease store in `ukku.Config`. Go also accepts
the trusted response keys in `Config.ResponseJWKS`.

Call `EnsureLease` before serving requests and `MaintainLease` while idle.
Drain requests and stop renewal before calling `Release`.

In `inventory.go`, `routes` receives `client.Validate`.

```go
func routes(validate validateFunc, inventory http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /inventory", protect(validate, "secret", "inventory:read", inventory))
	mux.Handle("GET /catalog", protect(validate, "publishable", "catalog:read", http.HandlerFunc(listCatalog)))
	return mux
}
```

For the catalog, set `Origin` from the browser header and `ClientIP` from
the verified client address. Proceed only when the error is nil and
`decision.Valid` is true.

</details>

<details>
<summary>Approve one export in Go</summary>

In `exports.go`, `exportHandler` looks up the approved selection from the
session and sets `ConsumerID` and `OperationID` on both calls.

```go
input := ukku.ValidationRequest{
	APIKey: key, KeyKind: "publishable", Scope: "exports:create",
	Origin: origin, ClientIP: peer.Addr().Unmap(),
	ConsumerID: job.ConsumerID, OperationID: job.ID,
}
if issuing {
	input.IssueAuthorizationSeconds = 60
} else {
	input.AuthorizationToken = singleHeader(r, "X-Export-Token")
	if input.AuthorizationToken == "" {
		w.WriteHeader(403)
		return
	}
}

ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
defer cancel()
decision, err := validate(ctx, input)
```

Check that `AuthorizationToken` contains a token on approval. Run the
checks with sample approvals in `examples/inventory-go`.

```sh
go test -run '^TestExport$'
```

</details>

<details>
<summary>List products in Go</summary>

In `examples/control/go/main.go`, check the selected UUID against the
operator’s active memberships.

```go
auth := control.CallOptions{BearerToken: token}
memberships, err := client.ListOrganizations(ctx, auth)
if err != nil {
	return control.ProductPage{}, err
}
for _, org := range memberships.Items {
	if org.ID == control.UUID(organization) && org.Status == control.OrganizationStatusActive {
		return client.ListProducts(ctx, control.ListProductsParams{
			UkkuOrganization: org.ID,
			Limit:            new(int64(25)),
		}, auth)
	}
}
return control.ProductPage{}, errors.New("no active membership")
```

</details>

### TypeScript

Use Node.js 22 or later for runtime checks. The HTTP and Control examples
use Node.js 26.15.1.

```sh
npm install --save-exact @ukku/runtime@0.2.0
npm install --save-exact @ukku/control@0.2.0
```

### Python

Use Python 3.12 or later. Install the runtime in a virtual environment.

```sh
python -m pip install ukku-runtime==0.2.0
```

### C++ runtime

Install the **C++20 runtime** with Conan 2, a configured compiler profile
and CMake 4.5 or later. The source tree includes the pinned libcurl recipe.

```sh
git clone --branch v0.2.0 --depth 1 https://github.com/planta7/ukku-sdk.git
conan export ukku-sdk/cpp/packaging/libcurl
conan create ukku-sdk/cpp -s compiler.cppstd=20 --build=missing
```

Add `ukku-runtime/0.2.0` to your Conan requirements. Generate CMake
dependencies with `CMakeDeps`. Replace `my_app` with your CMake target.

```cmake
find_package(ukkuRuntime CONFIG REQUIRED)
target_link_libraries(my_app PRIVATE ukku::runtime)
```

### Java and Kotlin

Use Java 17 or later. Enable Maven Central and add the dependencies you
need to your Gradle Kotlin build.

```kotlin
implementation("io.ukku:runtime:0.2.0")
implementation("io.ukku:control:0.2.0")
```

### Rust

Use Tokio and Cargo with the Rust 2024 edition.

```sh
cargo add ukku-runtime@=0.2.0 ukku-control@=0.2.0
```

### .NET

Use C# with .NET 10 or later.

```sh
dotnet package add Ukku.Runtime --version 0.2.0
dotnet package add Ukku.Control --version 0.2.0
```

---

The public SDKs are licensed under the MIT License.
Copyright © 2026 Roberto García Manzano.
