import io.ukku.runtime.RuntimeClient;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import java.util.concurrent.ConcurrentHashMap;
import java.util.function.Consumer;
import java.util.function.Predicate;

public final class Exports {
    // The application authenticates the user and looks up the consumer on every request.
    public record Request(String user, String consumer, String key, String origin, String clientIp) {
        public Request {
            if (user.isBlank() || consumer.isBlank() || key.isBlank() || origin.isBlank() || clientIp.isBlank()) {
                throw new IllegalArgumentException("Incomplete export request");
            }
        }

        RuntimeClient.Context context() {
            return new RuntimeClient.Context(origin, clientIp, consumer);
        }

        @Override public String toString() { return "Export request"; }
    }

    public record Approval(String token) {
        public Approval {
            if (token.isBlank()) throw new SecurityException("No authorization token");
        }

        public Map<String, String> headers() { return Map.of("Cache-Control", "no-store"); }
        @Override public String toString() { return "Export approval"; }
    }

    public record Job(String id, List<String> skus) {}

    public interface Authorizer {
        String issue(Request request, String id) throws Exception;
        void redeem(Request request, String id, String token) throws Exception;
    }

    public static Authorizer ukku(RuntimeClient client) {
        return new Authorizer() {
            public String issue(Request request, String id) throws Exception {
                return client.issueAuthorization(
                        request.key(), "exports:create", request.context(), id, 60).token();
            }

            public void redeem(Request request, String id, String token) throws Exception {
                client.redeemAuthorization(
                        request.key(), "exports:create", request.context(), id, token);
            }
        };
    }

    private static final class Selection {
        final Request owner;
        final Job job;
        boolean issued;
        boolean reserved;

        Selection(Request owner, Job job) {
            this.owner = owner;
            this.job = job;
        }
    }

    private final Map<String, Selection> selections = new ConcurrentHashMap<>();
    private final Authorizer authorizer;
    private final Predicate<String> allowApproval;
    private final Consumer<Job> enqueue;

    public Exports(Authorizer authorizer, Predicate<String> allowApproval, Consumer<Job> enqueue) {
        this.authorizer = authorizer;
        this.allowApproval = allowApproval;
        this.enqueue = enqueue;
    }

    // Only the backend may approve this user's selection.
    public String save(Request owner, List<String> approvedSkus) {
        if (approvedSkus.isEmpty()) throw new IllegalArgumentException("No approved items");
        String id = UUID.randomUUID().toString();
        var selection = new Selection(owner, new Job(id, List.copyOf(approvedSkus)));
        if (selections.putIfAbsent(id, selection) != null) throw new IllegalStateException();
        return id;
    }

    private Selection owned(Request request, String id) {
        var selection = selections.get(id);
        if (selection == null || !selection.owner.equals(request)) throw new SecurityException();
        return selection;
    }

    // POST /exports/authorize
    public Approval authorize(Request request, String id) throws Exception {
        var selection = owned(request, id);
        synchronized (selection) {
            if (selection.reserved || !allowApproval.test(request.user())) throw new SecurityException();
            var approval = new Approval(authorizer.issue(request, id));
            selection.issued = true;
            return approval;
        }
    }

    // POST /exports. Reserve before handing off so even a failed handoff cannot start a second job.
    public void export(Request request, String id, String token) throws Exception {
        var selection = owned(request, id);
        synchronized (selection) {
            if (!selection.issued || selection.reserved || token == null || token.isBlank()) {
                throw new SecurityException();
            }
            authorizer.redeem(request, id, token);
            selection.reserved = true;
        }
        enqueue.accept(selection.job);
    }
}
