# Inventory service in TypeScript

`GET /inventory` returns stock levels to a service with a secret key.
`GET /catalog` returns product codes to a storefront with a publishable key.
The service passes the browser’s Origin header and the direct client address to ukku.

Use the [ukku-integration skill](https://ukku.io/SKILL.md)
to adapt the example to your application.

## Run the service

Use Node.js 26.15.1. [Prepare the sandbox](../README.md#prepare-a-sandbox) and choose
[online validation](../README.md#validate-online) or [Outpost](../README.md#use-outpost).
For a private CA, set `UKKU_VALIDATOR_CA_FILE` to its PEM file.

```sh
export UKKU_EXAMPLE_PORT=8080
npm install
npm test
npm start
```

[Call both routes](../README.md#call-the-http-service) from another terminal.
The service obtains a lease before listening and renews it while idle.
Press Ctrl+C to stop the service and release the lease.

## Advanced example

### Approve one export

Use [one-time authorization](../README.md#approve-one-export) to let a
signed-in user start an approved inventory export within 60 seconds.

Use [exportHandler](exports.ts) in your application’s HTTPS service.
Look up the approval from the user’s session on each request. Use the
export ID to prevent duplicate jobs.

Run the example with sample approvals.

```sh
node --test exports.test.ts
```
