# Inventory in Rust

Use Rust 1.101.0 and Tokio. Follow the [sandbox setup](../README.md#prepare-a-sandbox)
for online validation or Outpost. Save the secret key as `consumer.key`
and a publishable key as `catalog.key` inside the private bundle directory.
Use a catalog key without browser origin or per-IP restrictions.
For a private HTTPS root, set `UKKU_VALIDATOR_CA_FILE` to its PEM file.
Provision response keys separately using `UKKU_RUNTIME_RESPONSE_JWKS`.
Adapt this command with the [ukku-integration skill](https://ukku.io/SKILL.md).

### Read inventory or the catalog

[src/main.rs](src/main.rs) checks `inventory:read` for stock and `catalog:read` for
product codes. Run one command at a time per replica. Only use CSV on exit code zero.

```sh
cargo run -- inventory
cargo run -- catalog
```

### Approve one export

Run the sample approval checks without credentials.

```sh
cargo test
```

Connect [src/exports.rs](src/exports.rs) to your [HTTPS export routes](../README.md#approve-one-export).
Supply an authenticated user and a stored, authorized selection. Reject duplicate
headers, limit approvals per user and queue each export ID at most once.
Send the returned cache and retry headers. Keep tokens out of logs.
