using System.Security.Cryptography.X509Certificates;
using Ukku.Runtime;

if (args is ["check"])
{
    await ExportChecks.Run();
    return 0;
}

static string Required(string name) => Environment.GetEnvironmentVariable(name)
    is { Length: > 0 } value ? value : throw new ArgumentException(name);

try
{
    var catalog = args switch
    {
        ["inventory"] => false,
        ["catalog"] => true,
        _ => throw new ArgumentException("Expected inventory or catalog")
    };
    var bundle = Required("UKKU_EXAMPLE_BUNDLE_DIR");
    var id = Required("UKKU_RUNTIME_INSTANCE_ID");
    var replica = Path.Combine(bundle, id);
    var ca = Environment.GetEnvironmentVariable("UKKU_VALIDATOR_CA_FILE");
    using var root = string.IsNullOrEmpty(ca) ? null : X509Certificate2.CreateFromPem(File.ReadAllText(ca));
    using var client = new RuntimeClient(Required("UKKU_VALIDATOR_URL"),
        Path.Combine(bundle, "license.json"), Path.Combine(bundle, "enrollment.pem"),
        Path.Combine(replica, "instance.pem"), id, Path.Combine(replica, "lease.json"), trustedRoot: root);
    var key = File.ReadAllText(Path.Combine(bundle, catalog ? "catalog.key" : "consumer.key")).Trim();
    await client.EnsureLeaseAsync();
    try
    {
        var decision = await client.ValidateAsync(new ValidationRequest
        {
            ApiKey = key,
            Scope = catalog ? "catalog:read" : "inventory:read",
            KeyKind = catalog ? ValidationRequestKeyKind.Publishable : ValidationRequestKeyKind.Secret
        });
        if (!decision.Valid) return 1;
    }
    finally { await client.ReleaseAsync(); }
    Console.WriteLine(catalog ? "SKU\nA100" : "SKU,Quantity\nA100,12");
    return 0;
}
catch (Exception)
{
    Console.Error.WriteLine("Unable to verify access");
    return 1;
}
