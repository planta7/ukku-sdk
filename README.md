![ukku SDK](ukku.svg)

**ukku helps you control access to your software.** A backend can validate
API keys against a connected validator or an offline manager. Web and mobile
apps can exchange a signed-in user's session for a short-lived ticket that
the backend verifies.

[ukku.io](https://ukku.io/) · [Documentation](https://ukku.io/docs) · [SDK examples](https://ukku.io/developers#sdk) · [OpenAPI](https://ukku.io/docs/openapi.yaml)

> **Preparing the first release.** This repository currently contains only the SDK guide and logo. The installation examples target v0.1.0 and will work once the packages are published.

## Packages

[Go](#go) · [Swift](#swift) · [C++](#c-runtime) · [npm, PyPI and Maven Central](#other-registries)

One Git tag covers the Go module, Swift package and C++ source distribution.
The other public packages follow the same version on their respective registries.
Runtime clients also read product configuration and manage instance leases.

| Platform | Package | Role | Distribution |
| --- | --- | --- | --- |
| Go | `github.com/planta7/ukku-sdk/runtime` | Runtime | Go modules |
| Go | `github.com/planta7/ukku-sdk/gateway` | Ticket issuer and verifier | Go modules |
| Swift · iOS and macOS | `UkkuGateway` | Ticket exchange | Swift Package Manager |
| C++20 | `ukku-runtime` | Runtime | Conan recipe in `cpp/` |
| TypeScript · Node.js | `@ukku/runtime` | Runtime | npm |
| TypeScript · browser | `@ukku/gateway` | Ticket exchange | npm |
| Python | `ukku-runtime` | Runtime | PyPI |
| Java and Kotlin | `io.ukku:runtime` | Runtime | Maven Central |
| Android | `io.ukku:gateway` | Ticket exchange | Maven Central |

## Go

Install the packages your service needs with Go 1.27.5 or later.

```sh
go get github.com/planta7/ukku-sdk/runtime@v0.1.0
go get github.com/planta7/ukku-sdk/gateway@v0.1.0
```

### Check an API key

Create one client per replica with `runtime.NewClient(cfg)`. Supply the validator URL, activated
license, enrollment signer, a separate instance signer and a persistent lease
store through `runtime.Config`. Keep the instance ID and state stable across
restarts. The client obtains or renews its lease when you call `Validate`.

```go
package access

import (
    "context"

    "github.com/planta7/ukku-sdk/runtime"
)

func allowed(ctx context.Context, client *runtime.Client, key, requiredScope string) (bool, error) {
    decision, err := client.Validate(ctx, runtime.ValidationRequest{
        APIKey: key,
        Scope:  requiredScope,
    })
    if err != nil {
        return false, err
    }
    return decision.Valid, nil
}
```

Choose `requiredScope` on the server based on the operation being requested.
Use a scope you have granted to both the license and the API key. Proceed
only when `allowed` returns `true` and the error is nil. A verified
denial can include a rate limit and retry interval. If validation fails, keep
the operation unavailable. For disconnected deployments, configure the
client to use a provisioned offline manager.

### Verify an app ticket

On the backend, pass the bearer token from the app to `gateway.VerifyTicket`.
Load the gateway's trusted public key and set the expected policy on the server.

```go
package access

import (
    "crypto/ed25519"
    "time"

    "github.com/planta7/ukku-sdk/gateway"
)

func verify(token string, key ed25519.PublicKey, policy gateway.Policy) (gateway.Claims, error) {
    return gateway.VerifyTicket(token, key, policy, time.Now())
}
```

Set `policy.Issuer`, `policy.Audience` and `policy.Scope` from trusted configuration
for the operation. Use the returned identity only if verification succeeds.

## Swift

In Xcode, add `https://github.com/planta7/ukku-sdk.git` and select the
`UkkuGateway` library. With Swift Package Manager, add this dependency to
`Package.swift` and link `.product(name: "UkkuGateway", package: "ukku-sdk")`
to your target. The package supports iOS 15+ and macOS 12+ with Swift 6.4.

```swift
.package(url: "https://github.com/planta7/ukku-sdk.git", exact: "0.1.0")
```

Create a client with `try GatewayClient(gatewayURL: url)` using your HTTPS gateway URL. Pass the signed-in
user's application session and your publishable key to the exchange.

```swift
import Foundation
import UkkuGateway

func authorizedRequest(
    client: GatewayClient, endpoint: URL, key: String, session: String
) async throws -> URLRequest {
    let ticket = try await client.exchange(publishableKey: key, applicationSession: session)
    var request = URLRequest(url: endpoint)
    request.setValue("Bearer \(ticket.token)", forHTTPHeaderField: "Authorization")
    return request
}
```

Use a trusted HTTPS endpoint on your own backend, where the ticket is verified.
Keep enrollment keys and instance signers on the server.

## C++ runtime

Install the **C++20 runtime** with Conan 2, a configured compiler profile
and CMake 4.5 or later. The source tree includes the pinned libcurl recipe.

```sh
git clone --branch v0.1.0 --depth 1 https://github.com/planta7/ukku-sdk.git
conan export ukku-sdk/cpp/packaging/libcurl
conan create ukku-sdk/cpp -s compiler.cppstd=20 --build=missing
```

Add `ukku-runtime/0.1.0` to your Conan requirements. Generate CMake
dependencies with `CMakeDeps`. Replace `my_app` with your CMake target.

```cmake
find_package(ukkuRuntime CONFIG REQUIRED)
target_link_libraries(my_app PRIVATE ukku::runtime)
```

```cpp
#include <ukku/runtime.hpp>

bool allowed(ukku::runtime::RuntimeClient& client,
             const std::string& key, const std::string& required_scope) {
    const auto decision = client.validate({key, required_scope, {}, {}});
    return decision.valid;
}
```

Handle exceptions at the request boundary and deny access if the check fails.
The complete client setup is in `cpp/examples/authorize.cpp`.

## Other registries

**Node.js and browser** · Install the runtime on the server or the gateway
client in a web app.

```sh
npm install --save-exact @ukku/runtime@0.1.0
npm install --save-exact @ukku/gateway@0.1.0
```

**Python** · Install the runtime in your project's virtual environment.

```sh
python -m pip install ukku-runtime==0.1.0
```

**Java, Kotlin and Android** · Enable `mavenCentral()` and choose the
dependency for the target in your Gradle Kotlin build.

```kotlin
// JVM server
implementation("io.ukku:runtime:0.1.0")

// Android app
implementation("io.ukku:gateway:0.1.0")
```

---

The public SDKs are licensed under the MIT License.
Copyright © 2026 Roberto García Manzano.
