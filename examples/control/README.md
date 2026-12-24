# List products with the Control SDK

List up to 25 product slugs for the organization you select. An empty list
means the request succeeded and there are no products to show.

These examples were generated with the [ukku-integration skill](https://ukku.io/SKILL.md)
provided by ukku.

## Choose an organization

Use a trusted backend. Supply your operator bearer token through
`UKKU_OPERATOR_TOKEN` from your secret store. Choose the UUID of an active
membership from [your organizations](https://ukku.io/docs/control#identity-organizations-and-control-access).
You need administrator access to list products. Complete passkey verification
first if the organization requires it.

```sh
export UKKU_CONTROL_URL=https://console.ukku.io
export UKKU_ORGANIZATION_ID='<organization-uuid>'
```

Each example checks your membership before calling `GET /products`. If access
is denied, check your session and permissions for the selected organization.

## Go

Run [main.go](go/main.go) with Go 1.27.5 or later.

```sh
cd go
go mod tidy
go run .
```

## TypeScript

Run [products.ts](typescript/products.ts) with Node.js 26.15.1.

```sh
cd typescript
npm install
npm start
```

## Java

Run [Products.java](jvm/src/main/java/Products.java) with JDK 17 or later and Gradle 9.9.4.

```sh
cd jvm
gradle -q run
```

## Kotlin

Run [Products.kt](jvm/src/main/kotlin/Products.kt) with JDK 17 or later and Gradle 9.9.4.

```sh
cd jvm
gradle -q run -Planguage=kotlin
```
