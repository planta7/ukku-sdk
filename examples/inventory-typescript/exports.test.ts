import assert from "node:assert/strict";
import test from "node:test";
import { AccessDeniedError } from "@ukku/runtime";
import { Exports } from "./exports.ts";

function denied() {
  return Object.create(AccessDeniedError.prototype, { decision: { value: { reason: "denied" } } });
}

class Approvals {
  issued?: object;
  expired = false;
  empty = false;
  offline = false;
  usage = 0;
  redemptions = 0;

  async issue({ expiresIn, ...context }: { expiresIn: number }) {
    if (this.offline) throw new Error("offline");
    if (expiresIn !== 60) throw denied();
    this.issued = context;
    return { token: this.empty ? "" : "sample" };
  }

  async redeem({ token, ...context }: { token: string }) {
    this.redemptions++;
    if (this.offline) throw new Error("offline");
    if (this.expired || token !== "sample" || JSON.stringify(context) !== JSON.stringify(this.issued)) {
      throw denied();
    }
    this.usage++;
  }
}

function fixture() {
  const runtime = new Approvals();
  const service = new Exports({ authorizations: runtime });
  const session = { user: "alice", consumer: "customer" };
  const skus = ["A100"];
  const id = service.save(session, skus);
  skus[0] = "changed";
  const request = { session, id, key: "storefront", origin: "https://shop.example", ip: "192.0.2.1" };
  return { runtime, service, request };
}

test("one approval queues the saved selection exactly once", async () => {
  const { runtime, service, request } = fixture();
  const reply = await service.authorize(request);
  assert.equal(reply.status, 200);
  assert.equal(reply.headers?.["Cache-Control"], "no-store");
  assert.ok(reply.token);
  assert.deepEqual(runtime.issued, {
    apiKey: "storefront", scope: "exports:create", operationId: request.id,
    origin: request.origin, clientIp: request.ip, consumerId: "customer",
  });
  assert.equal(runtime.usage, 0);
  assert.equal(service.job(request.id), undefined);
  const second = { ...request, id: service.save(request.session, ["B200"]) };
  assert.equal((await service.authorize(second)).status, 429);

  const submissions = await Promise.all([
    service.submit(request, reply.token),
    service.submit(request, reply.token),
  ]);
  assert.deepEqual(submissions.map((r) => r.status), [202, 409]);
  assert.equal((await service.submit(request, reply.token)).status, 409);
  assert.equal(runtime.usage, 1);
  assert.equal(runtime.redemptions, 1);
  assert.deepEqual(service.job(request.id), ["A100"]);
});

test("ownership and browser context required on both requests", async () => {
  const { runtime, service, request } = fixture();
  for (const change of [
    { session: { ...request.session, user: "bob" } },
    { session: { ...request.session, consumer: "other" } },
    { session: { ...request.session, consumer: "" } },
    { key: "" }, { origin: "" }, { ip: "" },
  ]) {
    const altered = { ...request, ...change };
    assert.ok([401, 403].includes((await service.authorize(altered)).status));
    assert.ok([401, 403].includes((await service.submit(altered, "sample")).status));
  }
  assert.equal(runtime.issued, undefined);
  assert.equal(runtime.redemptions, 0);
});

test("an empty approval or unavailable validator denies access", async () => {
  for (const problem of ["empty", "offline"] as const) {
    const { runtime, service, request } = fixture();
    runtime[problem] = true;
    const reply = await service.authorize(request);
    assert.equal(reply.status, 503);
    assert.equal(reply.token, undefined);
    assert.equal(runtime.usage, 0);
    assert.equal(service.job(request.id), undefined);
  }
});

test("failed redemption never starts a job", async () => {
  const { runtime, service, request } = fixture();
  const { token } = await service.authorize(request);
  assert.equal((await service.submit(request)).status, 401);
  assert.equal(runtime.redemptions, 0);
  assert.equal((await service.submit(request, "invalid")).status, 403);
  for (const change of [
    { id: service.save(request.session, ["B200"]) },
    { key: "other" }, { origin: "https://other.example" }, { ip: "192.0.2.2" },
  ]) {
    const altered = { ...request, ...change };
    assert.equal((await service.submit(altered, token)).status, 403);
    assert.equal(service.job(altered.id), undefined);
  }
  runtime.expired = true;
  assert.equal((await service.submit(request, token)).status, 403);
  runtime.offline = true;
  assert.equal((await service.submit(request, token)).status, 503);
  assert.equal(runtime.usage, 0);
  assert.equal(service.job(request.id), undefined);
});
