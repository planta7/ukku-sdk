using System.Net;
using Ukku.Runtime;

// The application saves these values only after checking the user's access.
// A single SKU keeps the approved selection immutable in this example.
internal sealed record SavedExport(
    string Id, string Owner, string Consumer, string Sku, string ApiKey, string Origin, IPAddress Address);

internal sealed record ExportRequest(
    string Id, string User, string Consumer, string ApiKey, string Origin, IPAddress Address);

internal sealed record ExportResponse(int Status, string? Token = null)
{
    public string CacheControl => "no-store";
}

internal interface IApprovals
{
    Task<string> IssueAsync(Check input, string id);
    Task RedeemAsync(Check input, string id, string token);
}

internal sealed class UkkuApprovals(RuntimeClient client) : IApprovals
{
    public async Task<string> IssueAsync(Check input, string id)
    {
        var approval = await client.IssueAuthorizationAsync(input, id, 60);
        return approval.Token;
    }

    public async Task RedeemAsync(Check input, string id, string token)
    {
        await client.RedeemAuthorizationAsync(input, id, token);
    }
}

internal sealed class ExportHandlers(IApprovals approvals, IEnumerable<SavedExport> saved)
{
    private readonly Dictionary<string, SavedExport> exports = saved.ToDictionary(row => row.Id);
    private readonly Dictionary<string, long> lastAttempt = new();
    private readonly HashSet<string> pending = new();
    private readonly Dictionary<string, string> jobs = new();
    private readonly Lock gate = new();

    public string? QueuedSku(string id)
    {
        lock (gate) return jobs.GetValueOrDefault(id);
    }

    private SavedExport? Lookup(ExportRequest request)
    {
        if (!exports.TryGetValue(request.Id, out var item) ||
            string.IsNullOrWhiteSpace(item.Id) || string.IsNullOrWhiteSpace(item.Owner) ||
            string.IsNullOrWhiteSpace(item.Consumer) || string.IsNullOrWhiteSpace(item.ApiKey) ||
            string.IsNullOrWhiteSpace(item.Origin) || item.Address is null ||
            request.User != item.Owner || request.Consumer != item.Consumer ||
            request.ApiKey != item.ApiKey || request.Origin != item.Origin ||
            !item.Address.Equals(request.Address)) return null;

        return item;
    }

    private static Check Context(ExportRequest request) => new()
    {
        ApiKey = request.ApiKey,
        Scope = "exports:create",
        Origin = request.Origin,
        ClientIp = request.Address.ToString(),
        ConsumerId = request.Consumer
    };

    // POST /exports/authorize
    public async Task<ExportResponse> AuthorizeAsync(ExportRequest request)
    {
        if (Lookup(request) is not { } item) return new(403);
        lock (gate)
        {
            if (pending.Contains(item.Id) || jobs.ContainsKey(item.Id)) return new(409);
            var now = Environment.TickCount64;
            if (lastAttempt.TryGetValue(item.Owner, out var last) && now - last < 60_000)
                return new(429);
            lastAttempt[item.Owner] = now;
        }

        try
        {
            var token = await approvals.IssueAsync(Context(request), item.Id);
            return string.IsNullOrWhiteSpace(token) ? new(403) : new(200, token);
        }
        catch (Exception)
        {
            return new(403);
        }
    }

    // POST /exports. Reserve before the await so only one redemption is in flight.
    public async Task<ExportResponse> ExportAsync(ExportRequest request, string? token)
    {
        if (Lookup(request) is not { } item) return new(403);
        if (string.IsNullOrWhiteSpace(token)) return new(400);
        lock (gate)
        {
            if (jobs.ContainsKey(item.Id) || !pending.Add(item.Id)) return new(409);
        }

        try
        {
            await approvals.RedeemAsync(Context(request), item.Id, token);
            lock (gate) jobs.Add(item.Id, item.Sku);
            return new(202);
        }
        catch (Exception)
        {
            return new(403);
        }
        finally
        {
            lock (gate) pending.Remove(item.Id);
        }
    }
}
