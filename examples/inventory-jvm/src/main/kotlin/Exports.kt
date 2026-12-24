import io.ukku.runtime.RuntimeClient
import io.ukku.runtime.Models.ValidationRequest
import io.ukku.runtime.Models.ValidationRequestKeyKind

fun handleExport(request: ExportExchange, client: RuntimeClient): Int =
    handleExport(request, client::validate)

fun handleExport(request: ExportExchange, validate: ExportExchange.Validator): Int {
    request.setResponseHeader("Cache-Control", "no-store")
    val issuing = request.path() == "/exports/authorize"
    if (request.method() != "POST" || (!issuing && request.path() != "/exports")) return 404

    try {
        val user = request.authenticatedUser()
        val key = request.singleHeader("X-API-Key")
        if (user.isNullOrBlank() || key.isBlank()) return 401
        val job = request.approvedExport(user) ?: return 403
        if (job.ownerId() != user || job.id().isNullOrBlank() || job.consumerId().isNullOrBlank()) return 403

        val origin = request.singleHeader("Origin")
        val peer = request.peerAddress()
        if (origin.isBlank() || origin == "null" || peer.isNullOrBlank()) return 403
        val token = if (issuing) null else request.singleHeader("X-Export-Token")
        if (!issuing && token.isNullOrBlank()) return 403

        val input = ValidationRequest(
            key, "exports:create", token, peer, job.consumerId(), if (issuing) 60L else null,
            ValidationRequestKeyKind.PUBLISHABLE, job.id(), origin, null
        )
        val decision = validate.validate(input)
        if (decision.reason() == "ip_rate_limited" || decision.reason() == "rate_limited") {
            decision.retryAfterSeconds()?.let { request.setResponseHeader("Retry-After", it.toString()) }
            return 429
        }
        if (issuing) {
            val issued = decision.authorizationToken()
            if (decision.valid() || decision.reason() != "authorization_issued" || issued.isNullOrBlank()) return 403
            request.setTokenBody(issued)
            return 200
        }
        if (!decision.valid()) return 403
        request.enqueueOnce(job.id())
        return 202
    } catch (e: Exception) {
        return 503
    }
}
