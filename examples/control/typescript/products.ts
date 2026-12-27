import { ukku } from "@ukku/control";

function controlOrigin(input: string): string {
  const url = new URL(input);
  const local = ["127.0.0.1", "[::1]", "localhost"].includes(url.hostname);
  if (
    (url.protocol !== "https:" && !(local && url.protocol === "http:")) ||
    url.username || url.password || url.search || url.hash || url.pathname !== "/"
  ) {
    throw new Error("Invalid Control origin");
  }
  return url.origin;
}

async function products(): Promise<void> {
  const token = process.env.UKKU_OPERATOR_TOKEN?.trim();
  const id = process.env.UKKU_ORGANIZATION_ID?.trim();
  if (!token || !id) throw new Error("Missing token or organization");

  const baseUrl = controlOrigin(process.env.UKKU_API_URL ?? "https://console.ukku.io");
  const client = ukku.create({ token, baseUrl });
  const memberships = await client.organizations.list();
  const active = memberships.items?.some(
    (entry) => entry.id === id && entry.status === "active",
  );
  if (!active) throw new Error("No active membership");

  const org = client.organization(id);
  const page = await org.products.list({ limit: 25 });
  for (const product of page.items.slice(0, 25)) {
    console.log(product.slug);
  }
}

try {
  await products();
} catch {
  console.error("Could not list products. Check your token, organization and access.");
  process.exitCode = 1;
}
