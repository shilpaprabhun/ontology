---
name: "Pricing"
written: "2026-12-05"
last_updated: "2026-12-23"
version: "2.1.0"
status: Deployed
validation:
  status: validated
  date: "2026-12-23"
---

# 02 · Read products with current prices

## Outcome and owner

Pricing owns ProductPrice. A caller can look up a SKU or browse a category and see each product’s current list price alongside its catalog fields.

## Scope and dependencies

- **Contract and API.** Add `Query.product` and `Query.categoryProducts` to the GraphQL schema and the Go service. Detail looks up the SKU. Browsing checks the category exists and queries Products by `(categoryId, productId)` in SKU order. Read catalog fields from Product catalog and batch Prices lookups for page SKUs when listPrice is selected. Return the product description, brand ID, brand name, and `listPrice` defined by the contracts.
- **Database and ingestion.** Initialize Prices with unique `productId` and the stored `Money` shape. Add exact decimal arithmetic and validation for assigned ISO 4217 alphabetic codes and currency-specific fractional precision. Seed one price per existing product, for 114 price records. Check SKU references and one-to-one coverage before accepting the full dataset.
- **Deployment.** Apply Prices initialization and the repeatable price seed through the shared Go one-offs. Release through the shared image and smoke-check the seeded demo SKU’s INR 500.00 price and the category page that contains it.
- **Dependencies.** Product catalog supplies the catalog data, indexed browse path, pagination decisions, and runtime.

## Tasks

[Pricing implementation tasks](tasks.md)

## Acceptance cases

- `sku-nivia-storm-football-5` returns its selected catalog fields and `listPrice` equal to `{"amount":"500.00","currency":"INR"}`. A missing SKU returns null.
- For a fixed category with SKUs `sku-a`, `sku-b`, and `sku-c`, `limit: 2` returns the first two in SKU order and the cursor returns only `sku-c`. Each item includes its own price. A request for an existing empty category returns a page with empty `items`. An unknown category returns null.
- A nonempty page uses one batch when listPrice is selected and zero price lookups when only names are selected, and the real MongoDB browse uses the compound catalog index.
- Under MONEY-01, a missing currency, unassigned `ZZZ`, or an INR amount `500.001` fails validation. An unknown priced SKU or a catalog SKU with no price fails seed validation. A second document for the same SKU fails the unique key check.

## Feature integration

Initialize and seed Catalog and Pricing in disposable MongoDB. Through the running API, compare `sku-nivia-storm-football-5` in detail and in a category page at INR 500.00. Follow a second page to verify stable, nonoverlapping SKU order. Exercise the distinct empty-category and missing-category responses and confirm the price count and catalog query plan.

## Verification evidence

The hosted product and category page both returned INR 500.00 for the demo SKU. Local checks verified price batching and the browse index. [Railway release evidence](../../railway-release-evidence.md)

## Decisions

Use the shared `Money` definition and make the ISO 4217 code and precision data available to offline verification. Product catalog owns catalog fields and the category query index. [Schema dictionary](../../../contracts/schemas.md#shared-types) · [Domain rules](../../../contracts/domain-model.md#business-rules) · [GraphQL read contract](../../../contracts/graphql-api.md)

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Summary.** Defined current-price reads, including priced category pages, and their integration cases.

### Version 2.0.0

- **Date.** 2026-12-06
- **Summary.** Revised the public contract and acceptance cases for product and categoryProducts, including selected price batching.

### Version 2.0.1

- **Date.** 2026-12-22
- **Summary.** Recorded feature acceptance on the shared Railway release. [Railway release evidence](../../railway-release-evidence.md)

### Version 2.1.0

- **Date.** 2026-12-23
- **Summary.** Adopted the reviewed store data for the fixed IDs and record counts. The Railway release still holds the earlier data. [Seed data](../../../fixtures/seed-data/README.md)
