"""Framework-independent handlers for an authenticated HTTPS application."""

from dataclasses import dataclass, field
from threading import Lock
from time import monotonic
from uuid import uuid4

from ukku_runtime import AccessDeniedError


@dataclass(frozen=True)
class Session:
    user: str
    consumer: str


@dataclass(frozen=True)
class Request:
    session: Session  # Resolved by the application.
    export_id: str
    key: str  # X-API-Key
    origin: str
    ip: str  # Socket peer or verified proxy result.


@dataclass(frozen=True)
class Reply:
    status: int
    headers: dict[str, str] = field(default_factory=dict)
    token: str = field(default="", repr=False)


@dataclass
class Selection:
    owner: Session
    skus: tuple[str, ...]
    lock: Lock = field(default_factory=Lock)
    queued: bool = False


def approve(client, request, token):
    context = dict(
        operation_id=request.export_id,
        origin=request.origin,
        client_ip=request.ip,
        consumer_id=request.session.consumer,
    )
    if token is None:
        approval = client.authorizations.issue(
            request.key, "exports:create", expires_in=60, **context
        )
        if not approval.token.strip():
            return Reply(503)
        return Reply(200, {"Cache-Control": "no-store"}, approval.token)
    client.authorizations.redeem(request.key, "exports:create", token=token, **context)
    return Reply(202)


class Exports:
    def __init__(self, client):
        self._client = client
        self._records = {}
        self._last_issue = {}
        self._lock = Lock()

    def save(self, owner: Session, skus: list[str]) -> str:
        """Save the authorized selection after the application's own checks."""
        export_id = str(uuid4())
        with self._lock:
            self._records[export_id] = Selection(owner, tuple(skus))
        return export_id

    def authorize(self, request: Request) -> Reply:
        """POST /exports/authorize"""
        return self._handle(request, None)

    def submit(self, request: Request, token: str) -> Reply:
        """POST /exports with X-Export-Token"""
        if not token or not token.strip():
            return Reply(401)
        return self._handle(request, token)

    def _handle(self, request, token):
        if not request.session.user or not request.key:
            return Reply(401)
        with self._lock:
            record = self._records.get(request.export_id)
            if (
                not record
                or record.owner != request.session
                or not request.session.consumer
                or not request.origin
                or request.origin == "null"
                or not request.ip
            ):
                return Reply(403)
            if not record.lock.acquire(blocking=False):
                return Reply(409)
        try:
            if record.queued:
                return Reply(409)
            if token is None:
                user = request.session.user
                with self._lock:
                    now = monotonic()
                    if user in self._last_issue and now - self._last_issue[user] < 60:
                        return Reply(429)
                    self._last_issue[user] = now
            reply = approve(self._client, request, token)
            # The worker reads the original SKUs from this in-memory queue.
            if reply.status == 202:
                record.queued = True
            return reply
        except AccessDeniedError as error:
            limited = error.decision.reason in {"ip_rate_limited", "rate_limited"}
            return Reply(429 if limited else 403)
        except Exception:
            return Reply(503)
        finally:
            record.lock.release()
