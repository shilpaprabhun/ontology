# Railway release checks

Use these checks for deployment changes in the [implementation plan](../Plans/implementation-plan.md). Record the environment, commit or image digest, deployment ID, and the result of each applicable check in the release task. Link that evidence from the feature spec.

## Before deploy

1. Pass `make verify` and the local MongoDB integration checks. Build the intended image using the Go version in `go.mod`. Run it with the deployment start command and a supplied `PORT`. Check that it binds on the container network, becomes ready for reads, and shuts down on SIGTERM within the configured drain window. [Railway networking](https://docs.railway.com/networking/troubleshooting/application-failed-to-respond) · [Deployment lifecycle](https://docs.railway.com/deployments/reference)
2. Confirm the linked project and environment. Run `railway config plan` for the native IaC and record the redacted summary. Check that MongoDB stays private and its volume is preserved. Check the intended API exposure, runtime secret references, read-only API credentials, and scoped credentials for one-off database operations. [Infrastructure as Code](https://docs.railway.com/infrastructure-as-code) · [Private networking](https://docs.railway.com/networking/private-networking)
3. Match the Railway healthcheck to the application's path and `PORT`. Set a bounded timeout and verify success when the API is ready to serve reads. Identify the previous known-good image or deployment and the procedure to restore it while retaining the MongoDB volume. [Railway healthchecks](https://docs.railway.com/deployments/healthchecks)

## After deploy

1. Confirm Railway activated the intended revision. Through the intended access path, check the health endpoint and a seeded GraphQL query. Assert HTTP success, the absence of GraphQL errors, the selected data fields, and a fixed business value from the [seed cases](../fixtures/README.md).
2. In the verification environment, repeat the seeded query after the planned restart and compare the result. If app sleep is enabled, observe sleep and issue the seeded query again. Record whether it wakes successfully, the response latency, and usage against the agreed budget. [Railway Serverless](https://docs.railway.com/deployments/serverless)
3. If a release smoke check fails, record the request and deployment ID with credentials and customer payloads redacted. Follow the agreed rollback procedure and repeat the same check on the restored deployment.

## Reseed the database

Run `make seed-railway` to make the production database match [fixtures/seed-data](../fixtures/seed-data/README.md) exactly. It deletes records that are not in those files, then runs the integration suite against the hosted API. It can be rerun at any time, including after an interrupted run. Pass `make verify` and try `./scripts/reseed.sh local` first.

The command needs Go, the Railway CLI signed in with `railway login`, and an SSH key registered with `railway ssh keys`. The [script](../scripts/reseed.sh) runs the Go loader inside the private MongoDB container. It first updates the collection rules and indexes. A temporary database user limited to the `parcel` database does the writing and is removed afterwards. The deployed API, the stored passwords and the volume stay as they are. Run `railway ssh --service mongo` once on a new computer to trust the Railway host key. [Railway SSH](https://docs.railway.com/cli/ssh)
