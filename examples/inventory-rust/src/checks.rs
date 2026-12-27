use super::*;
use exports::{Approvals, Denied, Exports, Request, SavedExport};
use std::cell::Cell;

struct FakeReader {
    scope: &'static str,
    public: bool,
    decision: ReadResult<bool>,
}

impl FakeReader {
    fn validate(&self, input: Check, public: bool) -> ReadResult<bool> {
        assert!(!input.api_key.is_empty());
        assert_eq!((input.scope.as_str(), public), (self.scope, self.public));
        if input.api_key != if public { "public" } else { "secret" } {
            return Ok(false);
        }
        self.decision
    }
}

impl Reader for FakeReader {
    async fn check(&self, input: Check) -> ReadResult<bool> {
        self.validate(input, false)
    }

    async fn check_public(&self, input: Check) -> ReadResult<bool> {
        self.validate(input, true)
    }
}

#[tokio::test]
async fn only_approved_reads_return_data() {
    for (name, file, scope, public, output) in [
        ("catalog", "catalog.key", "catalog:read", true, "SKU\nA100"),
        (
            "inventory",
            "consumer.key",
            "inventory:read",
            false,
            "SKU,Quantity\nA100,12",
        ),
        (
            "report",
            "consumer.key",
            "reports:read",
            false,
            r#"{"report":"ready"}"#,
        ),
    ] {
        let operation = Read::parse(name).unwrap();
        assert_eq!(operation.key_file(), file);
        let mut reader = FakeReader {
            scope,
            public,
            decision: Ok(true),
        };
        let (key, wrong) = if public {
            ("public", "secret")
        } else {
            ("secret", "public")
        };
        assert_eq!(read(&reader, operation, key).await, Ok(output));
        assert!(read(&reader, operation, "").await.is_err());
        assert!(read(&reader, operation, wrong).await.is_err());
        for denial in [
            Ok(false),
            Err("rate limit"),
            Err("lease"),
            Err("unavailable"),
        ] {
            reader.decision = denial;
            assert!(read(&reader, operation, key).await.is_err());
        }
    }
    assert!(Read::parse("unknown").is_none());
}

#[derive(Default)]
struct FakeApprovals {
    issues: Cell<usize>,
    redeems: Cell<usize>,
    expired: bool,
    unavailable: bool,
    empty: bool,
}

fn check_context(input: &Check) {
    assert_eq!(input.origin.as_deref(), Some("https://shop.example"));
    assert_eq!(input.client_ip.as_deref(), Some("192.0.2.1"));
    assert_eq!(input.consumer_id.as_deref(), Some("store"));
}

impl Approvals for FakeApprovals {
    async fn issue(&self, input: Check, id: &str) -> Result<String, Denied> {
        check_context(&input);
        assert_eq!(id, "one");
        self.issues.set(self.issues.get() + 1);
        if self.unavailable {
            return Err(Denied);
        }
        Ok(if self.empty {
            String::new()
        } else {
            "once".into()
        })
    }

    async fn redeem(&self, input: Check, id: &str, token: &str) -> Result<(), Denied> {
        check_context(&input);
        self.redeems.set(self.redeems.get() + 1);
        if self.expired
            || self.unavailable
            || self.issues.get() != 1
            || id != "one"
            || token != "once"
        {
            return Err(Denied);
        }
        tokio::task::yield_now().await;
        Ok(())
    }
}

fn fixture() -> (Exports, Request<'static>) {
    let request = Request {
        id: "one",
        user: "user",
        consumer: "store",
        api_key: "public",
        origin: "https://shop.example",
        address: "192.0.2.1".parse().unwrap(),
    };
    let item = SavedExport {
        id: request.id.into(),
        owner: request.user.into(),
        consumer: request.consumer.into(),
        sku: "A100".into(),
        api_key: request.api_key.into(),
        origin: request.origin.into(),
        address: request.address,
    };
    let mut exports = Exports::default();
    assert!(exports.save(item.clone()));
    assert!(!exports.save(item.clone()));
    assert!(exports.save(SavedExport {
        id: "two".into(),
        sku: "B200".into(),
        ..item
    }));
    (exports, request)
}

#[tokio::test]
async fn ownership_and_browser_context_are_checked_twice() {
    let (exports, request) = fixture();
    let client = FakeApprovals::default();
    for other in [
        Request {
            id: "missing",
            ..request
        },
        Request {
            user: "other",
            ..request
        },
        Request {
            consumer: "other",
            ..request
        },
        Request {
            consumer: "",
            ..request
        },
        Request {
            api_key: "",
            ..request
        },
        Request {
            api_key: "other",
            ..request
        },
        Request {
            origin: "",
            ..request
        },
        Request {
            origin: "https://other.example",
            ..request
        },
        Request {
            address: "192.0.2.2".parse().unwrap(),
            ..request
        },
    ] {
        assert_eq!(exports.authorize(&client, other).await.status, 403);
        assert_eq!(exports.export(&client, other, "once").await.status, 403);
    }
    assert_eq!(client.issues.get(), 0);
    assert_eq!(client.redeems.get(), 0);
}

#[tokio::test]
async fn a_token_only_queues_one_approved_job() {
    let (exports, request) = fixture();
    let client = FakeApprovals::default();
    let approval = exports.authorize(&client, request).await;
    assert_eq!((approval.status, approval.cache_control), (200, "no-store"));
    assert!(exports.queued_sku("one").is_none());
    let token = approval.token.unwrap();
    let other = Request {
        id: "two",
        ..request
    };
    assert_eq!(exports.authorize(&client, other).await.status, 429);
    assert_eq!(client.issues.get(), 1);
    assert_eq!(exports.export(&client, request, "").await.status, 400);
    assert_eq!(client.redeems.get(), 0);
    assert_eq!(exports.export(&client, other, &token).await.status, 403);
    assert!(exports.queued_sku("two").is_none());
    let (first, second) = tokio::join!(
        exports.export(&client, request, &token),
        exports.export(&client, request, &token)
    );
    let mut statuses = [first.status, second.status];
    statuses.sort();
    assert_eq!(statuses, [202, 409]);
    assert_eq!(exports.queued_sku("one"), Some("A100"));
    assert_eq!(exports.export(&client, request, &token).await.status, 409);
    assert_eq!(client.redeems.get(), 2);
}

#[tokio::test]
async fn errors_and_expiry_never_queue_work() {
    for failed in [false, true] {
        let (exports, request) = fixture();
        let mut client = FakeApprovals {
            empty: !failed,
            unavailable: failed,
            ..Default::default()
        };
        let result = exports.authorize(&client, request).await;
        assert_eq!(result.status, 403);
        assert!(result.token.is_none());
        let (exports, request) = fixture();
        client = FakeApprovals::default();
        let token = exports.authorize(&client, request).await.token.unwrap();
        client.expired = !failed;
        client.unavailable = failed;
        assert_eq!(exports.export(&client, request, &token).await.status, 403);
        assert!(exports.queued_sku("one").is_none());
    }
}
