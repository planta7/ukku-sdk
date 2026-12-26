using Ukku.Runtime;

static class ExportChecks
{
    internal static async Task Run()
    {
        static void Check(bool ok)
        {
            if (!ok) throw new InvalidOperationException("Unexpected export result");
        }
        var approve = new Request("POST", "/exports/authorize", "alice", "public", "https://shop.example",
            "192.0.2.1", null, new Approval("alice", "shop", "order-1"));
        var used = false;
        Task<Result> Validate(ValidationRequest input)
        {
            Check(input.ConsumerId == "shop" && input.OperationId == "order-1");
            Check(input.KeyKind == ValidationRequestKeyKind.Publishable);
            if (input.IssueAuthorizationSeconds == 60 && input.AuthorizationToken == null)
                return Task.FromResult(new Result(false, "authorization_issued", "sample"));
            if (used || input.AuthorizationToken != "sample") return Task.FromResult(new Result(false, "denied"));
            used = true;
            return Task.FromResult(new Result(true, "valid"));
        }
        var queued = 0;
        Task<Reply> Run(Request request) => Exports.Process(request, Validate, _ => queued++);
        var issued = await Run(approve);
        Check(issued.Status == 200 && issued.CacheControl == "no-store");
        var redeem = approve with { Path = "/exports", Token = issued.Token };
        Check((await Run(redeem with { User = "other" })).Status == 403);
        Check((await Run(redeem with { Token = "expired" })).Status == 403);
        Check((await Run(redeem with { Origin = "" })).Status == 403);
        Check(queued == 0 && (await Run(redeem)).Status == 202);
        Check((await Run(redeem)).Status == 403 && queued == 1);
    }
}
