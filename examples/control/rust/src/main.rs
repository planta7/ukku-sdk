use std::env;
use ukku_control::{ControlClient, ListProductsParams, OrganizationStatus};

#[tokio::main(flavor = "current_thread")]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let token = env::var("UKKU_OPERATOR_TOKEN")?;
    let organization = env::var("UKKU_ORGANIZATION_ID")?;
    if organization.trim().is_empty() {
        return Err("Select an organization".into());
    }
    let client = ControlClient::new(&env::var("UKKU_CONTROL_URL")?, move || token.clone())?;
    let memberships = client
        .list_organizations()
        .await?
        .json
        .ok_or("Missing memberships")?;
    let active = memberships
        .items
        .unwrap_or_default()
        .iter()
        .any(|org| org.id == organization && org.status == OrganizationStatus::Active);
    if !active {
        return Err("No active membership".into());
    }
    let mut params = ListProductsParams::new(organization);
    params.limit = Some(25);
    let page = client
        .list_products(params)
        .await?
        .json
        .ok_or("Missing page")?;
    for product in page.items {
        println!("{}", product.slug);
    }
    Ok(())
}
