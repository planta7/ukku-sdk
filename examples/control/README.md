# List an organization's products

Each command prints up to 25 product slugs, one per line. It reads one page
and exits successfully with no output if the page is empty. A missing input,
denied request or failed lookup produces a nonzero exit status.

These examples use the [ukku Control SDKs](https://ukku.io/docs/control-sdks)
on a trusted machine. All six commands follow the same sequence.

1. Call `GET /organizations` with the operator's token. This request has no
   `Ukku-Organization` header.
2. Find an active membership whose ID exactly matches the selected organization.
   Stop if the list is empty or the membership is missing or suspended.
3. Bind that UUID once. The SDK sets `Ukku-Organization` for
   `GET /products?limit=25`. If access fails, the command stops.

## Build and test locally

Start in this directory. Choose one language. The Python 3.12+ fixture
starts a temporary loopback server and launches the command with synthetic
credentials. It checks the bearer token, API version, membership lookup,
organization isolation, page limit, empty results and denial paths.
It needs no ukku account.

### Go

Use Go 1.27.5.

```sh
(cd go && go mod tidy && go build -o products .)
python3 test_products.py ./go/products
```

### TypeScript

Use Node.js 26 with native TypeScript support.

```sh
(cd typescript && npm install && npm run check)
python3 test_products.py node typescript/products.ts
```

### Java and Kotlin

Use Gradle with JDK 17 or newer. The distribution includes both entry points.

```sh
gradle -p jvm installDist
python3 test_products.py java -cp 'jvm/build/install/products/lib/*' Products
python3 test_products.py java -cp 'jvm/build/install/products/lib/*' ProductsKt
```

### Rust

Use stable Rust with the 2024 edition.

```sh
cargo build --manifest-path rust/Cargo.toml
python3 test_products.py ./rust/target/debug/ukku-control-example
```

### .NET

Use the .NET 11 SDK.

```sh
dotnet build dotnet/Control.csproj
python3 test_products.py dotnet dotnet/bin/Debug/net11.0/Control.dll
```

## Run with your organization

Choose an active membership and confirm the operator has permission to
read products. Provide the private operator token as `UKKU_OPERATOR_TOKEN`
through your secret manager. Set `UKKU_ORGANIZATION_ID` to the chosen UUID.
Keep tokens out of commands, shell history, logs and source control.

Leave `UKKU_API_URL` unset for `https://console.ukku.io`. An explicit
override must be a trusted HTTPS origin. The commands permit HTTP on
loopback for local fixtures. Never send a real token to a fixture.

Run the executable and arguments that follow `test_products.py` above.
For example, after building TypeScript, run `node typescript/products.ts`.
If the service requires a passkey, complete verification before trying
again. See the [Control guide](https://ukku.io/docs/control) for access
and organization selection.

For help adapting this project, use the [ukku integration skill](https://ukku.io/SKILL.md).
