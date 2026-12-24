from http.client import HTTPConnection
import json
import threading
import unittest
from unittest.mock import Mock, patch

from ukku_runtime import Decision, RuntimeAuthenticationError, RuntimeClient, RuntimeStateError

import inventory


class Requests(unittest.TestCase):
    def setUp(self):
        self.client = Mock(spec=RuntimeClient)
        self.server = inventory.InventoryServer(0, self.client)
        worker = threading.Thread(target=self.server.serve_forever, args=(0.01,))
        worker.start()
        self.addCleanup(self.server.server_close)
        self.addCleanup(worker.join)
        self.addCleanup(self.server.shutdown)
        self.read = self.enterContext(patch("inventory.read_inventory", wraps=inventory.read_inventory))

    def request(self, status, headers=("Bearer fixture",), path="/inventory", origin=None):
        conn = HTTPConnection(*self.server.server_address, timeout=3)
        self.addCleanup(conn.close)
        conn.putrequest("GET", path)
        for value in headers:
            conn.putheader("Authorization", value)
        if origin:
            conn.putheader("Origin", origin)
        conn.putheader("X-Forwarded-For", "192.0.2.1")
        conn.endheaders()
        response = conn.getresponse()
        body = response.read()
        self.assertEqual(response.status, status)
        self.assertEqual(response.headers["Cache-Control"], "no-store")
        if status != 200:
            self.read.assert_not_called()
            self.assertEqual(body, b"")
        return response.headers, body

    def test_allowed(self):
        self.client.validate.return_value = Decision(True, "valid", "00000000-0000-4000-8000-000000000001")
        _, body = self.request(200)
        self.client.validate.assert_called_once_with("fixture", scope="inventory:read", key_kind="secret")
        self.read.assert_called_once_with()
        self.assertEqual(json.loads(body)["items"][0]["sku"], "PENCIL")

    def test_missing_or_ambiguous(self):
        for headers in [(), ("Bearer ",), ("Basic fixture",), ("Bearer a", "Bearer b"),
                        ("Bearer a,b",)]:
            challenge, _ = self.request(401, headers)
            self.assertEqual(challenge["WWW-Authenticate"], "Bearer")
        self.client.validate.assert_not_called()

    def test_wrong_scope_in_http_200(self):
        self.client.validate.return_value = Decision(False, "scope_denied")
        self.request(403, path="/inventory?scope=reports:read")
        self.client.validate.assert_called_once_with("fixture", scope="inventory:read", key_kind="secret")

    def test_private_denials(self):
        for reason in ("key_kind_mismatch", "consumer_mismatch", "snapshot_expired"):
            self.client.validate.return_value = Decision(False, reason)
            self.request(403)

    def test_catalog(self):
        for origin, reason, status in (
            (None, "origin_denied", 403), ("https://other.example", "origin_denied", 403),
            ("https://shop.example", "ip_rate_limited", 429), ("https://shop.example", "valid", 200),
        ):
            self.client.validate.return_value = Decision(status == 200, reason)
            _, body = self.request(status, path="/catalog?scope=inventory:read", origin=origin)
            self.client.validate.assert_called_with("fixture", scope="catalog:read", key_kind="publishable",
                                                    origin=origin, client_ip="127.0.0.1")
            if status == 200:
                self.assertEqual(json.loads(body)["items"][0], {"sku": "PENCIL"})
            self.read.assert_not_called()

    def test_rate_limit(self):
        self.client.validate.return_value = Decision(False, "rate_limited",
                                                     rate_limit="10;w=60", retry_after_seconds=9)
        headers, _ = self.request(429)
        self.assertEqual(headers["Retry-After"], "9")
        self.assertEqual(headers["RateLimit"], "10;w=60")

    def test_unavailable(self):
        for error in (TimeoutError, RuntimeAuthenticationError, RuntimeStateError):
            self.client.validate.side_effect = error
            self.request(503)

    def test_unknown_route(self):
        self.request(404, path="/report")
        self.client.validate.assert_not_called()


class Lease(unittest.TestCase):
    def test_startup_failure(self):
        client = Mock(spec=RuntimeClient)
        client.ensure_lease.side_effect = RuntimeStateError
        with patch("inventory.InventoryServer") as server, self.assertRaises(RuntimeStateError):
            inventory.serve(client, 0, threading.Event())
        server.assert_not_called()
        client.release.assert_not_called()

    def test_renewal_failure(self):
        client = Mock(spec=RuntimeClient)
        client.maintain_lease.side_effect = RuntimeStateError
        stop = threading.Event()
        with patch("sys.stderr") as stderr:
            self.assertEqual(inventory.serve(client, 0, stop), 1)
            stderr.write.assert_any_call("Lease maintenance failed")
        self.assertTrue(stop.is_set())
        client.release.assert_called_once_with()

    def test_clean_shutdown(self):
        client = Mock(spec=RuntimeClient)
        stop = threading.Event()
        def renew(event):
            stop.set()
            event.wait(3)

        client.maintain_lease.side_effect = renew
        self.assertEqual(inventory.serve(client, 0, stop), 0)
        client.ensure_lease.assert_called_once_with()
        client.maintain_lease.assert_called_once()
        self.assertTrue(client.maintain_lease.call_args.args[0].is_set())
        client.release.assert_called_once_with()
