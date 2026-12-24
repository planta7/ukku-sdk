import io.ukku.runtime.Models.ValidationRequestKeyKind
import io.ukku.runtime.RuntimeClient
import java.nio.file.Files
import java.nio.file.Path
import kotlin.system.exitProcess

fun readStock(client: RuntimeClient, key: String, catalog: Boolean): String {
    val decision = if (catalog) {
        client.validate(key, "catalog:read", ValidationRequestKeyKind.PUBLISHABLE, null)
    } else {
        client.validate(key, "inventory:read", ValidationRequestKeyKind.SECRET, null)
    }
    check(decision.valid()) { "Access denied" }
    return if (catalog) "SKU\nA100" else "SKU,Quantity\nA100,12"
}

fun main(args: Array<String>) {
    try {
        val catalog = when (args.single()) {
            "catalog" -> true
            "inventory" -> false
            else -> error("Expected inventory or catalog")
        }
        val bundle = Path.of(System.getenv("UKKU_EXAMPLE_BUNDLE_DIR"))
        val key = Files.readString(bundle.resolve(if (catalog) "catalog.key" else "consumer.key")).trim()
        require(key.isNotEmpty())
        Inventory.connect(bundle).use { client ->
            client.ensureLease()
            try {
                println(readStock(client, key, catalog))
            } finally {
                client.release()
            }
        }
    } catch (e: Exception) {
        System.err.println("Cannot read data. Check the command, credentials and validator.")
        exitProcess(1)
    }
}
