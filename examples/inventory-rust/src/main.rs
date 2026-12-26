mod exports;
use std::{env, fs, path::PathBuf};
use ukku_runtime::{Config, RuntimeClient, ValidationRequest, ValidationRequestKeyKind};

#[tokio::main(flavor = "current_thread")]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let catalog = match env::args().nth(1).as_deref() {
        Some("inventory") => false,
        Some("catalog") => true,
        _ => return Err("Expected inventory or catalog".into()),
    };
    let bundle = PathBuf::from(env::var("UKKU_EXAMPLE_BUNDLE_DIR")?);
    let id = env::var("UKKU_RUNTIME_INSTANCE_ID")?;
    let replica = bundle.join(&id);
    let client = RuntimeClient::new(Config {
        validator_url: env::var("UKKU_VALIDATOR_URL")?,
        license_file: bundle.join("license.json"),
        enrollment_key: bundle.join("enrollment.pem"),
        instance_key: replica.join("instance.pem"),
        instance_id: id,
        state_file: replica.join("lease.json"),
        ca_pem: env::var_os("UKKU_VALIDATOR_CA_FILE")
            .map(fs::read)
            .transpose()?,
    })?;
    let key = fs::read_to_string(bundle.join(if catalog {
        "catalog.key"
    } else {
        "consumer.key"
    }))?;
    client.ensure_lease().await?;
    let (kind, scope) = if catalog {
        (ValidationRequestKeyKind::Publishable, "catalog:read")
    } else {
        (ValidationRequestKeyKind::Secret, "inventory:read")
    };
    let mut request = ValidationRequest::new(key.trim().into(), scope.into());
    request.key_kind = Some(kind);
    let result = client.validate(request).await;
    client.release().await?;
    if !result?.valid {
        return Err("Access denied".into());
    }
    println!(
        "{}",
        if catalog {
            "SKU\nA100"
        } else {
            "SKU,Quantity\nA100,12"
        }
    );
    Ok(())
}
