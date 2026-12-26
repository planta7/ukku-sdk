# Export inventory in C++

Use a secret key to export stock levels as CSV. Use a publishable key
to list product codes without quantities.

Use the [ukku-integration skill](https://ukku.io/SKILL.md)
to adapt the example to your application.

## Build

Use C++20, CMake 4.5 or later and Conan 2 with a configured profile.

```sh
version=$(sed -n 's|^ukku-runtime/||p' conanfile.txt)
git clone --branch "v$version" --depth 1 https://github.com/planta7/ukku-sdk.git build/ukku-sdk
conan export build/ukku-sdk/cpp/packaging/libcurl
conan create build/ukku-sdk/cpp -s compiler.cppstd=20 --build=missing
conan install . --output-folder=build --build=missing -s build_type=Release -s compiler.cppstd=20
cmake -S . -B build -DCMAKE_TOOLCHAIN_FILE=build/conan_toolchain.cmake -DCMAKE_BUILD_TYPE=Release
cmake --build build --config Release
ctest --test-dir build -C Release --output-on-failure
```

## Run the export

[Prepare the sandbox](../README.md#prepare-a-sandbox) and choose
[online validation](../README.md#validate-online) or [Outpost](../README.md#use-outpost).
Save the secret key in `consumer.key` and the publishable key in `catalog.key`
inside the private bundle directory. Use one key per file. Set
`UKKU_VALIDATOR_CA_FILE` to a trusted CA bundle in PEM format.

```sh
./build/inventory "$UKKU_VALIDATOR_URL" "$UKKU_VALIDATOR_CA_FILE" "$UKKU_EXAMPLE_BUNDLE_DIR" "$UKKU_RUNTIME_INSTANCE_ID"
./build/inventory "$UKKU_VALIDATOR_URL" "$UKKU_VALIDATOR_CA_FILE" "$UKKU_EXAMPLE_BUNDLE_DIR" "$UKKU_RUNTIME_INSTANCE_ID" catalog
```

The replica ID names the directory with its instance key and lease state.
Check the exit code before using the CSV. A successful export returns 0,
invalid arguments or missing credentials return 2, a denial returns 3,
a rate limit returns 4 and a runtime or file error returns 5.

## Advanced example

### Approve one export

Use [one-time authorization](../README.md#approve-one-export) to let a
signed-in user start an approved inventory export within 60 seconds.

In your HTTPS service, pass the current request and your runtime client
to [inventory::handle_export](exports.hpp). Use the connection’s peer address
for direct requests. Return the handler’s HTTP status and include the token
only in a successful approval response.

After building the project, run the export checks.

```sh
ctest --test-dir build -C Release -R export_authorization --output-on-failure
```
