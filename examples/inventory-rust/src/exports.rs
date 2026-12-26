//! Adapt to your HTTPS handlers. Read single headers and reject duplicates.
#![allow(dead_code)]
use ukku_runtime::{RuntimeClient, ValidationRequest, ValidationRequestKeyKind};

#[derive(Clone, Copy)]
pub struct Approval<'a> {
    pub owner: &'a str,
    pub consumer: &'a str,
    pub export_id: &'a str,
}
#[derive(Clone, Copy)]
pub struct Request<'a> {
    pub method: &'a str,
    pub path: &'a str,
    pub session_user: &'a str,
    pub api_key: &'a str, // X-API-Key
    pub token: &'a str,   // X-Export-Token
    pub origin: &'a str,
    pub verified_peer: &'a str,
    pub approved: Option<Approval<'a>>, // Load from trusted storage for this user.
}
pub struct Reply {
    pub status: u16,
    pub token: Option<String>,
    pub retry_after: Option<i64>,
    pub cache_control: &'static str,
}

pub async fn handle(
    request: Request<'_>,
    client: &RuntimeClient,
    enqueue_once: impl FnOnce(&str),
) -> Reply {
    process(
        request,
        async |input| client.validate(input).await.map_err(|_| ()),
        enqueue_once,
    )
    .await
}

async fn process(
    request: Request<'_>,
    validate: impl AsyncFnOnce(ValidationRequest) -> Result<ukku_runtime::Decision, ()>,
    enqueue_once: impl FnOnce(&str),
) -> Reply {
    let reply = |status| Reply {
        status,
        token: None,
        retry_after: None,
        cache_control: "no-store",
    };
    let issuing = match (request.method, request.path) {
        ("POST", "/exports/authorize") => true,
        ("POST", "/exports") => false,
        _ => return reply(404),
    };
    if request.session_user.trim().is_empty() || request.api_key.trim().is_empty() {
        return reply(401);
    }
    let Some(job) = request.approved else {
        return reply(403);
    };
    if job.owner != request.session_user
        || job.export_id.trim().is_empty()
        || job.consumer.trim().is_empty()
        || request.origin.trim().is_empty()
        || request.origin == "null"
        || request.verified_peer.trim().is_empty()
        || !issuing && request.token.trim().is_empty()
    {
        return reply(403);
    }
    let mut input = ValidationRequest::new(request.api_key.into(), "exports:create".into());
    input.key_kind = Some(ValidationRequestKeyKind::Publishable);
    input.operation_id = Some(job.export_id.into());
    input.consumer_id = Some(job.consumer.into());
    input.origin = Some(request.origin.into());
    input.client_ip = Some(request.verified_peer.into());
    if issuing {
        input.issue_authorization_seconds = Some(60);
    } else {
        input.authorization_token = Some(request.token.into());
    }
    let Ok(decision) = validate(input).await else {
        return reply(503);
    };
    if matches!(decision.reason.as_str(), "ip_rate_limited" | "rate_limited") {
        return Reply {
            retry_after: decision.retry_after_seconds,
            ..reply(429)
        };
    }
    if issuing {
        if !decision.valid
            && decision.reason == "authorization_issued"
            && decision
                .authorization_token
                .as_ref()
                .is_some_and(|t| !t.trim().is_empty())
        {
            return Reply {
                token: decision.authorization_token,
                ..reply(200)
            };
        }
    } else if decision.valid {
        enqueue_once(job.export_id);
        return reply(202);
    }
    reply(403)
}

#[cfg(test)]
#[path = "checks.rs"]
mod checks;
