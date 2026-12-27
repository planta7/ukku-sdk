"""Run a built Control example against a disposable loopback server."""

import json
import os
import subprocess
import sys
import threading
import unittest
from http.server import BaseHTTPRequestHandler, HTTPServer

TOKEN = "fixture-only-token"
FIRST = "6304c418-c15b-4bfc-a0aa-7552dc946105"
SECOND = "c207ed75-2f76-496e-b839-5f834b2aa464"
TIME = "2026-01-01T00:00:00Z"
COMMAND = sys.argv[1:]


def organization(identifier, status="active"):
    return {
        "id": identifier,
        "name": "Sample",
        "slug": f"team-{identifier[:8]}",
        "status": status,
        "require_passkey": False,
        "metadata": {},
        "settings": {},
        "created_at": TIME,
        "updated_at": TIME,
    }


def product(slug):
    return {
        "id": "09b842d7-b592-45de-ab5f-c258fd13ff65",
        "slug": slug,
        "name": "Sample",
        "description": "Fixture product",
        "scopes": [],
        "created_at": TIME,
        "updated_at": TIME,
    }


class Fixture(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        org = self.headers.get("Ukku-Organization")
        self.server.requests.append(
            (
                self.path,
                self.headers.get_all("Ukku-Organization", []),
                self.headers.get_all("Authorization") == [f"Bearer {TOKEN}"],
                self.headers.get_all("Ukku-Version") == ["2026-12-12"],
            )
        )
        if self.path == self.server.denied:
            self.reply(403, {"error": "forbidden"})
        elif self.path == "/organizations":
            self.reply(200, {"items": self.server.memberships})
        elif self.path == "/products?limit=25" and org in self.server.products:
            items = self.server.products[org]
            self.reply(200, {"items": items, "limit": 25, "offset": 0, "total_count": len(items)})
        else:
            self.reply(400, {})

    def reply(self, status, data):
        body = json.dumps(data).encode()
        self.send_response(status)
        self.send_header("Connection", "close")
        self.send_header("Content-Type", "application/json")
        self.send_header("Ukku-Version", "2026-12-12")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


class ProductsTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.server = HTTPServer(("127.0.0.1", 0), Fixture)
        cls.addClassCleanup(cls.server.server_close)
        worker = threading.Thread(target=cls.server.serve_forever, args=(0.05,))
        worker.start()
        cls.addClassCleanup(worker.join)
        cls.addClassCleanup(cls.server.shutdown)

    def setUp(self):
        self.server.memberships = [organization(FIRST), organization(SECOND)]
        self.server.denied = None
        self.server.products = {
            FIRST: [product("notebook"), product("pencil")],
            SECOND: [product("folder")],
        }

    def invoke(self, *, org=FIRST, token=TOKEN, expected=None, scoped=False, discover=True):
        self.server.requests = []
        env = {k: v for k, v in os.environ.items() if not k.startswith("UKKU_")}
        env["UKKU_API_URL"] = f"http://127.0.0.1:{self.server.server_port}"
        if token is not None:
            env["UKKU_OPERATOR_TOKEN"] = token
        if org is not None:
            env["UKKU_ORGANIZATION_ID"] = org
        result = subprocess.run(
            COMMAND, env=env, capture_output=True, text=True, timeout=30, check=False
        )
        self.assertNotIn(TOKEN, result.stderr + result.stdout)
        if expected is None:
            self.assertNotEqual(result.returncode, 0)
            self.assertEqual(result.stdout, "")
        else:
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(result.stdout, expected)
        calls = [("/organizations", [], True, True)] if discover else []
        if scoped:
            calls.append(("/products?limit=25", [org], True, True))
        self.assertEqual(self.server.requests, calls)

    def test_isolated_pages(self):
        self.invoke(expected="notebook\npencil\n", scoped=True)
        self.invoke(org=SECOND, expected="folder\n", scoped=True)

    def test_empty_products(self):
        self.server.products[FIRST] = []
        self.invoke(expected="", scoped=True)

    def test_page_limit(self):
        self.server.products[FIRST] = [product(f"item-{i}") for i in range(26)]
        self.invoke(expected="".join(f"item-{i}\n" for i in range(25)), scoped=True)

    def test_missing_inputs(self):
        for value in (None, " "):
            self.invoke(org=value, discover=False)
            self.invoke(token=value, discover=False)

    def test_no_membership(self):
        for items in (None, [], [organization(SECOND)]):
            self.server.memberships = items
            self.invoke()

    def test_suspension(self):
        self.server.memberships = [organization(FIRST, "suspended"), organization(SECOND)]
        self.invoke()

    def test_discovery_denied(self):
        self.server.denied = "/organizations"
        self.invoke()

    def test_products_denied(self):
        self.server.denied = "/products?limit=25"
        self.invoke(scoped=True)


if __name__ == "__main__":
    if not COMMAND:
        raise SystemExit("usage: python3 test_products.py EXECUTABLE [ARG ...]")
    unittest.main(argv=[sys.argv[0]])
