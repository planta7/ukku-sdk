import io.ukku.runtime.Models.ValidationRequest;
import io.ukku.runtime.RuntimeClient;
import java.io.IOException;
import java.security.GeneralSecurityException;
import java.util.List;

/** Bind these operations to the current HTTPS request and the signed-in user's session. */
public interface ExportExchange {
    record Approval(String id, String ownerId, String consumerId) {}

    @FunctionalInterface
    interface Validator {
        RuntimeClient.Decision validate(ValidationRequest request) throws IOException, GeneralSecurityException;
    }

    String method();
    String path();
    List<String> headerValues(String name);
    String peerAddress();
    String authenticatedUser();
    Approval approvedExport(String userId);
    void enqueueOnce(String operationId);

    void setResponseHeader(String name, String value);
    void setTokenBody(String token);

    default String singleHeader(String name) {
        var values = headerValues(name);
        return values.size() == 1 ? values.get(0) : "";
    }
}
