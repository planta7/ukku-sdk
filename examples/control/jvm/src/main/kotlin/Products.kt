import io.ukku.control.ControlClient
import io.ukku.control.Models.OrganizationStatus
import kotlin.system.exitProcess

fun main() {
    try {
        val origin = System.getenv("UKKU_CONTROL_URL")
        val token = System.getenv("UKKU_OPERATOR_TOKEN")
        val organization = System.getenv("UKKU_ORGANIZATION_ID")
        require(!token.isNullOrBlank() && !organization.isNullOrBlank())
        ControlClient(origin) { token }.use { client ->
            val memberships = client.listOrganizations().send().json().items()
            check(memberships.orEmpty().any { it.id() == organization && it.status() == OrganizationStatus.ACTIVE })
            val page = client.listProducts(organization).limit(25).send().json()
            for (product in page.items()) println(product.slug())
        }
    } catch (e: Exception) {
        System.err.println("Cannot list products. Check your session and administrator access to the selected organization.")
        exitProcess(1)
    }
}
