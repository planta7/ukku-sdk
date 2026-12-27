import io.ukku.runtime.RuntimeClient;
import io.ukku.runtime.StartOptions;
import io.ukku.runtime.Ukku;
import java.nio.file.Files;
import java.nio.file.Path;
import java.security.KeyStore;
import java.security.cert.CertificateFactory;
import java.util.Set;
import javax.net.ssl.TrustManagerFactory;
import javax.net.ssl.X509TrustManager;

public final class Inventory {
    private static RuntimeClient start() throws Exception {
        String ca = System.getenv("UKKU_VALIDATOR_CA_FILE");
        if (ca == null) return Ukku.start();

        var roots = KeyStore.getInstance(KeyStore.getDefaultType());
        roots.load(null, null);
        try (var input = Files.newInputStream(Path.of(ca))) {
            var certificates = CertificateFactory.getInstance("X.509").generateCertificates(input);
            if (certificates.isEmpty()) throw new IllegalArgumentException("Empty CA bundle");
            for (var certificate : certificates) {
                roots.setCertificateEntry("root-" + roots.size(), certificate);
            }
        }
        var factory = TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm());
        factory.init(roots);
        for (var manager : factory.getTrustManagers()) {
            if (manager instanceof X509TrustManager trust) {
                return RuntimeClient.start(new StartOptions().trust(trust));
            }
        }
        throw new IllegalStateException("Missing X.509 trust manager");
    }

    @FunctionalInterface
    interface Check {
        boolean allowed(String key, String scope) throws Exception;
    }

    static String read(String command, String key, Check secret, Check publishable) throws Exception {
        if (key.isBlank()) throw new IllegalArgumentException("Missing key");
        boolean allowed = switch (command) {
            case "inventory" -> secret.allowed(key, "inventory:read");
            case "catalog" -> publishable.allowed(key, "catalog:read");
            case "report" -> secret.allowed(key, "reports:read");
            default -> throw new IllegalArgumentException("Unknown command");
        };
        if (!allowed) throw new SecurityException("Access denied");
        return switch (command) {
            case "inventory" -> "SKU,Quantity\nA100,12";
            case "catalog" -> "SKU\nA100";
            case "report" -> "{\"report\":\"ready\"}";
            default -> throw new IllegalArgumentException("Unknown command");
        };
    }

    public static void main(String[] args) {
        if (args.length != 1 || !Set.of("inventory", "catalog", "report").contains(args[0])) {
            System.err.println("Usage: Inventory inventory|catalog|report");
            System.exit(2);
        }
        try {
            String command = args[0];
            Path directory = Path.of(System.getenv().getOrDefault("UKKU_EXAMPLE_BUNDLE_DIR", "."));
            String file = "catalog".equals(command) ? "catalog.key" : "consumer.key";
            String key = Files.readString(directory.resolve(file)).strip();
            if (key.isEmpty()) throw new IllegalArgumentException("Empty key file");
            String output;
            try (var client = start()) {
                output = read(command, key,
                        (apiKey, scope) -> client.check(apiKey, scope).allowed(),
                        (apiKey, scope) -> client.checkPublic(apiKey, scope).allowed());
            }
            System.out.println(output);
        } catch (Exception e) {
            System.err.println("Read failed. Check your credentials, access and validator.");
            System.exit(1);
        }
    }
}
