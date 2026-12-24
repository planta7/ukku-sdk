"""Exercise a product listing command with a local Control API and synthetic data."""
from http.server import BaseHTTPRequestHandler, HTTPServer
import json
import os
import subprocess
import sys
import threading
import unittest

FIRST = "11111111-1111-4111-8111-111111111111"
SECOND = "22222222-2222-4222-8222-222222222222"
SUSPENDED = "33333333-3333-4333-8333-333333333333"
DATE = "2026-01-01T00:00:00Z"


class Control(BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def do_GET(self):
        org = self.headers.get("Ukku-Organization")
        auth = self.headers.get("Authorization")
        self.server.calls.append((self.path, org, auth))
        if self.path == "/organizations":
            items = [
                dict(id=uid, name=slug, slug=slug, role="admin", status=status, require_passkey=False,
                     settings={}, metadata={}, created_at=DATE, updated_at=DATE)
                for uid, slug, status in ((FIRST, "first", "active"), (SECOND, "second", "active"),
                                          (SUSPENDED, "third", "suspended"))
            ]
            self.reply(200, {"items": items})
        elif self.path == "/products?limit=25" and org in (FIRST, SECOND) and auth == "Bearer operator":
            items = [] if org == SECOND else [
                dict(id=FIRST, slug="pencils", name="Pencils", description="", scopes=[],
                     created_at=DATE, updated_at=DATE)
            ]
            self.reply(200, dict(items=items, total_count=len(items), limit=25, offset=0))
        else:
            self.reply(403, {"message": "Access denied"})

    def reply(self, status, data):
        body = json.dumps(data).encode()
        self.send_response(status)
        self.send_header("Connection", "close")
        self.send_header("Content-Type", "application/json")
        self.send_header("Ukku-Version", self.headers["Ukku-Version"])
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


@unittest.skipUnless(__name__ == "__main__", "Pass a product listing command to this script")
class Products(unittest.TestCase):
    def test_selected_organization(self):
        with HTTPServer(("127.0.0.1", 0), Control) as server:
            worker = threading.Thread(target=server.serve_forever)
            worker.start()
            try:
                for org, token, output, query in (
                    (FIRST, "operator", "pencils\n", True),
                    (SECOND, "operator", "", True),
                    (FIRST, "restricted", None, True),
                    (SUSPENDED, "operator", None, False),
                    ("", "operator", None, False),
                ):
                    with self.subTest(org=org, token=token):
                        server.calls = []
                        env = dict(os.environ, UKKU_CONTROL_URL=f"http://127.0.0.1:{server.server_port}",
                                   UKKU_OPERATOR_TOKEN=token, UKKU_ORGANIZATION_ID=org)
                        result = subprocess.run(command, env=env, capture_output=True, text=True, timeout=30)
                        self.assertEqual(result.returncode == 0, output is not None, result.stderr)
                        self.assertEqual(result.stdout, output or "")
                        auth = f"Bearer {token}"
                        expected = [("/organizations", None, auth)] if org else []
                        if query:
                            expected.append(("/products?limit=25", org, auth))
                        self.assertEqual(server.calls, expected)
            finally:
                server.shutdown()
                worker.join()


if __name__ == "__main__":
    command = sys.argv[1:]
    if not command:
        raise SystemExit("Pass the product listing command to test.")
    unittest.main(argv=sys.argv[:1])
