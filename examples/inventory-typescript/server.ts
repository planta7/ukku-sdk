import { once } from "node:events";
import { readFileSync } from "node:fs";
import { createServer } from "node:http";
import { ukku } from "@ukku/runtime";
import { inventory } from "./inventory.ts";

export function tlsOptions(env: NodeJS.ProcessEnv) {
  const ca = env.UKKU_VALIDATOR_CA_FILE;
  const cert = env.UKKU_VALIDATOR_CLIENT_CERT_FILE;
  const key = env.UKKU_VALIDATOR_CLIENT_KEY_FILE;
  if (!ca && !cert && !key) return undefined;
  if (env.UKKU_VALIDATOR_SOCKET || Boolean(cert) !== Boolean(key)) {
    throw new Error("Use TLS over HTTPS with both client files or neither");
  }
  return {
    ...(ca && { ca: readFileSync(ca, "utf8") }),
    ...(cert && key && { cert: readFileSync(cert, "utf8"), key: readFileSync(key, "utf8") }),
  };
}

async function serve() {
  const port = process.env.UKKU_EXAMPLE_PORT ?? "8080";
  if (!/^\d+$/.test(port) || Number(port) > 65535) throw new Error("Invalid port");

  const tls = tlsOptions(process.env);
  const client = tls ? await ukku.start({ tls }) : await ukku.start();
  try {
    const server = createServer(inventory(client));
    const stop = () => server.close();
    process.once("SIGINT", stop);
    process.once("SIGTERM", stop);
    try {
      server.listen(Number(port), "127.0.0.1");
      await once(server, "listening");
      const address = server.address();
      if (!address || typeof address === "string") throw new Error("Invalid address");
      console.log(`Listening on http://127.0.0.1:${address.port}`);
      await once(server, "close");
    } finally {
      process.off("SIGINT", stop);
      process.off("SIGTERM", stop);
      if (server.listening) await new Promise<void>((done) => server.close(() => done()));
    }
  } finally {
    await client.close();
  }
}

if (import.meta.main) {
  serve().catch(() => {
    console.error("Inventory server failed. Check the port, ukku credentials and validator settings.");
    process.exitCode = 1;
  });
}
