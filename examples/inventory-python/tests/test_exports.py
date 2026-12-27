import unittest
from dataclasses import replace
from threading import Event, Thread
from types import SimpleNamespace
from unittest.mock import patch

from exports import Exports, Request, Session


class Denied(Exception):
    decision = SimpleNamespace(reason="denied")


class Approvals:
    def __init__(self):
        self.issued = None
        self.expired = False
        self.empty = False
        self.offline = False
        self.usage = 0
        self.redemptions = 0
        self.entered = Event()
        self.resume = Event()
        self.resume.set()

    def issue(self, key, scope, *, expires_in, **context):
        if self.offline:
            raise ConnectionError
        if context["origin"] != "https://shop.example" or key != "storefront":
            raise Denied
        self.issued = (key, scope, expires_in, context)
        return SimpleNamespace(token="" if self.empty else "sample")

    def redeem(self, key, scope, *, token, **context):
        self.redemptions += 1
        self.entered.set()
        if not self.resume.wait(3) or self.offline:
            raise ConnectionError
        if self.expired or token != "sample" or self.issued != (key, scope, 60, context):
            raise Denied
        self.usage += 1


class ExportTests(unittest.TestCase):
    def setUp(self):
        self.enterContext(patch("exports.AccessDeniedError", Denied))
        self.runtime = Approvals()
        self.service = Exports(SimpleNamespace(authorizations=self.runtime))
        self.owner = Session("alice", "customer")
        skus = ["A100"]
        self.id = self.service.save(self.owner, skus)
        skus[0] = "changed"
        self.request = Request(
            self.owner, self.id, "storefront", "https://shop.example", "192.0.2.1"
        )

    def test_once_only(self):
        reply = self.service.authorize(self.request)
        self.assertEqual(reply.status, 200)
        self.assertEqual(reply.headers, {"Cache-Control": "no-store"})
        self.assertEqual(
            self.runtime.issued,
            ("storefront", "exports:create", 60, dict(
                operation_id=self.id, origin="https://shop.example",
                client_ip="192.0.2.1", consumer_id="customer",
            )),
        )
        self.assertEqual(self.runtime.usage, 0)
        record = self.service._records[self.id]
        self.assertFalse(record.queued)
        another = replace(self.request, export_id=self.service.save(self.owner, ["B200"]))
        self.assertEqual(self.service.authorize(another).status, 429)

        self.runtime.resume.clear()
        responses = []
        thread = Thread(target=lambda: responses.append(self.service.submit(self.request, reply.token)))
        thread.start()
        try:
            self.assertTrue(self.runtime.entered.wait(3))
            self.assertEqual(self.service.submit(self.request, reply.token).status, 409)
        finally:
            self.runtime.resume.set()
            thread.join()
        self.assertEqual(responses[0].status, 202)
        self.assertEqual(self.service.submit(self.request, reply.token).status, 409)
        self.assertTrue(record.queued)
        self.assertEqual(record.skus, ("A100",))
        self.assertEqual(self.runtime.redemptions, 1)
        self.assertEqual(self.runtime.usage, 1)

    def test_ownership_on_both_calls(self):
        for request in (
            replace(self.request, session=Session("bob", "customer")),
            replace(self.request, session=Session("alice", "other")),
            replace(self.request, session=Session("alice", "")),
            replace(self.request, key=""),
            replace(self.request, origin=""),
            replace(self.request, ip=""),
        ):
            self.assertIn(self.service.authorize(request).status, (401, 403))
            self.assertIn(self.service.submit(request, "sample").status, (401, 403))
        self.assertIsNone(self.runtime.issued)
        self.assertEqual(self.runtime.redemptions, 0)

    def test_failed_issue(self):
        self.runtime.empty = True
        self.assertEqual(self.service.authorize(self.request).status, 503)
        self.assertFalse(self.service._records[self.id].queued)
        self.assertEqual(self.runtime.usage, 0)

    def test_failed_redemption(self):
        token = self.service.authorize(self.request).token
        self.assertEqual(self.service.submit(self.request, "").status, 401)
        self.assertEqual(self.runtime.redemptions, 0)
        self.assertEqual(self.service.submit(self.request, "invalid").status, 403)
        for request in (
            replace(self.request, export_id=self.service.save(self.owner, ["B200"])),
            replace(self.request, key="other"),
            replace(self.request, origin="https://other.example"),
            replace(self.request, ip="192.0.2.2"),
        ):
            self.assertEqual(self.service.submit(request, token).status, 403)
            self.assertFalse(self.service._records[request.export_id].queued)
        self.runtime.expired = True
        self.assertEqual(self.service.submit(self.request, token).status, 403)
        self.runtime.offline = True
        self.assertEqual(self.service.submit(self.request, token).status, 503)
        self.assertFalse(self.service._records[self.id].queued)
        self.assertEqual(self.runtime.usage, 0)
