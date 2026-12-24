import io.ukku.control.ControlClient;
import io.ukku.control.Models.OrganizationStatus;

public final class Products {
    public static void main(String[] args) {
        try {
            var origin = System.getenv("UKKU_CONTROL_URL");
            var token = System.getenv("UKKU_OPERATOR_TOKEN");
            var organization = System.getenv("UKKU_ORGANIZATION_ID");
            if (token == null || token.isBlank() || organization == null || organization.isBlank()) {
                throw new IllegalArgumentException("Missing operator or organization");
            }
            try (var client = new ControlClient(origin, () -> token)) {
                var memberships = client.listOrganizations().send().json().items();
                if (memberships == null || memberships.stream().noneMatch(org ->
                        organization.equals(org.id()) && org.status() == OrganizationStatus.ACTIVE)) {
                    throw new SecurityException("No active membership");
                }
                var page = client.listProducts(organization).limit(25L).send().json();
                for (var product : page.items()) System.out.println(product.slug());
            }
        } catch (Exception e) {
            System.err.println("Cannot list products. Check your session and administrator access to the selected organization.");
            System.exit(1);
        }
    }
}
