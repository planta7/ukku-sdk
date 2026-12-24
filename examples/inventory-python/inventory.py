"""Loopback inventory service with ukku runtime authorization."""

from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
from pathlib import Path
import re
import signal
import ssl
import sys
import threading

from ukku_runtime import FileStateStore, RuntimeClient, load_signer


def connect():
    bundle = Path(os.environ["UKKU_EXAMPLE_BUNDLE_DIR"])
    replica = Path(os.getenv("UKKU_EXAMPLE_REPLICA_DIR", bundle / "replica-a"))
    ca = os.getenv("UKKU_VALIDATOR_CA_FILE")
    cert = os.getenv("UKKU_VALIDATOR_CLIENT_CERT_FILE")
    key = os.getenv("UKKU_VALIDATOR_CLIENT_KEY_FILE")
    tls = ssl.create_default_context(cafile=ca)
    if cert or key:
        if not cert or not key:
            raise ValueError("Both validator client certificate and key are required")
        tls.load_cert_chain(cert, key)
    return RuntimeClient(
        license_file=bundle / "license.json",
        enrollment_signer=load_signer(bundle / "enrollment.pem"),
        instance_signer=load_signer(replica / "instance.pem"),
        instance_id=os.environ["UKKU_RUNTIME_INSTANCE_ID"],
        state=FileStateStore(replica / "lease.json"),
        validator_url=os.environ["UKKU_VALIDATOR_URL"],
        tls=tls,
    )


def read_inventory():
    return {"items": [{"sku": "PENCIL", "quantity": 24}, {"sku": "PAD", "quantity": 8}]}


class InventoryHandler(BaseHTTPRequestHandler):
    def setup(self):
        self.request.settimeout(10)
        super().setup()

    def log_message(self, *_):
        # Request lines can contain sensitive data.
        pass

    def do_GET(self):
        path = self.path.partition("?")[0]
        if path not in ("/inventory", "/catalog"):
            return self.reply(404)
        headers = self.headers.get_all("Authorization", [])
        match = len(headers) == 1 and re.fullmatch(r"(?i:Bearer) +([^\s,]+)", headers[0])
        if not match:
            return self.reply(401)
        try:
            if path == "/catalog":
                if len(self.headers.get_all("Origin", [])) > 1:
                    return self.reply(400)
                decision = self.server.validator.validate(
                    match[1], scope="catalog:read", key_kind="publishable",
                    origin=self.headers.get("Origin"), client_ip=self.client_address[0],
                )
            else:
                decision = self.server.validator.validate(match[1], scope="inventory:read", key_kind="secret")
        except Exception:
            return self.reply(503)
        if not decision.valid:
            return self.reply(429 if decision.reason in ("rate_limited", "ip_rate_limited") else 403, decision)
        data = {"items": [{"sku": "PENCIL"}, {"sku": "PAD"}]} if path == "/catalog" else read_inventory()
        self.reply(200, decision, json.dumps(data).encode())

    def reply(self, status, decision=None, body=b""):
        self.send_response(status)
        self.send_header("Cache-Control", "no-store")
        self.send_header("Content-Length", str(len(body)))
        if body:
            self.send_header("Content-Type", "application/json")
        if status == 401:
            self.send_header("WWW-Authenticate", "Bearer")
        if decision and decision.rate_limit:
            self.send_header("RateLimit", decision.rate_limit)
        if status == 429 and decision.retry_after_seconds is not None:
            self.send_header("Retry-After", str(decision.retry_after_seconds))
        self.end_headers()
        self.wfile.write(body)


class InventoryServer(ThreadingHTTPServer):
    daemon_threads = False
    timeout = 0.25

    def __init__(self, port, client):
        self.validator = client
        super().__init__(("127.0.0.1", port), InventoryHandler)


def serve(client, port, stop):
    failed = threading.Event()
    stop_renewal = threading.Event()

    def maintain():
        try:
            client.maintain_lease(stop_renewal)
        except Exception:
            print("Lease maintenance failed", file=sys.stderr)
            failed.set()
            stop.set()

    client.ensure_lease()
    try:
        server = InventoryServer(port, client)
        worker = threading.Thread(target=maintain)
        worker.start()
        try:
            with server:
                while not stop.is_set():
                    server.handle_request()
        finally:
            stop_renewal.set()
            worker.join()
    finally:
        client.release()
    return int(failed.is_set())


def main():
    stop = threading.Event()
    for signum in (signal.SIGINT, signal.SIGTERM):
        signal.signal(signum, lambda *_: stop.set())
    with connect() as client:
        return serve(client, int(os.getenv("UKKU_EXAMPLE_PORT", os.getenv("INVENTORY_PORT", "8090"))), stop)


if __name__ == "__main__":
    raise SystemExit(main())
