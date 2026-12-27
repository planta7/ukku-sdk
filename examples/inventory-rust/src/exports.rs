//! Framework-independent handlers for an authenticated HTTPS application.
use std::{
    collections::HashMap,
    net::IpAddr,
    sync::{
        Mutex, OnceLock,
        atomic::{AtomicBool, Ordering},
    },
    time::{Duration, Instant},
};
use ukku_runtime::{Check, Runtime};

/// Written by the application after checking the user's access to one SKU.
#[derive(Clone)]
pub struct SavedExport {
    pub id: String,
    pub owner: String,
    pub consumer: String,
    pub sku: String,
    pub api_key: String,
    pub origin: String,
    pub address: IpAddr,
}

#[derive(Clone, Copy)]
pub struct Request<'a> {
    pub id: &'a str,
    pub user: &'a str,
    pub consumer: &'a str,
    pub api_key: &'a str,
    pub origin: &'a str,
    pub address: IpAddr,
}

pub struct Response {
    pub status: u16,
    pub cache_control: &'static str,
    pub token: Option<String>,
}

fn response(status: u16) -> Response {
    Response {
        status,
        cache_control: "no-store",
        token: None,
    }
}

pub struct Denied;

pub trait Approvals {
    fn issue(&self, input: Check, id: &str) -> impl Future<Output = Result<String, Denied>>;
    fn redeem(
        &self,
        input: Check,
        id: &str,
        token: &str,
    ) -> impl Future<Output = Result<(), Denied>>;
}

impl Approvals for Runtime {
    async fn issue(&self, input: Check, id: &str) -> Result<String, Denied> {
        let approval = self
            .issue_authorization(input, id, 60)
            .await
            .map_err(|_| Denied)?;
        Ok(approval.token)
    }

    async fn redeem(&self, input: Check, id: &str, token: &str) -> Result<(), Denied> {
        self.redeem_authorization(input, id, token)
            .await
            .map_err(|_| Denied)?;
        Ok(())
    }
}

struct Entry {
    item: SavedExport,
    pending: AtomicBool,
    queued: OnceLock<()>,
}

// Cancellation or a failed redemption must release the in-flight reservation.
struct Reservation<'a>(&'a AtomicBool);
impl Drop for Reservation<'_> {
    fn drop(&mut self) {
        self.0.store(false, Ordering::Release);
    }
}

#[derive(Default)]
pub struct Exports {
    entries: HashMap<String, Entry>,
    attempts: Mutex<HashMap<String, Instant>>,
}

impl Exports {
    pub fn save(&mut self, item: SavedExport) -> bool {
        if [
            &item.id,
            &item.owner,
            &item.consumer,
            &item.sku,
            &item.api_key,
            &item.origin,
        ]
        .iter()
        .any(|value| value.trim().is_empty())
            || self.entries.contains_key(&item.id)
        {
            return false;
        }
        self.entries.insert(
            item.id.clone(),
            Entry {
                item,
                pending: AtomicBool::new(false),
                queued: OnceLock::new(),
            },
        );
        true
    }

    pub fn queued_sku(&self, id: &str) -> Option<&str> {
        let entry = self.entries.get(id)?;
        entry.queued.get()?;
        Some(&entry.item.sku)
    }

    fn lookup(&self, request: Request<'_>) -> Option<(&Entry, Check)> {
        let entry = self.entries.get(request.id)?;
        let item = &entry.item;
        if request.user != item.owner
            || request.consumer != item.consumer
            || request.api_key != item.api_key
            || request.origin != item.origin
            || request.address != item.address
        {
            return None;
        }
        let mut input = Check::new(request.api_key, "exports:create");
        input.origin = Some(request.origin.to_owned());
        input.client_ip = Some(request.address.to_string());
        input.consumer_id = Some(request.consumer.to_owned());
        Some((entry, input))
    }

    // POST /exports/authorize
    pub async fn authorize(&self, client: &impl Approvals, request: Request<'_>) -> Response {
        let Some((entry, input)) = self.lookup(request) else {
            return response(403);
        };
        if entry.pending.load(Ordering::Acquire) || entry.queued.get().is_some() {
            return response(409);
        }
        {
            let Ok(mut attempts) = self.attempts.lock() else {
                return response(503);
            };
            if attempts
                .get(request.user)
                .is_some_and(|last| last.elapsed() < Duration::from_secs(60))
            {
                return response(429);
            }
            attempts.insert(request.user.to_owned(), Instant::now());
        }
        match client.issue(input, &entry.item.id).await {
            Ok(token) if !token.trim().is_empty() => Response {
                token: Some(token),
                ..response(200)
            },
            _ => response(403),
        }
    }

    // POST /exports
    pub async fn export(
        &self,
        client: &impl Approvals,
        request: Request<'_>,
        token: &str,
    ) -> Response {
        let Some((entry, input)) = self.lookup(request) else {
            return response(403);
        };
        if token.trim().is_empty() {
            return response(400);
        }
        if entry.pending.swap(true, Ordering::AcqRel) {
            return response(409);
        }
        let _reservation = Reservation(&entry.pending);
        if entry.queued.get().is_some() {
            return response(409);
        }
        if client.redeem(input, &entry.item.id, token).await.is_err() {
            return response(403);
        }
        entry.queued.get_or_init(|| ());
        response(202)
    }
}
