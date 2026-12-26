# Export inventory in Java or Kotlin

Use a secret key to export stock levels as CSV. Use a publishable key
to list product codes without quantities.

Use the [ukku-integration skill](https://ukku.io/SKILL.md)
to adapt the example to your application.

Use JDK 17 or later and Gradle 9.9.4. [Prepare the sandbox](../README.md#prepare-a-sandbox)
and choose [online validation](../README.md#validate-online) or
[Outpost](../README.md#use-outpost). The JVM must trust the validator’s HTTPS certificate.

Save the secret key in `consumer.key` and the publishable key in `catalog.key`
inside the private bundle directory. Run either example from this directory.
Each command obtains a lease, checks the key and releases the lease.
Use the CSV only if the command succeeds.

## Java

[Inventory.java](src/main/java/Inventory.java)

```sh
gradle -q run --args=inventory
gradle -q run --args=catalog
```

## Kotlin

[Inventory.kt](src/main/kotlin/Inventory.kt)

```sh
gradle -q run -Planguage=kotlin --args=inventory
gradle -q run -Planguage=kotlin --args=catalog
```

## Advanced example

### Approve one export

Use [one-time authorization](../README.md#approve-one-export) to let a
signed-in user start an approved inventory export within 60 seconds.

Pass the current [HTTPS request](src/main/java/ExportExchange.java) and your
runtime client to [Exports.handle](src/main/java/Exports.java) in Java or
[handleExport](src/main/kotlin/Exports.kt) in Kotlin. Use the connection’s
peer address for direct requests. Return the handler’s HTTP status and include
the token only in a successful approval response.

Run the same checks for both languages.

```sh
gradle checkExports
```
