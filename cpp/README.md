# ukku runtime SDK for C++

Use the C++20 SDK on a trusted server. Link the CMake target
`ukku::runtime` and include `<ukku/runtime.hpp>`.

[Download the examples and tests](https://ukku.io/ukku-examples.zip) and open
`examples/inventory-cpp/README.md`. Use the [ukku-integration skill](https://ukku.io/SKILL.md)
to adapt the example to your application.

## Configure a replica

For online validation, set `UKKU_VALIDATOR_URL` to `https://api.ukku.io`.
Get the public response keys from your ukku administrator through an
authenticated channel separate from the validation service. For offline validation,
use the exact HTTPS origin of [Outpost](https://ukku.io/docs/outpost) and
the output of `ukku-outpost response-jwks` from the trusted host.

Set `UKKU_RUNTIME_RESPONSE_JWKS` to the JSON key set before startup.
Restart after a key rotation. If the response cannot be verified, deny access.

Follow the sandbox setup in `examples/README.md`. Set `UKKU_EXAMPLE_BUNDLE_DIR`
to the private directory with the activated license and enrollment key.
Set `UKKU_RUNTIME_INSTANCE_ID` to `replica-a` for the example. Keep each
replica’s ID, instance key and lease file together across restarts.

Set `UKKU_VALIDATOR_CA_FILE` to the path of a trusted CA bundle in PEM
format. In `main.cpp`, the command uses the following client settings.

```cpp
using namespace ukku::runtime;
const auto replica = bundle / instance_id;
Config config;
config.validator_url = origin;
config.tls.ca_file = ca_file;
config.license_file = bundle / "license.json";
config.enrollment_signer = load_signer(bundle / "enrollment.pem");
config.instance_signer = load_signer(replica / "instance.pem");
config.instance_id = instance_id;
config.state = std::make_shared<FileStateStore>(replica / "lease.json");
RuntimeClient client(std::move(config));
```

## Basic example · Check inventory and catalog access

The SDK requires a secret key by default. Grant both scopes to the product
and license. Save each key in its own file in the private bundle directory.

| Operation | Key | Scope | File | CSV |
| --- | --- | --- | --- | --- |
| Inventory | Secret | `inventory:read` | `consumer.key` | Product codes and quantities |
| Catalog | Publishable | `catalog:read` | `catalog.key` | Product codes only |

The command writes CSV and has no browser origin or client IP. Use a separate
catalog key without those restrictions. Leave one-time authorization optional
for both reads. Use the CSV only if the command succeeds.

In `inventory.hpp`, call `ensure_lease` before checking the key. The command
selects the key type and scope for the requested operation.

```cpp
const auto decision = operation == Operation::catalog
    ? client.validate({key, "catalog:read", {}, {}, "publishable"})
    : client.validate({key, "inventory:read", {}, {}, "secret"});
```

Write data only when `decision.valid` is true. Handle exceptions and release
the lease before the command exits. See
[Publishable and secret API keys](https://ukku.io/docs/api-keys).

## Advanced example · Approve one export

A signed-in user selects inventory records and approves one export. In your
HTTPS application, use a separate publishable key. Allow the storefront’s
origin, grant `exports:create` to the license and key, and select
**Require one-time authorization**.

1. On `POST /exports/authorize`, check the user’s access and save the selection,
   user and consumer under a unique export ID. Ask ukku for a token that
   expires in 60 seconds. You can choose a lifetime of 1–300 seconds.
2. On `POST /exports`, recheck ownership and validate the token from
   `X-Export-Token` for the same export. Omit the lifetime on this call.

On both requests, send the same key in `X-API-Key`. Pass the browser’s
`Origin` header and the verified client address to ukku.

In `exports.hpp`, `inventory::handle_export` reads the key into a fresh
`ValidationInput` and looks up the approved selection for the current user.

```cpp
input.key_kind = "publishable";
input.scope = "exports:create";
input.consumer_id = job->consumer_id;
input.operation_id = job->id;
input.origin = request.single_header("Origin");
input.client_ip = request.peer_address();
if (input.origin.empty() || input.origin == "null" || input.client_ip.empty()) return 403;
if (issuing) {
    input.issue_authorization_seconds = 60;
} else {
    input.authorization_token = request.single_header("X-Export-Token");
    if (input.authorization_token.empty()) return 403;
}

const auto decision = client.validate(input);
```

A successful token request returns `authorization_issued` with
`valid: false`. Check that `authorization_token` contains a token and return
it with `Cache-Control: no-store`. Keep it out of URLs and logs. Start the
export only after a verified positive decision on the second call. Use the
export ID to prevent duplicate jobs.

Run the [one-time authorization](https://ukku.io/docs/api-keys#approve-one-operation)
checks in `examples/inventory-cpp` after building the project. The checks
use sample approvals and need no sandbox.

```sh
ctest --test-dir build -C Release -R export_authorization --output-on-failure
```

## Client options

For a long-running service, call `maintain_lease` with a stop token to
renew while idle. Drain requests and stop renewal before calling `release`.
Use `unix_socket` with `socket_origin` for a protected Unix socket. For
mutual TLS, supply `tls.certificate_file` and `tls.private_key_file`.
A `Signer` callback supports external Ed25519 signing.

Signed rate denials include retry metadata. Configuration entries expose
`ConfigurationSource` and `ConfigurationValueType`. Use `value.has_value()`
to distinguish an omitted value from JSON null. See the
[server SDK guide](https://ukku.io/docs/sdks.md).

## Build with CMake

The SDK uses libcurl 8.24.0, OpenSSL 4.1.1 and nlohmann JSON 3.12.0. Supply
their CMake packages through the prefix path. Use CMake 4.5 or later.

```sh
cmake -S . -B build -DCMAKE_PREFIX_PATH="$DEPENDENCY_PREFIX" -DUKKU_BUILD_TESTS=ON
cmake --build build
ctest --test-dir build --output-on-failure
cmake --install build --prefix "$SDK_PREFIX"
```

```cmake
find_package(ukkuRuntime CONFIG REQUIRED)
target_link_libraries(app PRIVATE ukku::runtime)
```

## Build with Conan

Use a Conan 2 profile with `compiler.cppstd=20` or later. From the C++ SDK directory,
export the included libcurl recipe and create the runtime package.

```sh
conan export packaging/libcurl
conan create . -s compiler.cppstd=20 --build=missing
```

Require `ukku-runtime/0.2.0` and generate CMake dependencies with Conan
`CMakeDeps` to use the same target.

## Check a secret key

For a single check, build the [authorization example](examples/authorize.cpp)
with `-DUKKU_BUILD_TESTS=ON`. Use the private directory for `replica-a`
with the inventory key in `consumer.key`.

```sh
build/ukku_runtime_example "$UKKU_VALIDATOR_URL" "$UKKU_EXAMPLE_BUNDLE_DIR" \
  "$UKKU_VALIDATOR_CA_FILE" inventory:read
```
