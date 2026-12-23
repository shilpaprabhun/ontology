---
name: "Product catalog"
written: "2026-12-05"
last_updated: "2026-12-23"
version: "2.1.0"
status: Deployed
validation:
  status: validated
  date: "2026-12-23"
---

# 01 · Browse categories and read brands

## Outcome and owner

Product catalog owns Category, Brand, and Product. A caller can browse seeded categories and look up a brand in a running service. The same release loads valid product records for the priced product reads.

## Scope and dependencies

- **Contract and API.** Start the shared SDL and gqlgen API with `Query.categories` and `Query.brand`. Categories sort by `categoryId`. Brand detail reads by `brandId`. Project the contract fields and agree the shared error shape, category pagination defaults and limits, and cursor behavior.
- **Database and ingestion.** Initialize Categories, Brands, and Products with unique `categoryId`, `brandId`, and `productId` keys. Add the Products index on `(categoryId, productId)` for Pricing. Seed 20 categories, 82 brands, and 114 products. Load categories and brands before products, including a category with no products. Validate product category and brand references, nonblank descriptions, and the copied `brandName` against its owning Brand.
- **Runtime and deployment.** Establish the single Go module, offline verification, shared image, local Docker Compose services, and `.railway/railway.ts`. Use the implementation plan’s private persistent MongoDB, scoped initialization and seed credentials, and read-only API role. The API binds to `PORT`, checks readiness with a bounded database call, drains on SIGTERM, and emits operation name, status, duration, and request ID in logs. Run the catalog initialization and seed as one-off Go commands, then smoke-check health and the seeded brand read. Record the agreed API access path before enabling a public address.
- **Dependencies.** Use the existing factory scaffold. Pricing exposes the two product reads with prices.

## Tasks

[Product catalog implementation tasks](tasks.md)

## Acceptance cases

- A fixed category fixture with IDs `cat-a`, `cat-b`, and `cat-c`, inserted out of order, returns `cat-a` and `cat-b` for `limit: 2`, then only `cat-c` using `nextCursor`. A malformed cursor produces a `BAD_USER_INPUT` field error.
- A seeded brand `brand-nivia` named `Nivia` returns that ID and name. An unknown brand returns null.
- Under CAT-01, a product with a blank description, unknown brand, or copied `brandName` different from the referenced brand fails validation before loading. A product with an unknown category fails reference validation.
- MongoDB rejects a duplicate product business key. After initialization and seed reruns, read back 20 categories, 82 brands, and 114 products with valid references.
- With a supplied `PORT`, the container becomes ready when MongoDB can serve reads and shuts down within its configured drain window. A brand lookup failure beside a successful categories read returns a null brand, an error at its field path, and the category page. Invalid documents and over-budget operations fail before either resolver reads the store. Logs contain operation name, status, duration and request ID and omit credentials and payloads.

## Feature integration

Use the real initializer and loader against disposable MongoDB. Launch the Go image with a supplied port and read-only credentials. Check category pagination and brand lookup over HTTP, then rerun initialization and seed and compare the responses and collection counts. Stop MongoDB to exercise the documented GraphQL field error and readiness behavior. Verify SIGTERM drain separately from the Railway release.

## Verification evidence

Hosted category pagination and the Demo Brand lookup passed. Local checks also verified MongoDB readiness loss and recovery. [Railway release evidence](../../railway-release-evidence.md)

## Decisions

Use the Go version in go.mod. Confirm shared pagination and query limits, readiness path and timeouts, and Railway access before implementing the affected behavior. Apply CAT-01 and the existing ownership and storage decisions. [Domain rules](../../../contracts/domain-model.md#business-rules) · [Schema dictionary](../../../contracts/schemas.md) · [Implementation plan](../../implementation-plan.md)

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Summary.** Defined category browsing, brand lookup, catalog fixtures, and acceptance for the shared runtime.

### Version 2.0.0

- **Date.** 2026-12-06
- **Summary.** Revised the public contract and acceptance cases for category pages, brand lookup and the shared GraphQL runtime.

### Version 2.0.1

- **Date.** 2026-12-22
- **Summary.** Recorded feature acceptance on the shared Railway release. [Railway release evidence](../../railway-release-evidence.md)

### Version 2.1.0

- **Date.** 2026-12-23
- **Summary.** Adopted the reviewed store data for the fixed IDs and record counts. The Railway release still holds the earlier data. [Seed data](../../../fixtures/seed-data/README.md)
