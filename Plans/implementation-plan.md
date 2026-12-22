# Implementation Plan

## Agreed implementation choices

Use **Go (Golang)** for the GraphQL API, business rules, MongoDB initialization, seed command, and automated checks. Keep them in one Go module so they share one toolchain and can reuse business rules.

Use **Railway's native Infrastructure as Code** to define the API and private MongoDB services together in `.railway/railway.ts`. Use the `railway` npm package (`railway/iac`) for the TypeScript configuration. Preview infrastructure changes with `railway config plan` and apply them with `railway config apply`. [Railway IaC](https://docs.railway.com/infrastructure-as-code)

## Plan for review

Run one read-only Go GraphQL service and one private MongoDB instance. Use Docker Compose locally and Railway Free for the hosted deployment.

Simplicity is mandatory. Each field, index, and service must support an agreed read or business rule. Each task produces an independently reviewable outcome. [Project rules](../AGENTS.md) · [Work item template](../factory/work-item.md)

### API architecture

Use schema-first **gqlgen** with the standard library’s `net/http` server and the official MongoDB Go driver already in the module. The SDL is the client contract. gqlgen generates Go types and resolver interfaces so a schema change is checked by the compiler. The runtime-binding alternative, graph-gophers/graphql-go, also accepts SDL and avoids the generation step. Generated interfaces suit this repository’s contract review and offline build gate. [gqlgen](https://gqlgen.com/) · [graph-gophers/graphql-go](https://github.com/graph-gophers/graphql-go)

One handler at `POST /graphql` executes queries across the eight contexts. Resolvers translate inputs and selections into the owning context’s Go reads. Domain functions calculate business values and MongoDB adapters perform indexed reads under the request deadline. Use one explicit bulk lookup for selected prices on a product page or cart quote. Introduce a request-scoped loader only when independently resolved fields need to share a batch. [gqlgen batching](https://gqlgen.com/reference/dataloaders/)

### Proposed features and tasks

The [feature specs](features/README.md) propose a delivery sequence by bounded context. Each spec describes a shippable capability and its end-to-end acceptance. Its child tasks cover the individual contract, MongoDB, seed data, Go API, and release changes. The phases below supply the technical requirements and full-spike acceptance checks.

### Reference documents

- [Domain model](../contracts/domain-model.md) owns the vocabulary, bounded contexts, entity relationships, cardinalities, and business rules.
- [Entity schemas and storage](../contracts/schemas.md) owns the field dictionary, shared types, document shapes, and collection keys.
- [GraphQL read contract](../contracts/graphql-api.md) maps each query field to its read path and defines pagination, nullability and errors.
- [Seed dataset and examples](../fixtures/README.md) owns the target volumes and the expected results for the demonstration.

### 1. Define schemas and contracts

Each bounded context owns its entity schemas. The API owns the shared GraphQL contract. Start with the four references above.

Deliver executable SDL incrementally with each feature. Product catalog sets up gqlgen, pins compatible generator and runtime versions in the Go module and commits the configuration and generated Go. Define field types, arguments, nullability, scalar mappings and errors. For pages, settle the default and maximum size and test the cursor against every sort key. Link cross-record constraints to their domain rule IDs.

**Review check** — Regenerate from committed SDL with prepared dependencies offline and fail on generated drift. Validate named query documents against the schema and execute them with fixed variables and expected data and errors. Fixed cases exercise malformed cursors, missing resources, empty collections, and the difference between a current price and a captured price.

### 2. Define the database collections and indexes

Persistence owns this phase with the entity owners. It starts from the contracts in phase 1.

Map the ten collections and three embedded line types to MongoDB documents. Specify how each business key is enforced, including the compound shipment key. Map each query field to its query, projection, sort, and required index. Implement one repeatable Go initialization command for collections, validators, and indexes.

**Review check** — Run initialization twice against local MongoDB. Verify unique keys reject duplicates. Inspect query plans for category browsing, customer order history, and split shipments. Confirm pagination remains stable when two orders share a timestamp.

### 3. Generate and ingest synthetic data

Seed tooling owns this phase. It uses the contracts and collections from phases 1 and 2.

Build a Go seed command with fixed inputs, stable IDs, and repeatable writes. Validate the generated records and cross-record rules before loading. Load referenced records first and read them back to check counts and totals. Give the loader its own database credential.

**Review check** — A second load reproduces the same records and counts. A partial load can resume. The expected cart total, historical payment, and quantities shipped match the independently specified [seed cases](../fixtures/README.md).

### 4. Build the Go compute service

The GraphQL API owns this phase. It uses the contracts and read paths from phases 1 and 2. Resolver work can proceed alongside seeding.

Mount the query-only schema on the shared handler. Bound request bytes, execution time and operation complexity. Account for aliases and requested page sizes before execution. Keep pricing arithmetic and shipment rules in testable Go functions. Read MongoDB with a read-only credential, batch price lookups per page or cart, and bound database calls with request timeouts. Log operation name when supplied, result status, duration and request ID. Exclude query text and variables. [gqlgen complexity limits](https://gqlgen.com/reference/complexity/)

**Review check** — Go tests execute named queries through the HTTP handler for every agreed read against the contract with fixed inputs, including an empty cart, a missing payment, and an order with two shipments. Verify selected fields, null and empty results, validation before store access, partial data beside a field error, and rejection of over-budget queries before execution. Logs omit credentials and customer payloads.

### 5. Verify the complete spike locally

Integration owns this phase. It brings together the database, loader, and API from phases 2–4.

Package the Go commands and run the API and MongoDB with Docker Compose. Document a clean start, database initialization, seeding, and reads. Add contract and Go tests to the existing offline `make verify` target. Pin the Go toolchain and make build dependencies available offline. Keep tests that need a running database in a separate integration target.

**Review check** — From a fresh local database, initialize, seed twice, and exercise all eleven GraphQL reads. Check two consecutive pages for omissions and duplicates, and follow the same customer's cart, order, payment, and shipments. Record the commands and expected results.

### 6. Define deployment and recovery

Deployment owns this phase. It begins once the local integration checks in phase 5 pass.

Deploy the same Go image to one Railway project with a private single-node MongoDB service on a persistent volume. Bind the API to the supplied port. Supply the private connection string through `MONGO_URL` using a scoped database credential for each command. Record who can reach the hosted API before enabling its public address. Run initialization and seeding as one-off commands inside the project. Document how to redeploy the previous API image and how to rebuild the synthetic dataset. [Railway MongoDB](https://docs.railway.com/databases/mongodb) · [Railway health checks](https://docs.railway.com/deployments/healthchecks)

**Review check** — Run deployed smoke checks separately from `make verify`. Check a process health endpoint and a seeded GraphQL query, then confirm the data survives a service restart. Let outbound traffic stop, verify the services sleep, and post the same query to wake them and verify the expected record. Configure the Go driver to stop background database traffic while idle and verify that behavior on the deployed service. Record the cold-read time and check usage against the shared $5 monthly credit. [Railway Free limits](https://docs.railway.com/pricing/free-plan) · [Railway idle detection](https://docs.railway.com/deployments/serverless)

**Approval requested** for the proposed feature sequence and acceptance criteria. Review begins with the domain vocabulary, schema dictionary, and GraphQL contract. Implementation and deployment follow approval.

## Planning verification · 2026-12-06

The API architecture owns this revision. Document checks covered all eleven fields, their feature owners, the spec versions pinned by the eight task lists, task dependencies and local links. The independent planning review identified missing integration prerequisites and checks for price selection and request size. The revised tasks include those cases.

`git diff --check` and the factory scaffold checks passed. With Go 1.27.4, `make verify` reached `go vet -mod=readonly ./...` and stopped at “no packages to vet”. This checkout contains no Go packages. Schema generation, handler tests, MongoDB integration and Railway smoke checks are scheduled in the feature tasks.
