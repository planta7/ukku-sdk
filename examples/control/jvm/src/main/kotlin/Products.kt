import io.ukku.control.ControlClient
import java.net.URI
import kotlin.system.exitProcess

private fun required(name: String): String =
    System.getenv(name)?.trim()?.takeIf { it.isNotEmpty() } ?: error(name)

private fun controlOrigin(): String {
    val url = URI.create(System.getenv("UKKU_API_URL") ?: "https://console.ukku.io")
    val local = url.host in setOf("127.0.0.1", "[::1]", "localhost")
    require(url.scheme == "https" || (local && url.scheme == "http"))
    require(url.host != null && url.userInfo == null && url.query == null && url.fragment == null)
    require(url.path.isEmpty() || url.path == "/")
    return "${url.scheme}://${url.rawAuthority}"
}

fun main() {
    try {
        val token = required("UKKU_OPERATOR_TOKEN")
        val id = required("UKKU_ORGANIZATION_ID")
        ControlClient(controlOrigin()) { token }.use { client ->
            val memberships = client.organizations().list().send().json().items()
            check(memberships.orEmpty().any { it.id() == id && it.status().toString() == "active" })

            val org = client.organization(id)
            val products = org.products().list().limit(25).send().json().items()
            products.take(25).forEach { println(it.slug()) }
        }
    } catch (e: Exception) {
        System.err.println("Could not list products. Check your token, organization and access.")
        exitProcess(1)
    }
}
