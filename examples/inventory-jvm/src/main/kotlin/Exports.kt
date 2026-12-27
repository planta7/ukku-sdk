import io.ukku.runtime.RuntimeClient
import java.util.UUID
import java.util.concurrent.ConcurrentHashMap

class KotlinExports(
    private val authorizer: Authorizer,
    private val allowApproval: (user: String) -> Boolean,
    private val enqueue: (Job) -> Unit,
) {
    // Resolve the user and consumer again on every authenticated request.
    data class Request(
        val user: String,
        val consumer: String,
        val key: String,
        val origin: String,
        val clientIp: String,
    ) {
        init {
            require(listOf(user, consumer, key, origin, clientIp).none { it.isBlank() })
        }

        fun context() = RuntimeClient.Context(origin, clientIp, consumer)
        override fun toString() = "Export request"
    }

    class Approval(val token: String) {
        init {
            check(token.isNotBlank())
        }

        val headers = mapOf("Cache-Control" to "no-store")
    }

    data class Job(val id: String, val skus: List<String>)

    interface Authorizer {
        fun issue(request: Request, id: String): String
        fun redeem(request: Request, id: String, token: String)
    }

    companion object {
        fun ukku(client: RuntimeClient) = object : Authorizer {
            override fun issue(request: Request, id: String): String =
                client.issueAuthorization(
                    request.key, "exports:create", request.context(), id, 60,
                ).token()

            override fun redeem(request: Request, id: String, token: String) {
                client.redeemAuthorization(
                    request.key, "exports:create", request.context(), id, token,
                )
            }
        }
    }

    private class Selection(val owner: Request, val job: Job) {
        var issued = false
        var reserved = false
    }

    private val selections = ConcurrentHashMap<String, Selection>()

    // Only the backend may approve this user's selection.
    fun save(owner: Request, approvedSkus: List<String>): String {
        require(approvedSkus.isNotEmpty())
        val id = UUID.randomUUID().toString()
        val selection = Selection(owner, Job(id, java.util.List.copyOf(approvedSkus)))
        check(selections.putIfAbsent(id, selection) == null)
        return id
    }

    private fun owned(request: Request, id: String): Selection =
        selections[id]?.takeIf { it.owner == request } ?: error("Access denied")

    // POST /exports/authorize
    fun authorize(request: Request, id: String): Approval {
        val selection = owned(request, id)
        synchronized(selection) {
            check(!selection.reserved && allowApproval(request.user))
            val approval = Approval(authorizer.issue(request, id))
            selection.issued = true
            return approval
        }
    }

    // POST /exports. Reserve before handing off, even if the queue might fail.
    fun export(request: Request, id: String, token: String?) {
        val selection = owned(request, id)
        synchronized(selection) {
            check(selection.issued && !selection.reserved && !token.isNullOrBlank())
            authorizer.redeem(request, id, token)
            selection.reserved = true
        }
        enqueue(selection.job)
    }
}
