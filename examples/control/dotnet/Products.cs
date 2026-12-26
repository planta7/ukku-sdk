using Ukku.Control;

static string Required(string name) => System.Environment.GetEnvironmentVariable(name)
    is { Length: > 0 } value ? value : throw new ArgumentException(name);

try
{
    var organization = Required("UKKU_ORGANIZATION_ID");
    using var client = new ControlClient(Required("UKKU_CONTROL_URL"), () => Required("UKKU_OPERATOR_TOKEN"));
    var memberships = (await client.ListOrganizationsAsync()).Json?.Items;
    if (memberships?.Any(org => org.Id == organization && org.Status == OrganizationStatus.Active) != true)
        throw new UnauthorizedAccessException("No active membership");
    var page = await client.ListProductsAsync(new ListProductsParams
    {
        UkkuOrganization = organization,
        Limit = 25
    });
    foreach (var product in page.Json!.Items) Console.WriteLine(product.Slug);
    return 0;
}
catch (Exception)
{
    Console.Error.WriteLine("Could not list products for the selected organization");
    return 1;
}
