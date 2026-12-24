import io.ukku.runtime.RuntimeClient;
import io.ukku.runtime.Models.ValidationRequest;
import io.ukku.runtime.Models.ValidationRequestKeyKind;

public final class Exports {
    public static int handle(ExportExchange request, RuntimeClient client) {
        return handle(request, client::validate);
    }

    static int handle(ExportExchange request, ExportExchange.Validator validate) {
        request.setResponseHeader("Cache-Control", "no-store");
        boolean issuing = "/exports/authorize".equals(request.path());
        if (!"POST".equals(request.method()) || (!issuing && !"/exports".equals(request.path()))) return 404;

        try {
            var user = request.authenticatedUser();
            var key = request.singleHeader("X-API-Key");
            if (user == null || user.isBlank() || key.isBlank()) return 401;
            var job = request.approvedExport(user);
            if (job == null || !user.equals(job.ownerId()) || job.id() == null || job.id().isBlank()
                    || job.consumerId() == null || job.consumerId().isBlank()) return 403;

            var origin = request.singleHeader("Origin");
            var peer = request.peerAddress();
            if (origin.isBlank() || origin.equals("null") || peer == null || peer.isBlank()) return 403;
            var token = issuing ? null : request.singleHeader("X-Export-Token");
            if (!issuing && token.isBlank()) return 403;

            var input = new ValidationRequest(key, "exports:create", token, peer, job.consumerId(),
                    issuing ? 60L : null, ValidationRequestKeyKind.PUBLISHABLE, job.id(), origin, null);
            var decision = validate.validate(input);
            if ("ip_rate_limited".equals(decision.reason()) || "rate_limited".equals(decision.reason())) {
                if (decision.retryAfterSeconds() != null) {
                    request.setResponseHeader("Retry-After", decision.retryAfterSeconds().toString());
                }
                return 429;
            }
            if (issuing) {
                if (decision.valid() || !"authorization_issued".equals(decision.reason())
                        || decision.authorizationToken() == null || decision.authorizationToken().isBlank()) return 403;
                request.setTokenBody(decision.authorizationToken());
                return 200;
            }
            if (!decision.valid()) return 403;
            request.enqueueOnce(job.id());
            return 202;
        } catch (Exception e) {
            return 503;
        }
    }
}
