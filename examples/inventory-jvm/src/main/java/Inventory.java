import io.ukku.runtime.Models.ValidationRequestKeyKind;
import io.ukku.runtime.RuntimeClient;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.security.GeneralSecurityException;

public final class Inventory {
    static RuntimeClient connect(Path bundle) throws IOException, GeneralSecurityException {
        var replica = bundle.resolve("replica-a");
        return new RuntimeClient(System.getenv("UKKU_VALIDATOR_URL"), bundle.resolve("license.json"),
                bundle.resolve("enrollment.pem"), replica.resolve("instance.pem"),
                System.getenv("UKKU_RUNTIME_INSTANCE_ID"), replica.resolve("lease.json"));
    }

    static String read(RuntimeClient client, String key, boolean catalog)
            throws IOException, GeneralSecurityException {
        var decision = catalog
                ? client.validate(key, "catalog:read", ValidationRequestKeyKind.PUBLISHABLE, null)
                : client.validate(key, "inventory:read", ValidationRequestKeyKind.SECRET, null);
        if (!decision.valid()) throw new SecurityException("Access denied");
        return catalog ? "SKU\nA100" : "SKU,Quantity\nA100,12";
    }

    public static void main(String[] args) {
        try {
            boolean catalog = switch (args.length == 1 ? args[0] : "") {
                case "catalog" -> true;
                case "inventory" -> false;
                default -> throw new IllegalArgumentException("Expected inventory or catalog");
            };
            var bundle = Path.of(System.getenv("UKKU_EXAMPLE_BUNDLE_DIR"));
            var key = Files.readString(bundle.resolve(catalog ? "catalog.key" : "consumer.key")).strip();
            if (key.isEmpty()) throw new IllegalArgumentException("Missing key");
            try (var client = connect(bundle)) {
                client.ensureLease();
                try {
                    System.out.println(read(client, key, catalog));
                } finally {
                    client.release();
                }
            }
        } catch (Exception e) {
            System.err.println("Cannot read data. Check the command, credentials and validator.");
            System.exit(1);
        }
    }
}
