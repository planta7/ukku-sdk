from http.client import HTTPConnection
from http.server import HTTPServer
import json
import threading
import unittest
from unittest.mock import Mock

from ukku_runtime import Decision, RuntimeClient
from exports import ApprovedExport, ExportApp, export_handler


class ExportTests(unittest.TestCase):
    def setUp(self):
        self.client = Mock(spec=RuntimeClient)
        self.app = Mock(spec=ExportApp)
        self.app.authenticate.return_value = "owner"
        self.app.approved_export.return_value = ApprovedExport("export-1", "owner", "store")
        server = HTTPServer(("127.0.0.1", 0), export_handler(self.client, self.app))
        self.address = server.server_address
        worker = threading.Thread(target=server.serve_forever, args=(0.01,))
        worker.start()
        self.addCleanup(server.server_close)
        self.addCleanup(worker.join)
        self.addCleanup(server.shutdown)

    def send(self, status, *, approve=False, token=None, origin="https://shop.example"):
        headers = {"X-API-Key": "example", "X-Forwarded-For": "192.0.2.99"}
        if origin:
            headers["Origin"] = origin
        if token:
            headers["X-Export-Token"] = token
        conn = HTTPConnection(*self.address, timeout=3)
        self.addCleanup(conn.close)
        conn.request("POST", "/exports/authorize" if approve else "/exports", headers=headers)
        response = conn.getresponse()
        self.assertEqual(response.status, status)
        self.assertEqual(response.headers["Cache-Control"], "no-store")
        if status == 429:
            self.assertEqual(response.headers["Retry-After"], "2")
        body = response.read()
        if status == 200:
            return json.loads(body)["token"]
        self.assertEqual(body, b"")

    def test_check_owner_and_browser_before_validation(self):
        self.send(403, approve=True, origin=None)
        self.send(403, approve=True, origin="null")
        self.send(403)
        self.app.authenticate.return_value = None
        self.send(401, approve=True)
        self.app.authenticate.return_value = "other"
        self.send(403, approve=True)
        self.send(403, token="sample")
        self.app.authenticate.return_value = "owner"
        self.app.approved_export.return_value = ApprovedExport("export-1", "owner", "")
        self.send(403, approve=True)
        self.client.validate.assert_not_called()
        self.app.enqueue_once.assert_not_called()

    def test_denials_and_unavailable_validation(self):
        self.client.validate.return_value = Decision(False, "origin_denied")
        self.send(403, approve=True, origin="https://other.example")
        self.assertEqual(self.client.validate.call_args.kwargs["origin"], "https://other.example")
        self.client.validate.return_value = Decision(False, "ip_rate_limited", retry_after_seconds=2)
        self.send(429, approve=True)
        self.client.validate.return_value = Decision(False, "authorization_issued")
        self.send(403, approve=True)
        self.client.validate.return_value = Decision(True, "valid")
        self.send(403, approve=True)
        self.client.validate.side_effect = TimeoutError
        self.send(503, token="sample")
        self.app.enqueue_once.assert_not_called()

    def test_only_the_approved_export_can_start_once(self):
        approved = {}
        now = 0

        def validate(key, *, operation_id, **options):
            if options.get("issue_authorization_seconds") == 60:
                token = f"sample-{now}"
                approved[token] = (operation_id, now + 60)
                return Decision(False, "authorization_issued", authorization_token=token)
            token = options.get("authorization_token")
            owner, expiry = approved.get(token, (None, 0))
            if owner != operation_id or now >= expiry:
                return Decision(False, "authorization_invalid")
            del approved[token]
            return Decision(True, "valid")

        self.client.validate.side_effect = validate
        context = dict(key_kind="publishable", scope="exports:create", origin="https://shop.example",
                       client_ip="127.0.0.1", operation_id="export-1", consumer_id="store")
        expired = self.send(200, approve=True)
        self.client.validate.assert_called_once_with("example", **context, issue_authorization_seconds=60)
        now += 60
        self.send(403, token=expired)
        token = self.send(200, approve=True)
        self.app.approved_export.return_value = ApprovedExport("export-2", "owner", "store")
        self.send(403, token=token)
        self.app.approved_export.return_value = ApprovedExport("export-1", "owner", "store")
        self.app.enqueue_once.assert_not_called()
        self.send(202, token=token)
        self.client.validate.assert_called_with("example", **context, authorization_token=token)
        self.send(403, token=token)
        self.app.enqueue_once.assert_called_once_with("export-1")
