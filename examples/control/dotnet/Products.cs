using Ukku.Control;

static string Required(string name)
{
    var value = System.Environment.GetEnvironmentVariable(name)?.Trim();
    return string.IsNullOrEmpty(value) ? throw new ArgumentException(name) : value;
}

static string ControlOrigin()
{
    var uri = new Uri(System.Environment.GetEnvironmentVariable("UKKU_API_URL") ?? "https://console.ukku.io");
    if ((uri.Scheme != "https" && !(uri.Scheme == "http" && uri.IsLoopback)) ||
        uri.UserInfo != "" || uri.AbsolutePath != "/" || uri.Query != "" || uri.Fragment != "")
        throw new ArgumentException("Invalid Control origin");
    return uri.GetLeftPart(UriPartial.Authority);
}

try
{
    var token = Required("UKKU_OPERATOR_TOKEN");
    var id = Required("UKKU_ORGANIZATION_ID");
    using var client = new ControlClient(ControlOrigin(), () => token);
    var memberships = (await client.Organizations.ListAsync()).Json?.Items;
    if (memberships?.Any(entry => entry.Id == id && entry.Status == OrganizationStatus.Active) != true)
        throw new InvalidOperationException("No active membership");

    var org = client.Organization(id);
    var page = await org.Products.ListAsync(new ListProductsOptions { Limit = 25 });
    foreach (var product in page.Json!.Items.Take(25))
        Console.WriteLine(product.Slug);
    return 0;
}
catch (Exception)
{
    Console.Error.WriteLine("Could not list products. Check your token, organization and access.");
    return 1;
}
