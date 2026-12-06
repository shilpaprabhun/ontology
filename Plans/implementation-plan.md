# Implementation Plan

## Agreed implementation choices

Use **Go (Golang)** for the HTTP API, business rules, MongoDB initialization, seed command, and automated checks. Keep them in one Go module so they share one toolchain and can reuse business rules.

Use **Railway's native Infrastructure as Code** to define the API and private MongoDB services together in `.railway/railway.ts`. Use the `railway` npm package (`railway/iac`) for the TypeScript configuration. Preview infrastructure changes with `railway config plan` and apply them with `railway config apply`. [Railway IaC](https://docs.railway.com/infrastructure-as-code)

## Plan for review

Run one read-only HTTP service and one private MongoDB instance. Use Docker Compose locally and Railway Free for the hosted deployment.

Simplicity is mandatory. Each field, index, and service must support an agreed read or business rule. Each task produces an independently reviewable outcome. [Project rules](../AGENTS.md) · [Work item template](../factory/work-item.md)

### Proposed features and tasks

The [feature specs](features/README.md) propose a delivery sequence by bounded context. Each spec describes a shippable capability and its end-to-end acceptance. Its child tasks cover the individual contract, MongoDB, seed data, Go API, and release changes. The phases below supply the technical requirements and full-spike acceptance checks.

### Reference documents

- [Domain model](../contracts/domain-model.md) owns the vocabulary, bounded contexts, entity relationships, cardinalities, and business rules.
- [Entity schemas and storage](../contracts/schemas.md) owns the field dictionary, shared types, document shapes, and collection keys.
- [HTTP read contract](../contracts/http-api.md) owns the proposed GET routes, responses, pagination, and read paths.
- [Seed dataset and examples](../fixtures/README.md) owns the target volumes and the expected results for the demonstration.

### 1. Define schemas and contracts

Each bounded context owns its entity schemas. The API owns the HTTP contract. Start with the four references above.

Publish the OpenAPI contract with reusable schemas for shared types and entities. Mark required, optional, stored, and derived fields. Specify identifiers, timestamps, currency precision, request parameters, status codes, and the error response. For collection routes, settle the page-size default and limit, sort keys, and cursor behavior. Link cross-record constraints to their domain rule IDs.

**Review check** — Validate the contract offline. Every agreed GET route has a valid response example. Fixed cases exercise malformed cursors, missing resources, empty collections, and the difference between a current price and a captured price.

### 2. Define the database collections and indexes

Persistence owns this phase with the entity owners. It starts from the contracts in phase 1.

Map the ten collections and three embedded line types to MongoDB documents. Specify how each business key is enforced, including the compound shipment key. Map each GET to its query, projection, sort, and required index. Implement one repeatable Go initialization command for collections, validators, and indexes.

**Review check** — Run initialization twice against local MongoDB. Verify unique keys reject duplicates. Inspect query plans for category browsing, customer order history, and split shipments. Confirm pagination remains stable when two orders share a timestamp.

### 3. Generate and ingest synthetic data

Seed tooling owns this phase. It uses the contracts and collections from phases 1 and 2.

Build a Go seed command with fixed inputs, stable IDs, and repeatable writes. Validate the generated records and cross-record rules before loading. Load referenced records first and read them back to check counts and totals. Give the loader its own database credential.

**Review check** — A second load reproduces the same records and counts. A partial load can resume. The expected cart total, historical payment, and quantities shipped match the independently specified [seed cases](../fixtures/README.md).

### 4. Build the Go compute service

The HTTP API owns this phase. It uses the contracts and read paths from phases 1 and 2. Handler work can proceed alongside seeding.

Implement the GET routes in one Go HTTP process. Keep pricing arithmetic and shipment rules in testable Go functions. Read MongoDB with a read-only credential, batch price lookups per page or cart, and bound database calls with request timeouts. Log the route, status, duration, and request ID.

**Review check** — Go tests exercise every route against the contract with fixed inputs, including an empty cart, a missing payment, and an order with two shipments. A database failure produces the documented error response. Logs omit credentials and customer payloads.

### 5. Verify the complete spike locally

Integration owns this phase. It brings together the database, loader, and API from phases 2–4.

Package the Go commands and run the API and MongoDB with Docker Compose. Document a clean start, database initialization, seeding, and reads. Add contract and Go tests to the existing offline `make verify` target. Pin the Go toolchain and make build dependencies available offline. Keep tests that need a running database in a separate integration target.

**Review check** — From a fresh local database, initialize, seed twice, and exercise all eleven domain GET routes. Check two consecutive pages for omissions and duplicates, and follow the same customer's cart, order, payment, and shipments. Record the commands and expected results.

### 6. Define deployment and recovery

Deployment owns this phase. It begins once the local integration checks in phase 5 pass.

Deploy the same Go image to one Railway project with a private single-node MongoDB service on a persistent volume. Bind the API to the supplied port. Supply the private connection string through `MONGO_URL` using a scoped database credential for each command. Record who can reach the hosted API before enabling its public address. Run initialization and seeding as one-off commands inside the project. Document how to redeploy the previous API image and how to rebuild the synthetic dataset. [Railway MongoDB](https://docs.railway.com/databases/mongodb) · [Railway health checks](https://docs.railway.com/deployments/healthchecks)

**Review check** — Run deployed smoke checks separately from `make verify`. Check a process health endpoint and a seeded GET, then confirm the data survives a service restart. Let outbound traffic stop, verify the services sleep, and issue a GET that wakes them and returns the expected record. Configure the Go driver to stop background database traffic while idle and verify that behavior on the deployed service. Record the cold-read time and check usage against the shared $5 monthly credit. [Railway Free limits](https://docs.railway.com/pricing/free-plan) · [Railway idle detection](https://docs.railway.com/deployments/serverless)

**Approval requested** for the proposed feature sequence and acceptance criteria. Review begins with the domain vocabulary, schema dictionary, and HTTP contract. Implementation and deployment follow approval.
