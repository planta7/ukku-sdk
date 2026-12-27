import java.util.concurrent.ConcurrentLinkedQueue
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors

private typealias Request = KotlinExports.Request
private typealias Job = KotlinExports.Job

private fun denied(block: () -> Unit) {
    check(runCatching(block).isFailure) { "Unexpected access" }
}

private fun checkReads(readCommand: (String, String, (String, String, Boolean) -> Boolean) -> String) {
    val outputs = mapOf(
        "inventory" to "SKU,Quantity\nA100,12",
        "catalog" to "SKU\nA100",
        "report" to """{"report":"ready"}""",
    )
    for ((command, output) in outputs) {
        val scope = if (command == "report") "reports:read" else "$command:read"
        val publishable = command == "catalog"
        val result = readCommand(command, "fixture") { key, requested, public ->
            key == "fixture" && scope == requested && public == publishable
        }
        check(result == output)
        denied { readCommand(command, " ") { _, _, _ -> true } }
        denied { readCommand(command, "fixture") { _, _, public -> public != publishable } }
        denied { readCommand(command, "fixture") { _, permission, _ -> permission != scope } }
        denied { readCommand(command, "fixture") { _, _, _ -> false } }
        denied { readCommand(command, "fixture") { _, _, _ -> error("Validator unavailable") } }
    }
    denied { readCommand("unknown", "fixture") { _, _, _ -> true } }
}

private val owner = Request("alice", "retail", "public-fixture", "https://shop.example", "192.0.2.1")

// Stand in for the SDK at the handlers' boundary. No credentials or network are needed.
private class Fixture {
    var allow = true
    var unavailable = false
    var emptyToken = false
    var attempts = 0
    var issues = 0
    var redemptions = 0
    val jobs = ConcurrentLinkedQueue<Job>()
    val approvals = mutableMapOf<String, String>()

    fun limit(user: String) = user == owner.user && allow

    fun issue(request: Request, id: String): String {
        attempts++
        check(!unavailable && request == owner)
        if (emptyToken) return ""
        val token = "approval-${++issues}"
        approvals[token] = id
        return token
    }

    fun redeem(request: Request, id: String, token: String) {
        attempts++
        check(!unavailable && request == owner && approvals[token] == id)
        // Leave the token valid here so a replay also tests the application's reservation.
        redemptions++
    }
}

private class Handlers(
    val save: (Request, List<String>) -> String,
    val authorize: (Request, String) -> String,
    val export: (Request, String, String?) -> Unit,
)

private fun kotlinHandlers(fixture: Fixture): Handlers {
    val auth = object : KotlinExports.Authorizer {
        override fun issue(request: Request, id: String) = fixture.issue(request, id)
        override fun redeem(request: Request, id: String, token: String) = fixture.redeem(request, id, token)
    }
    val handlers = KotlinExports(auth, fixture::limit) { fixture.jobs.add(it) }
    return Handlers(handlers::save, { request, id ->
        val approval = handlers.authorize(request, id)
        check(approval.headers["Cache-Control"] == "no-store")
        approval.token
    }, handlers::export)
}

private fun javaHandlers(fixture: Fixture): Handlers {
    fun Request.java() = Exports.Request(user, consumer, key, origin, clientIp)
    fun Exports.Request.kotlin() = Request(user(), consumer(), key(), origin(), clientIp())

    val auth = object : Exports.Authorizer {
        override fun issue(request: Exports.Request, id: String) = fixture.issue(request.kotlin(), id)
        override fun redeem(request: Exports.Request, id: String, token: String) =
            fixture.redeem(request.kotlin(), id, token)
    }
    val handlers = Exports(auth, fixture::limit) { fixture.jobs.add(Job(it.id(), it.skus())) }
    return Handlers(
        { request, skus -> handlers.save(request.java(), skus) },
        { request, id ->
            val approval = handlers.authorize(request.java(), id)
            check(approval.headers()["Cache-Control"] == "no-store")
            approval.token()
        },
        { request, id, token -> handlers.export(request.java(), id, token) },
    )
}

private fun checkExports(create: (Fixture) -> Handlers) {
    val fixture = Fixture()
    val handlers = create(fixture)
    val selection = mutableListOf("A100")
    val id = handlers.save(owner, selection)
    selection.add("B200")
    val other = handlers.save(owner, selection)
    check(id != other)

    denied { handlers.export(owner, id, "unissued") }
    fixture.allow = false
    denied { handlers.authorize(owner, id) }
    check(fixture.attempts == 0)
    fixture.allow = true
    fixture.unavailable = true
    denied { handlers.authorize(owner, id) }
    fixture.unavailable = false
    fixture.emptyToken = true
    denied { handlers.authorize(owner, id) }
    fixture.emptyToken = false
    check(fixture.issues == 0)

    val token = handlers.authorize(owner, id)
    val afterApproval = fixture.attempts
    for (changed in listOf(
        owner.copy(user = "bob"),
        owner.copy(consumer = "other"),
        owner.copy(key = "different-key"),
        owner.copy(origin = "https://other.example"),
        owner.copy(clientIp = "192.0.2.2"),
    )) {
        denied { handlers.authorize(changed, id) }
        denied { handlers.export(changed, id, token) }
    }
    denied { handlers.export(owner, id, null) }
    denied { handlers.export(owner, id, " ") }
    check(fixture.attempts == afterApproval)
    handlers.authorize(owner, other)
    denied { handlers.export(owner, other, token) }
    fixture.unavailable = true
    denied { handlers.export(owner, id, token) }
    fixture.unavailable = false
    fixture.approvals.remove(token) // The approval has expired.
    denied { handlers.export(owner, id, token) }
    check(fixture.jobs.isEmpty() && fixture.redemptions == 0)

    val renewed = handlers.authorize(owner, id)
    val workers = Executors.newFixedThreadPool(2)
    try {
        val ready = CountDownLatch(2)
        val results = List(2) {
            workers.submit<Boolean> {
                ready.countDown()
                ready.await()
                runCatching { handlers.export(owner, id, renewed) }.isSuccess
            }
        }
        check(results.count { it.get() } == 1)
    } finally {
        workers.shutdownNow()
    }
    denied { handlers.export(owner, id, renewed) }
    denied { handlers.authorize(owner, id) }
    check(fixture.redemptions == 1)
    check(fixture.jobs.single() == Job(id, listOf("A100")))
}

fun main() {
    checkReads { command, key, allowed ->
        read(command, key, { k, scope -> allowed(k, scope, false) }, { k, scope -> allowed(k, scope, true) })
    }
    checkReads { command, key, allowed ->
        Inventory.read(command, key, { k, scope -> allowed(k, scope, false) }, { k, scope -> allowed(k, scope, true) })
    }
    checkExports(::javaHandlers)
    checkExports(::kotlinHandlers)
    println("Java and Kotlin inventory and export checks passed.")
}
