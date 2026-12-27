use std::{env, fs, path::PathBuf, process::ExitCode};
use ukku_runtime::{Check, Runtime, StartOptions, start};

#[cfg(test)]
mod checks;
pub mod exports;

#[derive(Clone, Copy)]
enum Read {
    Inventory,
    Catalog,
    Report,
}

impl Read {
    fn parse(name: &str) -> Option<Self> {
        match name {
            "inventory" => Some(Self::Inventory),
            "catalog" => Some(Self::Catalog),
            "report" => Some(Self::Report),
            _ => None,
        }
    }

    fn key_file(self) -> &'static str {
        match self {
            Self::Catalog => "catalog.key",
            Self::Inventory | Self::Report => "consumer.key",
        }
    }

    fn produce(self) -> &'static str {
        match self {
            Self::Inventory => "SKU,Quantity\nA100,12",
            Self::Catalog => "SKU\nA100",
            Self::Report => r#"{"report":"ready"}"#,
        }
    }
}

type ReadResult<T> = Result<T, &'static str>;

trait Reader {
    async fn check(&self, input: Check) -> ReadResult<bool>;
    async fn check_public(&self, input: Check) -> ReadResult<bool>;
}

impl Reader for Runtime {
    async fn check(&self, input: Check) -> ReadResult<bool> {
        ukku_runtime::RuntimeClient::check(self, input)
            .await
            .map(|d| d.allowed())
            .map_err(|_| "Validation failed.")
    }

    async fn check_public(&self, input: Check) -> ReadResult<bool> {
        ukku_runtime::RuntimeClient::check_public(self, input)
            .await
            .map(|d| d.allowed())
            .map_err(|_| "Validation failed.")
    }
}

async fn read(client: &impl Reader, operation: Read, key: &str) -> ReadResult<&'static str> {
    if key.trim().is_empty() {
        return Err("Missing API key.");
    }
    let allowed = match operation {
        Read::Inventory => client.check(Check::new(key, "inventory:read")).await?,
        Read::Catalog => client.check_public(Check::new(key, "catalog:read")).await?,
        Read::Report => client.check(Check::new(key, "reports:read")).await?,
    };
    if !allowed {
        return Err("Access denied.");
    }
    Ok(operation.produce())
}

async fn run(operation: Read) -> ReadResult<&'static str> {
    let dir = env::var_os("UKKU_EXAMPLE_BUNDLE_DIR")
        .map(PathBuf::from)
        .unwrap_or_default();
    let key = fs::read_to_string(dir.join(operation.key_file()))
        .map_err(|_| "Unable to read the API key.")?;
    if key.trim().is_empty() {
        return Err("Missing API key.");
    }

    let mut options = StartOptions::default();
    if let Some(path) = env::var_os("UKKU_VALIDATOR_CA_FILE").filter(|p| !p.is_empty()) {
        options.ca_pem = Some(fs::read(path).map_err(|_| "Unable to read the CA certificate.")?);
    }
    let client = start(options)
        .await
        .map_err(|_| "Runtime startup failed.")?;
    let result = read(&client, operation, key.trim()).await;
    client
        .close()
        .await
        .map_err(|_| "Runtime shutdown failed.")?;
    result
}

#[tokio::main(flavor = "current_thread")]
async fn main() -> ExitCode {
    let mut args = env::args().skip(1);
    let command = args.next().as_deref().and_then(Read::parse);
    let Some(operation) = command.filter(|_| args.next().is_none()) else {
        eprintln!("Usage: ukku-inventory-example inventory|catalog|report");
        return ExitCode::from(2);
    };

    match run(operation).await {
        Ok(data) => {
            println!("{data}");
            ExitCode::SUCCESS
        }
        Err(message) => {
            eprintln!("{message}");
            ExitCode::FAILURE
        }
    }
}
