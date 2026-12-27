import io.ukku.control.ControlClient;
import java.net.URI;
import java.util.Set;

public final class Products {
    private static String required(String name) {
        String value = System.getenv(name);
        if (value == null || value.isBlank()) throw new IllegalArgumentException(name);
        return value.strip();
    }

    private static String controlOrigin() {
        URI url = URI.create(System.getenv().getOrDefault("UKKU_API_URL", "https://console.ukku.io"));
        boolean local = Set.of("127.0.0.1", "[::1]", "localhost").contains(url.getHost());
        if (!("https".equals(url.getScheme()) || (local && "http".equals(url.getScheme())))
                || url.getUserInfo() != null || url.getQuery() != null || url.getFragment() != null
                || !Set.of("", "/").contains(url.getPath())) {
            throw new IllegalArgumentException("Invalid Control origin");
        }
        return url.getScheme() + "://" + url.getRawAuthority();
    }

    public static void main(String[] args) {
        try {
            String token = required("UKKU_OPERATOR_TOKEN");
            String id = required("UKKU_ORGANIZATION_ID");
            try (var client = new ControlClient(controlOrigin(), () -> token)) {
                var memberships = client.organizations().list().send().json().items();
                if (memberships == null || memberships.stream().noneMatch(entry ->
                        id.equals(entry.id()) && "active".equals(entry.status().toString()))) {
                    throw new IllegalStateException("No active membership");
                }

                var org = client.organization(id);
                var products = org.products().list().limit(25).send().json().items();
                products.stream().limit(25).forEach(product -> System.out.println(product.slug()));
            }
        } catch (Exception e) {
            System.err.println("Could not list products. Check your token, organization and access.");
            System.exit(1);
        }
    }
}
