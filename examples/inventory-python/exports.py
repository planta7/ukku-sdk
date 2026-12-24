"""One-time approval for an export requested by a signed-in user."""

from dataclasses import dataclass
from http.server import BaseHTTPRequestHandler
import json
from typing import Protocol

from ukku_runtime import RuntimeClient


@dataclass(frozen=True)
class ApprovedExport:
    id: str
    owner_id: str
    consumer_id: str


class ExportApp(Protocol):
    def authenticate(self, request: BaseHTTPRequestHandler) -> str | None: ...
    def approved_export(self, user_id: str) -> ApprovedExport | None: ...
    def enqueue_once(self, operation_id: str) -> None: ...


def export_handler(client: RuntimeClient, app: ExportApp):
    class ExportHandler(BaseHTTPRequestHandler):
        def log_message(self, *_):
            pass

        def single_header(self, name):
            values = self.headers.get_all(name, [])
            return values[0] if len(values) == 1 else None

        def do_POST(self):
            if self.path not in ("/exports/authorize", "/exports"):
                return self.reply(404)
            issuing = self.path == "/exports/authorize"
            try:
                user = app.authenticate(self)
                key = self.single_header("X-API-Key")
                if not user or not key:
                    return self.reply(401)
                job = app.approved_export(user)
                if not job or job.owner_id != user or not job.id or not job.consumer_id:
                    return self.reply(403)
                origin = self.single_header("Origin")
                if not origin or origin == "null":
                    return self.reply(403)

                if issuing:
                    options = {"issue_authorization_seconds": 60}
                else:
                    token = self.single_header("X-Export-Token")
                    if not token:
                        return self.reply(403)
                    options = {"authorization_token": token}

                decision = client.validate(
                    key, key_kind="publishable", scope="exports:create",
                    origin=origin, client_ip=self.client_address[0],
                    consumer_id=job.consumer_id, operation_id=job.id, **options,
                )
                if decision.reason in ("ip_rate_limited", "rate_limited"):
                    return self.reply(429, retry=decision.retry_after_seconds)
                if issuing:
                    if decision.valid or decision.reason != "authorization_issued" or not decision.authorization_token:
                        return self.reply(403)
                    return self.reply(200, token=decision.authorization_token)
                if not decision.valid:
                    return self.reply(403)
                app.enqueue_once(job.id)
            except Exception:
                return self.reply(503)
            self.reply(202)

        def reply(self, status, *, token=None, retry=None):
            body = json.dumps({"token": token}).encode() if token else b""
            self.send_response(status)
            self.send_header("Cache-Control", "no-store")
            self.send_header("Content-Length", str(len(body)))
            if token:
                self.send_header("Content-Type", "application/json")
            if retry is not None:
                self.send_header("Retry-After", str(retry))
            self.end_headers()
            self.wfile.write(body)

    return ExportHandler
