import type { RequestListener } from "node:http";

type Decision = {
  allowed: boolean;
  reason?: string | null;
  retryAfterSeconds?: number | null;
};

type Checks = {
  check(key: string, scope: string): Promise<Decision>;
  publishable: {
    check(key: string, scope: string, context: { origin?: string; clientIp: string }): Promise<Decision>;
  };
};

function checkStock(client: Checks, key: string) {
  return client.check(key, "inventory:read");
}

function checkCatalog(client: Checks, key: string, origin: string | undefined, clientIp: string) {
  return client.publishable.check(key, "catalog:read", { origin, clientIp });
}

type Reply = {
  status: number;
  headers?: Record<string, string>;
  data?: object;
};

export async function read(
  client: Checks,
  path: string,
  headers: NodeJS.Dict<string[]>,
  peer?: string,
): Promise<Reply> {
  if (path !== "/inventory" && path !== "/catalog") return { status: 404 };
  const values = headers.authorization;
  const key = values?.length === 1 && /^Bearer ([^\s,]+)$/i.exec(values[0])?.[1];
  if (!key) return { status: 401, headers: { "WWW-Authenticate": "Bearer" } };

  let decision: Decision;
  if (path === "/catalog") {
    if (!peer || (headers.origin?.length ?? 0) > 1) return { status: 403 };
    decision = await checkCatalog(client, key, headers.origin?.[0], peer);
  } else {
    decision = await checkStock(client, key);
  }
  if (!decision.allowed) {
    if (decision.reason === "rate_limited" || decision.reason === "ip_rate_limited") {
      const retry = decision.retryAfterSeconds;
      const headers: Record<string, string> = retry && retry > 0 ? { "Retry-After": String(Math.ceil(retry)) } : {};
      return { status: 429, headers };
    }
    return { status: 403 };
  }

  const data = path === "/catalog"
    ? { products: ["A100"] }
    : { items: [{ sku: "A100", quantity: 12 }] };
  return { status: 200, data };
}

export function inventory(client: Checks): RequestListener {
  return async (request, response) => {
    response.setHeader("Cache-Control", "no-store");
    if (request.method !== "GET") {
      response.writeHead(405, { Allow: "GET" }).end();
      return;
    }
    const path = request.url?.split("?")[0] ?? "";
    try {
      const reply = await read(client, path, request.headersDistinct, request.socket.remoteAddress);
      response.writeHead(reply.status, { "Content-Type": "application/json", ...reply.headers });
      response.end(JSON.stringify(reply.data));
    } catch {
      response.writeHead(503).end();
    }
  };
}
