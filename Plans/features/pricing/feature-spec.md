---
name: "Pricing"
written: "2026-12-05"
last_updated: "2026-12-05"
version: "1.0.0"
status: Defined
validation:
  status: validated
  date: "2026-12-05"
---

# 02 · Read products with current prices

## Outcome and owner

Pricing owns ProductPrice. A caller can look up a SKU or browse a category and see each product’s current list price alongside its catalog fields.

## Scope and dependencies

- **Contract and API.** Add `GET /products/{productId}` and `GET /categories/{categoryId}/products` to OpenAPI and the Go service. Detail looks up the SKU. Browsing checks the category exists and queries Products by `(categoryId, productId)` in SKU order. Read catalog fields from Product catalog and batch Prices lookups for page SKUs. Return the product description, brand ID, brand name, and `listPrice` defined by the contracts.
- **Database and ingestion.** Initialize Prices with unique `productId` and the stored `Money` shape. Add exact decimal arithmetic and validation for assigned ISO 4217 alphabetic codes and currency-specific fractional precision. Seed one price per existing product, for 500 price records. Check SKU references and one-to-one coverage before accepting the full dataset.
- **Deployment.** Apply Prices initialization and the repeatable price seed through the shared Go one-offs. Release through the shared image and smoke-check the seeded demo SKU’s INR 500.00 price and the category page that contains it.
- **Dependencies.** Product catalog supplies the catalog data, indexed browse path, pagination decisions, and runtime.

## Tasks

[Pricing implementation tasks](tasks.md)

## Acceptance cases

- `sku-demo` returns `200`, its seeded catalog fields, and `listPrice` equal to `{"amount":"500.00","currency":"INR"}`. A missing SKU returns `404`.
- For a fixed category with SKUs `sku-a`, `sku-b`, and `sku-c`, `limit=2` returns the first two in SKU order and the cursor returns only `sku-c`. Each item includes its own price. A request for an existing empty category returns `200` with empty `items`. An unknown category returns `404`.
- The list uses a single batched price lookup per nonempty page, and the real MongoDB browse uses the compound catalog index.
- Under MONEY-01, a missing currency, unassigned `ZZZ`, or an INR amount `500.001` fails validation. An unknown priced SKU or a catalog SKU with no price fails seed validation. A second document for the same SKU fails the unique key check.

## Feature integration

Initialize and seed Catalog and Pricing in disposable MongoDB. Through the running API, compare `sku-demo` in detail and in a category page at INR 500.00. Follow a second page to verify stable, nonoverlapping SKU order. Exercise the distinct empty-category and missing-category responses and confirm the price count and catalog query plan.

## Verification evidence

Pending implementation. Record `make verify`, OpenAPI checks, the MongoDB query plan and key check, initialization and seed rerun and resume, and the hosted demo SKU and category page results. [Railway release checks](../../../factory/railway-release.md)

## Decisions

Use the shared `Money` definition and make the ISO 4217 code and precision data available to offline verification. Product catalog owns catalog fields and the category query index. [Schema dictionary](../../../contracts/schemas.md#shared-types) · [Domain rules](../../../contracts/domain-model.md#business-rules) · [HTTP read contract](../../../contracts/http-api.md)

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Summary.** Defined current-price reads, including priced category pages, and their integration cases.
