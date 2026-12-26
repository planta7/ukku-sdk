use super::*;
use ukku_runtime::Decision;

#[tokio::test]
async fn approve_then_redeem() {
    let request = Request {
        method: "POST",
        path: "/exports/authorize",
        session_user: "alice",
        api_key: "public",
        token: "",
        origin: "https://shop.example",
        verified_peer: "192.0.2.1",
        approved: Some(Approval {
            owner: "alice",
            consumer: "shop",
            export_id: "order-1",
        }),
    };
    let validate = async |input: ValidationRequest| {
        assert_eq!(input.consumer_id.as_deref(), Some("shop"));
        assert_eq!(input.operation_id.as_deref(), Some("order-1"));
        assert_eq!(input.key_kind, Some(ValidationRequestKeyKind::Publishable));
        let issued = input.issue_authorization_seconds == Some(60);
        let valid = !issued && input.authorization_token.as_deref() == Some("sample");
        Ok(Decision {
            valid,
            reason: if issued {
                "authorization_issued"
            } else if valid {
                "valid"
            } else {
                "denied"
            }
            .into(),
            authorization_token: issued.then(|| "sample".into()),
            consumer_id: None,
            key_kind: None,
            key_id: None,
            rate_limit: None,
            retry_after_seconds: None,
        })
    };
    let never = |_: &str| panic!("unexpected export");
    let issued = process(request, validate, never).await;
    assert_eq!(issued.status, 200);
    assert_eq!(issued.cache_control, "no-store");
    let redeem = Request {
        path: "/exports",
        token: issued.token.as_deref().unwrap(),
        ..request
    };
    for denied in [
        Request {
            session_user: "other",
            ..redeem
        },
        Request {
            token: "",
            ..redeem
        },
        Request {
            token: "expired",
            ..redeem
        },
        Request {
            origin: "",
            ..redeem
        },
    ] {
        assert_eq!(process(denied, validate, never).await.status, 403);
    }
    assert_eq!(process(redeem, async |_| Err(()), never).await.status, 503);
    let mut queued = false;
    assert_eq!(
        process(redeem, validate, |id| queued = id == "order-1")
            .await
            .status,
        202
    );
    assert!(queued);
}
