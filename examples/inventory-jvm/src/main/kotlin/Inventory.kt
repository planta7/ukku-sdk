import io.ukku.runtime.RuntimeClient
import io.ukku.runtime.StartOptions
import io.ukku.runtime.Ukku
import java.nio.file.Files
import java.nio.file.Path
import java.security.KeyStore
import java.security.cert.CertificateFactory
import javax.net.ssl.TrustManagerFactory
import javax.net.ssl.X509TrustManager
import kotlin.system.exitProcess

private fun start(): RuntimeClient {
    val ca = System.getenv("UKKU_VALIDATOR_CA_FILE") ?: return Ukku.start()
    val roots = KeyStore.getInstance(KeyStore.getDefaultType())
    roots.load(null, null)
    Files.newInputStream(Path.of(ca)).use { input ->
        val certificates = CertificateFactory.getInstance("X.509").generateCertificates(input)
        require(certificates.isNotEmpty())
        certificates.forEachIndexed { index, certificate -> roots.setCertificateEntry("root-$index", certificate) }
    }
    val factory = TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm())
    factory.init(roots)
    val trust = factory.trustManagers.filterIsInstance<X509TrustManager>().first()
    return RuntimeClient.start(StartOptions().trust(trust))
}

fun read(
    command: String,
    key: String,
    secret: (key: String, scope: String) -> Boolean,
    publishable: (key: String, scope: String) -> Boolean,
): String {
    require(key.isNotBlank())
    val allowed = when (command) {
        "inventory" -> secret(key, "inventory:read")
        "catalog" -> publishable(key, "catalog:read")
        "report" -> secret(key, "reports:read")
        else -> error("Unknown command")
    }
    check(allowed)
    return when (command) {
        "inventory" -> "SKU,Quantity\nA100,12"
        "catalog" -> "SKU\nA100"
        "report" -> """{"report":"ready"}"""
        else -> error("Unknown command")
    }
}

fun main(args: Array<String>) {
    val command = args.singleOrNull()
    if (command == null || command !in setOf("inventory", "catalog", "report")) {
        System.err.println("Usage: InventoryKt inventory|catalog|report")
        exitProcess(2)
    }
    try {
        val directory = Path.of(System.getenv("UKKU_EXAMPLE_BUNDLE_DIR") ?: ".")
        val file = if (command == "catalog") "catalog.key" else "consumer.key"
        val key = Files.readString(directory.resolve(file)).trim()
        require(key.isNotEmpty())
        val output = start().use { client ->
            read(
                command, key,
                secret = { apiKey, scope -> client.check(apiKey, scope).allowed() },
                publishable = { apiKey, scope -> client.checkPublic(apiKey, scope).allowed() },
            )
        }
        println(output)
    } catch (e: Exception) {
        System.err.println("Read failed. Check your credentials, access and validator.")
        exitProcess(1)
    }
}
