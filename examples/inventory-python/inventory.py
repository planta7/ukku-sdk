"""A loopback inventory API with a separate, public catalog."""

import json
import math
import os
import re
import signal
import ssl
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import ukku_runtime as ukku


def check_stock(client, key):
    return client.check(key, "inventory:read")


def check_catalog(client, key, origin, ip):
    return client.publishable.check(
        key, "catalog:read", origin=origin, client_ip=ip
    )


def read(client, path, headers, peer):
    if path not in ("/inventory", "/catalog"):
        return 404, {}, None
    values = headers.get_all("Authorization", [])
    bearer = re.fullmatch(r"Bearer ([^\s,]+)", values[0], re.I) if len(values) == 1 else None
    if not bearer:
        return 401, {"WWW-Authenticate": "Bearer"}, None
    key = bearer.group(1)
    try:
        if path == "/catalog":
            origins = headers.get_all("Origin", [])
            if len(origins) > 1:
                return 403, {}, None
            decision = check_catalog(client, key, headers.get("Origin"), peer)
        else:
            decision = check_stock(client, key)
    except Exception:
        return 503, {}, None

    if not decision.allowed:
        if decision.reason in {"rate_limited", "ip_rate_limited"}:
            retry = decision.retry_after_seconds
            extra = {"Retry-After": str(math.ceil(retry))} if retry and retry > 0 else {}
            return 429, extra, None
        return 403, {}, None

    if path == "/catalog":
        return 200, {}, {"products": ["A100"]}
    return 200, {}, {"items": [{"sku": "A100", "quantity": 12}]}


def handlers(client):
    class InventoryHandler(BaseHTTPRequestHandler):
        timeout = 10

        def log_message(self, *args):
            pass  # The request line may contain sensitive input.

        def do_GET(self):
            status, headers, data = read(
                client, self.path.partition("?")[0], self.headers, self.client_address[0]
            )
            body = json.dumps(data).encode() if data is not None else b""
            self.send_response(status)
            self.send_header("Cache-Control", "no-store")
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            for name, value in headers.items():
                self.send_header(name, value)
            self.end_headers()
            self.wfile.write(body)

    return InventoryHandler


class InventoryServer(ThreadingHTTPServer):
    daemon_threads = False  # server_close waits for active requests.

    def handle_error(self, request, client_address):
        print("Request failed", file=sys.stderr)


def start():
    ca = os.getenv("UKKU_VALIDATOR_CA_FILE")
    cert = os.getenv("UKKU_VALIDATOR_CLIENT_CERT_FILE")
    key = os.getenv("UKKU_VALIDATOR_CLIENT_KEY_FILE")
    if not (ca or cert or key):
        return ukku.start()
    if os.getenv("UKKU_VALIDATOR_SOCKET") or bool(cert) != bool(key):
        raise ValueError("use TLS over HTTPS with both client files or neither")
    tls = ssl.create_default_context(cafile=ca or None)
    if cert:
        tls.load_cert_chain(cert, key)
    return ukku.start(tls=tls)


def main():
    port = int(os.getenv("UKKU_EXAMPLE_PORT", "8080"))
    if not 0 <= port <= 65535:
        raise ValueError("invalid port")
    signal.signal(signal.SIGTERM, signal.default_int_handler)
    with start() as client:
        with InventoryServer(("127.0.0.1", port), handlers(client)) as server:
            print(f"Listening on http://127.0.0.1:{server.server_port}", flush=True)
            try:
                server.serve_forever()
            except KeyboardInterrupt:
                pass


if __name__ == "__main__":
    try:
        main()
    except Exception:
        sys.exit("Inventory server failed. Check the port, ukku credentials and validator settings.")
