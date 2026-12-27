using System.Security.Cryptography.X509Certificates;
using Ukku.Runtime;

internal static class Inventory
{
    internal sealed record Reader(
        Func<string, string, Task<bool>> CheckAsync,
        Func<string, string, Task<bool>> CheckPublicAsync);

    internal sealed record Read(
        string KeyFile, Func<Reader, string, Task<bool>> AllowedAsync, Func<string> Produce);

    internal static Read? Lookup(string command) => command switch
    {
        "inventory" => new("consumer.key",
            (client, key) => client.CheckAsync(key, "inventory:read"),
            () => "SKU,Quantity\nA100,12"),
        "catalog" => new("catalog.key",
            (client, key) => client.CheckPublicAsync(key, "catalog:read"),
            () => "SKU\nA100"),
        "report" => new("consumer.key",
            (client, key) => client.CheckAsync(key, "reports:read"),
            () => """{"report":"ready"}"""),
        _ => null
    };

    internal static async Task<string?> ReadAsync(Read operation, string key, Reader client)
    {
        if (string.IsNullOrWhiteSpace(key) || !await operation.AllowedAsync(client, key))
            return null;

        return operation.Produce();
    }

    private static async Task<string?> RunAsync(Read operation)
    {
        var directory = Environment.GetEnvironmentVariable("UKKU_EXAMPLE_BUNDLE_DIR") ?? ".";
        var key = (await File.ReadAllTextAsync(Path.Combine(directory, operation.KeyFile))).Trim();
        if (key.Length == 0) return null;

        var caFile = Environment.GetEnvironmentVariable("UKKU_VALIDATOR_CA_FILE");
        using var root = string.IsNullOrEmpty(caFile)
            ? null
            : X509Certificate2.CreateFromPem(await File.ReadAllTextAsync(caFile));
        await using var client = root is null
            ? await RuntimeClient.StartAsync()
            : await RuntimeClient.StartAsync(new StartOptions { TrustedRoot = root });

        var reader = new Reader(
            async (apiKey, scope) => (await client.CheckAsync(apiKey, scope)).Allowed,
            async (apiKey, scope) => (await client.CheckPublicAsync(apiKey, scope)).Allowed);
        return await ReadAsync(operation, key, reader);
    }

    public static async Task<int> Main(string[] args)
    {
        if (args is ["check"])
        {
            await ExportChecks.RunAsync();
            Console.WriteLine("All checks passed.");
            return 0;
        }

        if (args.Length != 1 || Lookup(args[0]) is not { } operation)
        {
            Console.Error.WriteLine("Usage: Inventory inventory|catalog|report|check");
            return 2;
        }

        try
        {
            if (await RunAsync(operation) is { } output)
            {
                Console.WriteLine(output);
                return 0;
            }

            Console.Error.WriteLine("Access denied.");
        }
        catch (Exception)
        {
            Console.Error.WriteLine("Unable to complete the protected read.");
        }
        return 1;
    }
}
