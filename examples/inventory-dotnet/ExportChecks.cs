using System.Net;
using Ukku.Runtime;

internal static class ExportChecks
{
    private static void Expect(bool condition)
    {
        if (!condition) throw new InvalidOperationException("Unexpected test result.");
    }

    private static readonly ExportRequest Request = new(
        "one", "user", "store", "public", "https://shop.example", IPAddress.Parse("192.0.2.1"));

    private static ExportHandlers Handlers(FakeApprovals fake)
    {
        var item = new SavedExport(Request.Id, Request.User, Request.Consumer, "A100",
            Request.ApiKey, Request.Origin, Request.Address);
        return new(fake, [item, item with { Id = "two", Sku = "B200" }]);
    }

    private sealed class FakeApprovals : IApprovals
    {
        public int Issues;
        public int Redemptions;
        public bool Expired;
        public bool Unavailable;
        public bool Empty;
        public TaskCompletionSource? Pause;
        private string? issuedFor;

        private static bool Valid(Check input) =>
            input.ApiKey == Request.ApiKey && input.Scope == "exports:create" &&
            input.Origin == Request.Origin && input.ClientIp == Request.Address.ToString() &&
            input.ConsumerId == Request.Consumer;

        public Task<string> IssueAsync(Check input, string id)
        {
            Issues++;
            if (!Valid(input) || Unavailable) throw new InvalidOperationException();
            issuedFor = id;
            return Task.FromResult(Empty ? "" : "once");
        }

        public async Task RedeemAsync(Check input, string id, string token)
        {
            Redemptions++;
            if (!Valid(input) || Expired || Unavailable || id != issuedFor || token != "once")
                throw new InvalidOperationException();
            if (Pause is not null) await Pause.Task;
            issuedFor = null;
        }
    }

    private static async Task ReadChecksAsync()
    {
        foreach (var (command, file, scope, publishable, output) in new[]
        {
            ("inventory", "consumer.key", "inventory:read", false, "SKU,Quantity\nA100,12"),
            ("catalog", "catalog.key", "catalog:read", true, "SKU\nA100"),
            ("report", "consumer.key", "reports:read", false, """{"report":"ready"}""")
        })
        {
            var route = Inventory.Lookup(command)!;
            Expect(route.KeyFile == file);
            var expected = publishable ? "public" : "secret";
            Inventory.Reader ReaderFor(string granted) => new(
                (key, permission) => Task.FromResult(!publishable && key == expected && permission == granted),
                (key, permission) => Task.FromResult(publishable && key == expected && permission == granted));
            var reader = ReaderFor(scope);
            Expect(await Inventory.ReadAsync(route, expected, reader) == output);
            var guarded = route with { Produce = () => throw new InvalidOperationException() };
            Expect(await Inventory.ReadAsync(guarded, publishable ? "secret" : "public", reader) is null);
            Expect(await Inventory.ReadAsync(guarded, expected, ReaderFor("wrong")) is null);
            var unavailable = new Inventory.Reader((_, _) => throw new IOException(), (_, _) => throw new IOException());
            Expect(await Inventory.ReadAsync(guarded, "", unavailable) is null);
            var denied = new Inventory.Reader((_, _) => Task.FromResult(false), (_, _) => Task.FromResult(false));
            Expect(await Inventory.ReadAsync(guarded, expected, denied) is null);
            try
            {
                await Inventory.ReadAsync(guarded, expected, unavailable);
                throw new InvalidOperationException("Validation failure was ignored.");
            }
            catch (IOException) { }
        }
        Expect(Inventory.Lookup("unknown") is null);
    }

    public static async Task RunAsync()
    {
        await ReadChecksAsync();
        var fake = new FakeApprovals();
        var app = Handlers(fake);
        foreach (var other in new[]
        {
            Request with { Id = "missing" }, Request with { User = "other" },
            Request with { Consumer = "other" }, Request with { Consumer = "" },
            Request with { ApiKey = "" }, Request with { ApiKey = "other" },
            Request with { Origin = "" }, Request with { Origin = "https://other.example" },
            Request with { Address = IPAddress.Parse("192.0.2.2") }
        })
        {
            Expect((await app.AuthorizeAsync(other)).Status == 403);
            Expect((await app.ExportAsync(other, "once")).Status == 403);
        }
        Expect(fake.Issues == 0 && fake.Redemptions == 0);
        var response = await app.AuthorizeAsync(Request);
        Expect(response is { Status: 200, Token: "once", CacheControl: "no-store" });
        Expect(app.QueuedSku("one") is null);
        var second = Request with { Id = "two" };
        Expect((await app.AuthorizeAsync(second)).Status == 429 && fake.Issues == 1);
        Expect((await app.ExportAsync(Request, null)).Status == 400 && fake.Redemptions == 0);
        Expect((await app.ExportAsync(second, response.Token)).Status == 403);
        Expect(app.QueuedSku("two") is null);
        foreach (var unavailable in new[] { false, true })
        {
            var issue = new FakeApprovals { Unavailable = unavailable, Empty = !unavailable };
            var rejected = await Handlers(issue).AuthorizeAsync(Request);
            Expect(rejected is { Status: 403, Token: null });

            var redeem = new FakeApprovals();
            var isolated = Handlers(redeem);
            var approval = await isolated.AuthorizeAsync(Request);
            redeem.Expired = !unavailable;
            redeem.Unavailable = unavailable;
            Expect((await isolated.ExportAsync(Request, approval.Token)).Status == 403);
            Expect(isolated.QueuedSku("one") is null);
        }

        fake.Pause = new();
        var first = app.ExportAsync(Request, response.Token);
        Expect((await app.ExportAsync(Request, response.Token)).Status == 409);
        Expect(app.QueuedSku("one") is null);
        fake.Pause.SetResult();
        Expect((await first).Status == 202 && app.QueuedSku("one") == "A100");
        Expect((await app.ExportAsync(Request, response.Token)).Status == 409);
        Expect(fake.Redemptions == 2);
    }
}
