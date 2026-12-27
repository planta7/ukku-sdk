import unittest
from http.client import HTTPConnection, HTTPMessage
from threading import Thread
from types import SimpleNamespace
from unittest.mock import patch

from inventory import InventoryServer, handlers, read, start


class Checks:
    def __init__(self):
        self.publishable = SimpleNamespace(check=self.catalog)
        self.calls = []
        self.usage = 0

    def check(self, key, scope):
        self.calls.append(("secret", scope))
        if key in {"expired-lease", "offline"}:
            raise ConnectionError
        if key == "limited":
            return self.decision(False, "rate_limited", 4)
        return self.decision(key == "stock" and scope == "inventory:read")

    def catalog(self, key, scope, *, origin, client_ip):
        self.calls.append(("publishable", scope, origin, client_ip))
        if origin != "https://shop.example":
            return self.decision(False)
        if key == "depleted":
            return self.decision(False, "rate_limited")
        if key == "ip-limit":
            return self.decision(False, "ip_rate_limited", 30)
        return self.decision(key == "catalog" and scope == "catalog:read")

    def decision(self, allowed, reason="denied", retry=None):
        self.usage += int(allowed)
        return SimpleNamespace(allowed=allowed, reason=reason, retry_after_seconds=retry)


class InventoryTests(unittest.TestCase):
    def setUp(self):
        self.client = Checks()

    def test_inventory(self):
        headers = HTTPMessage()
        headers["Authorization"] = "Bearer stock"
        status, _, body = read(self.client, "/inventory", headers, "192.0.2.1")
        self.assertEqual(status, 200)
        self.assertEqual(body["items"], [{"sku": "A100", "quantity": 12}])
        self.assertEqual(self.client.calls, [("secret", "inventory:read")])
        self.assertEqual(self.client.usage, 1)

    def test_catalog_uses_connection(self):
        for peer in ("192.0.2.1", "192.0.2.2"):
            headers = HTTPMessage()
            headers["Authorization"] = "Bearer catalog"
            headers["Origin"] = "https://shop.example"
            headers["X-Forwarded-For"] = "192.0.2.3"
            status, _, body = read(self.client, "/catalog", headers, peer)
            self.assertEqual(status, 200)
            self.assertEqual(body, {"products": ["A100"]})
            self.assertEqual(
                self.client.calls[-1], ("publishable", "catalog:read", headers["Origin"], peer)
            )

    def test_one_bearer_required(self):
        for values in (
            [], ["Basic stock"], ["Bearer "], ["Bearer stock,catalog"],
            ["Bearer stock extra"], ["Bearer stock", "Bearer stock"],
        ):
            headers = HTTPMessage()
            for value in values:
                headers["Authorization"] = value
            self.assertEqual(read(self.client, "/inventory", headers, "192.0.2.1")[0], 401)
        self.assertEqual(self.client.calls, [])

    def test_denials_and_failures(self):
        shop = "https://shop.example"
        for path, key, origin, expected, retry in (
            ("/inventory", "publishable-same-scope", None, 403, None),
            ("/inventory", "wrong-scope", None, 403, None),
            ("/inventory", "limited", None, 429, "4"),
            ("/inventory", "expired-lease", None, 503, None),
            ("/inventory", "offline", None, 503, None),
            ("/catalog", "catalog", None, 403, None),
            ("/catalog", "catalog", "https://other.example", 403, None),
            ("/catalog", "depleted", shop, 429, None),
            ("/catalog", "ip-limit", shop, 429, "30"),
            ("/exports", "stock", None, 404, None),
        ):
            with self.subTest(path=path, expected=expected):
                headers = HTTPMessage()
                headers["Authorization"] = f"Bearer {key}"
                if origin:
                    headers["Origin"] = origin
                status, extra, body = read(self.client, path, headers, "192.0.2.1")
                self.assertEqual(status, expected)
                self.assertEqual(extra.get("Retry-After"), retry)
                self.assertIsNone(body)
                self.assertEqual(self.client.usage, 0)

    def test_loopback(self):
        with InventoryServer(("127.0.0.1", 0), handlers(self.client)) as server:
            thread = Thread(target=server.handle_request)
            thread.start()
            connection = HTTPConnection(*server.server_address, timeout=3)
            try:
                connection.request("GET", "/inventory?scope=ignored")
                response = connection.getresponse()
                self.assertEqual(response.status, 401)
                self.assertEqual(response.getheader("Cache-Control"), "no-store")
                self.assertEqual(response.read(), b"")
            finally:
                connection.close()
                thread.join()

    @patch.dict("os.environ", {}, clear=True)
    @patch("inventory.ukku.start")
    def test_managed_startup(self, sdk):
        start()
        sdk.assert_called_once_with()
        with patch.dict("os.environ", {"UKKU_VALIDATOR_CLIENT_CERT_FILE": "fixture"}):
            with self.assertRaises(ValueError):
                start()
        with patch.dict("os.environ", {"UKKU_VALIDATOR_SOCKET": "/tmp/example.sock"}):
            start()
            sdk.assert_called_with()
            with patch.dict("os.environ", {"UKKU_VALIDATOR_CA_FILE": "fixture"}):
                with self.assertRaises(ValueError):
                    start()
