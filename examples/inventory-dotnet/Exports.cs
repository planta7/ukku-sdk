using Ukku.Runtime;

// Populate from the authenticated session, approved server state and single headers.
// Reject duplicate X-API-Key, Origin and X-Export-Token headers at the HTTPS boundary.
record Approval(string Owner, string Consumer, string ExportId);
record Request(string Method, string Path, string User, string Key, string Origin,
    string Peer, string? Token, Approval? Approved);
record Result(bool Valid, string Reason, string? Token = null, long? Retry = null)
{
    public override string ToString() => Reason;
}
sealed class Reply(int status, string? token = null, long? retry = null)
{
    public int Status => status;
    public string? Token => token;
    public long? RetryAfter => retry;
    public string CacheControl => "no-store";
}

static class Exports
{
    internal static Task<Reply> Handle(Request request, RuntimeClient client, Action<string> enqueueOnce) =>
        Process(request, async input =>
        {
            var decision = await client.ValidateAsync(input);
            return new Result(decision.Valid, decision.Reason, decision.AuthorizationToken, decision.RetryAfterSeconds);
        }, enqueueOnce);

    internal static async Task<Reply> Process(Request request, Func<ValidationRequest, Task<Result>> validate,
        Action<string> enqueueOnce)
    {
        var issuing = request.Path == "/exports/authorize";
        if (request.Method != "POST" || !issuing && request.Path != "/exports") return new(404);
        if (string.IsNullOrWhiteSpace(request.User) || string.IsNullOrWhiteSpace(request.Key)) return new(401);
        var job = request.Approved;
        if (job == null || job.Owner != request.User || string.IsNullOrWhiteSpace(job.Consumer) ||
            string.IsNullOrWhiteSpace(job.ExportId) || string.IsNullOrWhiteSpace(request.Origin) ||
            request.Origin == "null" || string.IsNullOrWhiteSpace(request.Peer) ||
            !issuing && string.IsNullOrWhiteSpace(request.Token)) return new(403);
        try
        {
            var decision = await validate(new ValidationRequest
            {
                ApiKey = request.Key, Scope = "exports:create",
                KeyKind = ValidationRequestKeyKind.Publishable,
                ConsumerId = job.Consumer, OperationId = job.ExportId,
                Origin = request.Origin, ClientIp = request.Peer,
                IssueAuthorizationSeconds = issuing ? 60 : null,
                AuthorizationToken = issuing ? null : request.Token
            });
            if (decision.Reason is "rate_limited" or "ip_rate_limited") return new(429, retry: decision.Retry);
            if (issuing)
                return !decision.Valid && decision.Reason == "authorization_issued" && !string.IsNullOrWhiteSpace(decision.Token)
                    ? new(200, decision.Token) : new(403);
            if (!decision.Valid) return new(403);
            enqueueOnce(job.ExportId);
            return new(202);
        }
        catch (Exception) { return new(503); }
    }
}
