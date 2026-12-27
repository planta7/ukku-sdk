use std::{env, error::Error, process::ExitCode};
use ukku_control::{ControlClient, ListProductsOptions, OrganizationStatus};

fn required(name: &str) -> Result<String, Box<dyn Error>> {
    let value = env::var(name)?.trim().to_owned();
    if value.is_empty() {
        return Err("missing configuration".into());
    }
    Ok(value)
}

fn control_origin() -> Result<String, Box<dyn Error>> {
    let input = match env::var("UKKU_API_URL") {
        Ok(input) => input,
        Err(env::VarError::NotPresent) => "https://console.ukku.io".to_owned(),
        Err(err) => return Err(err.into()),
    };
    let base = input.strip_suffix('/').unwrap_or(&input);
    let (scheme, authority) = base.split_once("://").ok_or("missing scheme")?;
    if authority.is_empty() || authority.contains(['/', '?', '#', '@', '\\']) {
        return Err("invalid Control origin".into());
    }
    let local = ["127.0.0.1", "localhost", "[::1]"].iter().any(|host| {
        authority == *host
            || authority
                .strip_prefix(host)
                .and_then(|s| s.strip_prefix(':'))
                .is_some_and(|port| port.parse::<u16>().is_ok())
    });
    if scheme != "https" && !(scheme == "http" && local) {
        return Err("HTTPS required".into());
    }
    Ok(base.to_owned())
}

async fn products() -> Result<(), Box<dyn Error>> {
    let token = required("UKKU_OPERATOR_TOKEN")?;
    let id = required("UKKU_ORGANIZATION_ID")?;
    let base = control_origin()?;
    let client = ControlClient::new(&base, move || token.clone())?;
    let memberships = client
        .organizations()
        .list()
        .await?
        .json
        .and_then(|page| page.items)
        .unwrap_or_default();
    if !memberships
        .iter()
        .any(|entry| entry.id == id && entry.status == OrganizationStatus::Active)
    {
        return Err("no active membership".into());
    }

    let org = client.organization(&id)?;
    let options = ListProductsOptions {
        limit: Some(25),
        ..Default::default()
    };
    let page = org
        .products()
        .list(options)
        .await?
        .json
        .ok_or("missing product page")?;
    for product in page.items.iter().take(25) {
        println!("{}", product.slug);
    }
    Ok(())
}

#[tokio::main(flavor = "current_thread")]
async fn main() -> ExitCode {
    if products().await.is_err() {
        eprintln!("Could not list products. Check your token, organization and access.");
        return ExitCode::FAILURE;
    }
    ExitCode::SUCCESS
}
