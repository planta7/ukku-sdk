import io.ukku.runtime.Models.ValidationRequestKeyKind
import io.ukku.runtime.RuntimeClient.Decision
import java.io.IOException

private class Request : ExportExchange {
    var route = "/exports/authorize"
    var user = "owner"
    var job = ExportExchange.Approval("export-1", user, "store")
    var peer = "192.0.2.1"
    val headers = mutableMapOf(
        "X-API-Key" to listOf("example"), "Origin" to listOf("https://shop.example"),
        "X-Forwarded-For" to listOf("192.0.2.99")
    )
    val response = mutableMapOf<String, String>()
    val jobs = mutableListOf<String>()
    var issued: String? = null

    override fun method() = "POST"
    override fun path() = route
    override fun authenticatedUser() = user
    override fun approvedExport(userId: String) = job
    override fun headerValues(name: String) = headers[name].orEmpty()
    override fun peerAddress() = peer
    override fun enqueueOnce(operationId: String) { jobs.add(operationId) }
    override fun setResponseHeader(name: String, value: String) { response[name] = value }
    override fun setTokenBody(token: String) { issued = token }
}

private fun verify(handle: (ExportExchange, ExportExchange.Validator) -> Int) {
    val request = Request()
    var now = 0L
    var checks = 0
    val tokens = mutableMapOf<String, Pair<String, Long>>()
    fun decision(reason: String, token: String? = null, retry: Long? = null) =
        Decision(reason == "valid", reason, null, null, null, null, retry, token)

    val validator = ExportExchange.Validator { input ->
        checks++
        check(input.apiKey() == "example" && input.keyKind() == ValidationRequestKeyKind.PUBLISHABLE)
        check(input.scope() == "exports:create" && input.consumerId() == "store")
        check(input.operationId() == request.job.id() && input.clientIp() == request.peer)
        val token = input.authorizationToken()
        when {
            input.origin() != "https://shop.example" -> decision("origin_denied")
            input.clientIp() == "192.0.2.2" -> decision("ip_rate_limited", retry = 2)
            input.issueAuthorizationSeconds() != null -> {
                check(input.issueAuthorizationSeconds() == 60L && token == null)
                val issued = "sample-$checks"
                tokens[issued] = input.operationId() to now + 60
                decision("authorization_issued", issued)
            }
            token == "timeout" -> throw IOException()
            else -> {
                val approval = tokens[token]
                if (approval == null || approval.first != input.operationId() || approval.second <= now) {
                    decision("authorization_invalid")
                } else {
                    tokens.remove(token)
                    decision("valid")
                }
            }
        }
    }

    fun send(status: Int, token: String? = null): String? {
        request.response.clear()
        request.issued = null
        request.route = if (token == null) "/exports/authorize" else "/exports"
        request.headers["X-Export-Token"] = listOfNotNull(token)
        check(handle(request, validator) == status)
        check(request.response["Cache-Control"] == "no-store")
        check((request.issued != null) == (status == 200))
        if (status == 429) check(request.response["Retry-After"] == "2")
        return request.issued
    }

    request.user = ""
    send(401)
    request.user = "other"
    send(403)
    request.user = "owner"
    request.job = ExportExchange.Approval("export-1", "owner", "")
    send(403)
    request.job = ExportExchange.Approval("export-1", "owner", "store")
    request.headers.remove("Origin")
    send(403)
    request.headers["Origin"] = listOf("https://shop.example")
    send(403, "")
    check(checks == 0)
    request.route = "/exports/authorize"
    check(handle(request) { decision("valid") } == 403)
    check(handle(request) { decision("authorization_issued") } == 403)
    request.headers["Origin"] = listOf("https://other.example")
    send(403)
    request.headers["Origin"] = listOf("https://shop.example")
    request.peer = "192.0.2.2"
    send(429)
    request.peer = "192.0.2.1"
    val expired = send(200)!!
    now += 60
    send(403, expired)
    val token = send(200)!!
    request.job = ExportExchange.Approval("export-2", "owner", "store")
    send(403, token)
    request.job = ExportExchange.Approval("export-1", "owner", "store")
    request.user = "other"
    send(403, token)
    request.user = "owner"
    send(503, "timeout")
    check(request.jobs.isEmpty())
    send(202, token)
    send(403, token)
    check(request.jobs == listOf("export-1"))
}

fun main() {
    verify(Exports::handle)
    verify(::handleExport)
}
