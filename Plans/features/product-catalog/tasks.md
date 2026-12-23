---
name: "Product catalog"
written: "2026-12-05"
last_updated: "2026-12-23"
version: "2.1.0"
status: Deployed
feature_spec_version: "2.1.0"
validation:
  status: validated
  date: "2026-12-23"
---

# Product catalog tasks

Parent [Product catalog feature spec](feature-spec.md). Use the [task issue template](../../../factory/work-item.md) when assigning a task. The feature owner records integrated acceptance in the spec.

### F01-T01 Prepare gqlgen for the offline Go build

- **Depends on.** Factory scaffold.
- **Deliverable.** Pin a compatible gqlgen tool and runtime in the existing Go module. Prepare the dependencies for CI and offline generation. Commit dependency checksums.
- **Practices.** Use the module version as the toolchain source. Prepare modules before the offline run.
- **Checks.** Run `make verify` with dependencies prepared and network access disabled. Confirm an unformatted Go file in a disposable copy fails the formatting step.

### F01-T02 Define the category and brand contracts

- **Depends on.** F01-T01 and the pagination decisions in the feature spec.
- **Deliverable.** Define the categories and brand fields in executable SDL, the category page type, and named query fixtures with expected data and errors.
- **Practices.** Keep stored and response-only fields explicit. Commit gqlgen configuration and generated Go, validate named operations, and check offline regeneration for drift in `make verify`.
- **Checks.** Validate a category page with a continuation cursor, the final page, an invalid cursor error, a found brand, and an unknown brand example.

### F01-T03 Initialize the catalog collections

- **Depends on.** F01-T01 and catalog collection keys from the schema dictionary.
- **Deliverable.** Add validators and business keys for Categories, Brands, and Products to the Go initializer, including the category and SKU browse index.
- **Practices.** Apply initialization idempotently and use the scoped writer and bounded database calls.
- **Checks.** In disposable MongoDB run initialization twice. Verify the three business keys reject duplicates, a document missing a required field fails validation, and the product browse index exists.

### F01-T04 Validate catalog records before loading

- **Depends on.** F01-T01 and CAT-01.
- **Deliverable.** Implement catalog validation for descriptions, references, and the copied brand name.
- **Practices.** Keep cross-record rules in Go domain code with stable rule IDs. Use fixed fixtures independent of MongoDB.
- **Checks.** Unit-test a correct brand copy, a missing category or brand, a whitespace-only description, and a copied brand name that differs from the owning Brand.

### F01-T05 Generate and load catalog fixtures

- **Depends on.** F01-T03 and F01-T04.
- **Deliverable.** Generate stable IDs for 20 categories, 82 brands, and 114 products, including an empty category and the demo SKU. Write dependencies before products.
- **Practices.** Validate the batch before writing and retry by business key. Use a deterministic seed and a scoped loader credential.
- **Checks.** Unit-test deterministic generation and counts. Interrupt a component load after parent writes, then rerun and verify counts and records match a clean load.

### F01-T06 Serve the category list

- **Depends on.** F01-T02 and F01-T03.
- **Deliverable.** Implement the category resolver in category ID order with limit and cursor.
- **Practices.** Use indexed ordering and bounded request context. Route pagination parsing through the shared contract behavior.
- **Checks.** Query the GraphQL handler with two pages over cat-a, cat-b, cat-c, an empty collection, and invalid limit or cursor. Verify invalid input fails before querying the store.

### F01-T07 Serve brand detail

- **Depends on.** F01-T02 and F01-T03.
- **Deliverable.** Read a brand by its business key and return the ID and name.
- **Practices.** Project contract fields, propagate request context, and use the agreed error response.
- **Checks.** Query the GraphQL handler with brand-nivia, a missing brand returning null, and an injected lookup error with the documented field error and path.

### F01-T08 Wire the Go service lifecycle

- **Depends on.** F01-T06, F01-T07 and the agreed readiness, request size, complexity and timeout settings.
- **Deliverable.** Mount gqlgen at POST /graphql, bind to PORT, wire HTTP readiness and shutdown, and add operation name, status, duration, and request ID logging.
- **Practices.** Bound request bytes, operation complexity, startup and database calls. Charge aliases and page sizes against the operation budget. Drain active requests on SIGTERM and omit credentials and customer payloads from logs.
- **Checks.** Exercise a reachable and an unavailable MongoDB dependency, a cancelled or timed-out request, and SIGTERM. Accept a valid request at the byte limit and reject one byte over it before any store call. Verify over-budget and invalid queries trigger zero store calls, while a failed brand lookup beside a successful categories field returns partial data and an error path. Check metadata and redaction, then run `go test -race ./...`.

### F01-T09 Package the local services

- **Depends on.** F01-T05 through F01-T08.
- **Deliverable.** Build the shared Go image with API, initializer, and seeder commands. Add local Compose configuration for the API and MongoDB.
- **Practices.** Use the Go version from go.mod, persistent MongoDB storage, and injected credentials separated by role.
- **Checks.** Run the image with a supplied PORT. Check the API binds on the container network, authenticated reads work after initialization, and an API credential write attempt fails.

### F01-T10 Add the catalog feature integration suite

- **Depends on.** F01-T05 and F01-T09.
- **Deliverable.** Create the separate local integration target and implement the Catalog spec’s end-to-end scenarios.
- **Practices.** Run Go checks over HTTP against Compose and a disposable MongoDB database. Use the real initializer, seed, and read-only API role.
- **Checks.** Run the target from a clean database. Assert stable category pages, brand lookup, rerun and resume behavior, persisted counts, readiness on database failure, and bounded shutdown.

### F01-T11 Define the Railway services

- **Depends on.** F01-T08, F01-T09, and the agreed Railway access path.
- **Deliverable.** Define the API and private MongoDB with persistent storage in native .railway/railway.ts.
- **Practices.** Inject runtime credential references, configure the bounded readiness path, and keep one image and scoped one-off commands.
- **Checks.** Review a redacted `railway config plan` on the intended target. Check that MongoDB has no public endpoint, the volume is retained, readiness matches the runtime, and credentials are scoped.

### F01-T12 Release and smoke-check Catalog

- **Depends on.** F01-T10 and F01-T11.
- **Deliverable.** Release the verified image and run the catalog initializer and seed as one-off Go commands.
- **Practices.** Use the Railway release checks. Record the revision, environment, access path, and previous image rollback with the database volume retained.
- **Checks.** Through the agreed access path, verify readiness and brand-nivia with Nivia. After the planned restart, repeat the same brand read and record persistence.

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Feature spec.** [1.0.0](feature-spec.md#version-100)
- **Summary.** Listed tasks for catalog contracts, storage, fixtures, reads, service setup, integration, and the first Railway release.

### Version 2.0.0

- **Date.** 2026-12-06
- **Feature spec.** [2.0.0](feature-spec.md#version-200)
- **Summary.** Updated contract, resolver and verification tasks for category pages, brand lookup and the shared GraphQL runtime.

### Version 2.0.1

- **Date.** 2026-12-22
- **Feature spec.** [2.0.1](feature-spec.md#version-201)
- **Summary.** Recorded deployment of the implemented task scope in the shared release. [Railway release evidence](../../railway-release-evidence.md)

### Version 2.1.0

- **Date.** 2026-12-23
- **Feature spec.** [2.1.0](feature-spec.md#version-210)
- **Summary.** Adopted the reviewed store data for the fixed IDs and record counts. The Railway release still holds the earlier data. [Seed data](../../../fixtures/seed-data/README.md)
