import { randomUUID } from "node:crypto";
import { AccessDeniedError } from "@ukku/runtime";

type Authorization = {
  apiKey: string;
  scope: string;
  operationId: string;
  origin: string;
  clientIp: string;
  consumerId: string;
};

type Client = {
  authorizations: {
    issue(input: Authorization & { expiresIn: number }): Promise<{ token: string }>;
    redeem(input: Authorization & { token: string }): Promise<unknown>;
  };
};

export type Session = Readonly<{ user: string; consumer: string }>;

export type ExportRequest = Readonly<{
  session: Session; // Trusted application state.
  id: string;
  key: string; // X-API-Key
  origin: string;
  ip: string; // Socket peer or verified proxy result.
}>;

type Selection = {
  owner: Session;
  skus: readonly string[];
  busy: boolean;
  queued: boolean;
};

type Reply = {
  status: number;
  headers?: Record<string, string>;
  token?: string;
};

async function approve(client: Client, request: ExportRequest, token?: string): Promise<Reply> {
  const context = {
    apiKey: request.key,
    scope: "exports:create",
    operationId: request.id,
    origin: request.origin,
    clientIp: request.ip,
    consumerId: request.session.consumer,
  };
  if (token === undefined) {
    const approval = await client.authorizations.issue({ ...context, expiresIn: 60 });
    if (!approval.token.trim()) return { status: 503 };
    return { status: 200, headers: { "Cache-Control": "no-store" }, token: approval.token };
  }
  await client.authorizations.redeem({ ...context, token });
  return { status: 202 };
}

export class Exports {
  #client: Client;
  #records = new Map<string, Selection>();
  #lastIssue = new Map<string, number>();

  constructor(client: Client) {
    this.#client = client;
  }

  // Save only the SKUs the session has permission to export.
  save(owner: Session, skus: string[]) {
    const id = randomUUID();
    this.#records.set(id, {
      owner: { ...owner }, skus: Object.freeze([...skus]), busy: false, queued: false,
    });
    return id;
  }

  // Worker view of the in-memory queue.
  job(id: string) {
    const record = this.#records.get(id);
    return record?.queued ? record.skus : undefined;
  }

  // POST /exports/authorize
  authorize(request: ExportRequest) {
    return this.#handle(request);
  }

  // POST /exports with X-Export-Token
  async submit(request: ExportRequest, token?: string): Promise<Reply> {
    if (!token?.trim()) return { status: 401 };
    return this.#handle(request, token);
  }

  async #handle(request: ExportRequest, token?: string): Promise<Reply> {
    const record = this.#records.get(request.id);
    const { user, consumer } = request.session;
    if (!user || !request.key) return { status: 401 };
    if (!record || record.owner.user !== user || !consumer || record.owner.consumer !== consumer
        || !request.origin || request.origin === "null" || !request.ip) {
      return { status: 403 };
    }
    if (record.busy || record.queued) return { status: 409 };
    if (token === undefined) {
      const now = performance.now();
      const last = this.#lastIssue.get(user);
      if (last !== undefined && now - last < 60_000) return { status: 429 };
      this.#lastIssue.set(user, now);
    }

    // Reserve synchronously before awaiting the validator.
    record.busy = true;
    try {
      const reply = await approve(this.#client, request, token);
      if (reply.status === 202) record.queued = true;
      return reply;
    } catch (error) {
      if (error instanceof AccessDeniedError) {
        const { reason } = error.decision;
        return { status: reason === "rate_limited" || reason === "ip_rate_limited" ? 429 : 403 };
      }
      return { status: 503 };
    } finally {
      record.busy = false;
    }
  }
}
