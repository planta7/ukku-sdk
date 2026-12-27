import assert from "node:assert/strict";
import { once } from "node:events";
import { createServer } from "node:http";
import test from "node:test";
import { inventory, read } from "./inventory.ts";
import { tlsOptions } from "./server.ts";

const shop = "https://shop.example";
const peer = "192.0.2.1";

class Checks {
  usage = 0;
  calls = 0;
  peers: string[] = [];

  async check(key: string, scope: string) {
    this.calls++;
    assert.equal(scope, "inventory:read");
    if (key === "offline" || key === "expired-lease") throw new Error("unavailable");
    if (key === "limited") return { allowed: false, reason: "rate_limited", retryAfterSeconds: 4 };
    if (key !== "stock") return { allowed: false };
    this.usage++;
    return { allowed: true };
  }

  publishable = {
    check: async (key: string, scope: string, context: { origin?: string; clientIp: string }) => {
      this.calls++;
      this.peers.push(context.clientIp);
      assert.equal(scope, "catalog:read");
      if (context.origin !== shop) return { allowed: false };
      if (key === "depleted") return { allowed: false, reason: "rate_limited" };
      if (key === "ip-limit") {
        return { allowed: false, reason: "ip_rate_limited", retryAfterSeconds: 30 };
      }
      if (key !== "catalog") return { allowed: false };
      this.usage++;
      return { allowed: true };
    },
  };
}

test("stock and catalog expose different data", async () => {
  const client = new Checks();
  const stock = await read(client, "/inventory", { authorization: ["Bearer stock"] }, peer);
  assert.deepEqual(stock, { status: 200, data: { items: [{ sku: "A100", quantity: 12 }] } });
  for (const address of [peer, "192.0.2.2"]) {
    const headers = {
      authorization: ["Bearer catalog"],
      origin: [shop],
      "x-forwarded-for": ["192.0.2.3"],
    };
    const catalog = await read(client, "/catalog", headers, address);
    assert.deepEqual(catalog, { status: 200, data: { products: ["A100"] } });
  }
  assert.deepEqual(client.peers, [peer, "192.0.2.2"]);
  assert.equal(client.usage, 3);
});

test("only one Bearer header", async () => {
  const client = new Checks();
  for (const authorization of [
    [], ["Basic stock"], ["Bearer "], ["Bearer stock,catalog"],
    ["Bearer stock extra"], ["Bearer stock", "Bearer stock"],
  ]) {
    assert.equal((await read(client, "/inventory", { authorization }, peer)).status, 401);
  }
  assert.equal(client.calls, 0);
});

test("loopback server denies without data or usage", async (t) => {
  const client = new Checks();
  const server = createServer(inventory(client));
  server.listen(0, "127.0.0.1");
  t.after(() => { server.close(); });
  await once(server, "listening");
  const address = server.address();
  assert.ok(address && typeof address !== "string");
  for (const [path, key, origin, status, retry] of [
    ["/inventory", "", "", 401, null],
    ["/inventory", "publishable-same-scope", "", 403, null],
    ["/inventory", "wrong-scope", "", 403, null],
    ["/inventory", "limited", "", 429, "4"],
    ["/inventory", "offline", "", 503, null],
    ["/inventory", "expired-lease", "", 503, null],
    ["/catalog", "catalog", "", 403, null],
    ["/catalog", "catalog", "https://other.example", 403, null],
    ["/catalog", "depleted", shop, 429, null],
    ["/catalog", "ip-limit", shop, 429, "30"],
    ["/exports", "stock", "", 404, null],
  ] as const) {
    const headers = new Headers();
    if (key) headers.set("Authorization", "Bearer " + key);
    if (origin) headers.set("Origin", origin);
    const response: Response = await fetch(`http://127.0.0.1:${address.port}${path}?scope=ignored`, { headers });
    assert.equal(response.status, status);
    assert.equal(response.headers.get("Retry-After"), retry);
    assert.equal(response.headers.get("Cache-Control"), "no-store");
    assert.equal(await response.text(), "");
    assert.equal(client.usage, 0);
  }
});

test("delegate default and socket startup to the SDK", () => {
  const socket = { UKKU_VALIDATOR_SOCKET: "/tmp/example.sock" };
  assert.equal(tlsOptions({}), undefined);
  assert.equal(tlsOptions(socket), undefined);
  assert.throws(() => tlsOptions({ UKKU_VALIDATOR_CLIENT_KEY_FILE: "fixture" }));
  assert.throws(() => tlsOptions({ ...socket, UKKU_VALIDATOR_CA_FILE: "fixture" }));
});
