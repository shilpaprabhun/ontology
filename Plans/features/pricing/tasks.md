---
name: "Pricing"
written: "2026-12-05"
last_updated: "2026-12-23"
version: "2.1.0"
status: Deployed
feature_spec_version: "2.1.0"
validation:
  status: validated
  date: "2026-12-23"
---

# Pricing tasks

Parent [Pricing feature spec](feature-spec.md). Use the [task issue template](../../../factory/work-item.md) when assigning a task. The feature owner records integrated acceptance in the spec.

### F02-T01 Define the priced product contracts

- **Depends on.** F01-T02 (catalog SDL and pagination).
- **Deliverable.** Add product detail and category product list to the GraphQL schema with reusable Money and required listPrice.
- **Practices.** Reuse catalog field definitions and shared pagination and error envelopes.
- **Checks.** Validate examples for a priced product, an empty category, and a missing resource. Validate query fixtures selecting both Money fields and a query selecting only the product name.

### F02-T02 Implement exact Money rules

- **Depends on.** MONEY-01 and the shared schema dictionary.
- **Deliverable.** Implement pure Go validation and arithmetic for exact money values and currency precision.
- **Practices.** Use an offline source of assigned ISO 4217 alphabetic codes and minor units. Keep arithmetic exact.
- **Checks.** Unit-test two times INR 450.00 equals INR 900.00, INR 0.00, missing or unassigned currency, excessive fractional precision, and a mixed-currency sum.

### F02-T03 Initialize the price collection

- **Depends on.** F02-T01 and the Prices schema.
- **Deliverable.** Add the Prices collection, its Money document validator, and a unique productId key to the Go initializer.
- **Practices.** Use existing repeatable initialization and bounded database calls. Reuse the catalog browse index.
- **Checks.** Run the component initializer twice. Confirm a duplicate SKU or a price missing currency is rejected.

### F02-T04 Generate and load product prices

- **Depends on.** F02-T02, F02-T03, and F01-T05.
- **Deliverable.** Seed exactly one current price for each catalog SKU and INR 500.00 for sku-nivia-storm-football-5.
- **Practices.** Validate Product references and complete coverage before writes. Upsert deterministically by SKU.
- **Checks.** Unit-test unknown, missing, or duplicate SKU coverage and invalid Money. Rerun a partial component load and confirm 114 stable prices.

### F02-T05 Serve priced product detail

- **Depends on.** F02-T01, F02-T02, and F02-T03.
- **Deliverable.** Implement the detail resolver and combine its catalog projection with the price by SKU.
- **Practices.** Project contracted fields, honor request deadlines, and use the shared error response.
- **Checks.** Query sku-nivia-storm-football-5 for its price and expect INR 500.00. Select only its name and expect zero price lookups. Check a missing product returns null and a failed selected-price lookup produces a field error.

### F02-T06 Serve priced category pages

- **Depends on.** F02-T01 through F02-T03 and F01-T03.
- **Deliverable.** Implement parent lookup, cursor-based SKU browsing, and one batch price lookup when listPrice is selected on a nonempty page.
- **Practices.** Use the compound sort and map prices by SKU. Verify the category before querying its products.
- **Checks.** Query the GraphQL handler with the empty and missing categories, invalid pagination, and two distinct pages. With listPrice selected, assert one price batch on a nonempty page and zero on an empty page. A name-only page makes zero price calls.

### F02-T07 Add Pricing feature integration cases

- **Depends on.** F01-T10, F02-T04 through F02-T06.
- **Deliverable.** Extend the shared local suite with the Pricing feature spec scenarios.
- **Practices.** Use real Catalog and Prices records, the Go initializer and seed commands, and GraphQL response assertions.
- **Checks.** On Compose, confirm detail/list price agreement, stable category pages, empty and missing parents, and the catalog compound query plan. Check counts after a seed rerun.

### F02-T08 Release and smoke-check Pricing

- **Depends on.** F01-T12, F02-T07.
- **Deliverable.** Run Prices initialization and seeding on Railway and release the priced reads.
- **Practices.** Use scoped one-off credentials and follow the feature release checks.
- **Checks.** Check the seeded INR 500.00 value in detail and category browsing. Record the revision, smoke result, and rollback path.

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Feature spec.** [1.0.0](feature-spec.md#version-100)
- **Summary.** Listed tasks for Money validation, price storage and fixtures, priced reads, integration, and release.

### Version 2.0.0

- **Date.** 2026-12-06
- **Feature spec.** [2.0.0](feature-spec.md#version-200)
- **Summary.** Updated contract, resolver and verification tasks for product and categoryProducts, including selected price batching.

### Version 2.0.1

- **Date.** 2026-12-22
- **Feature spec.** [2.0.1](feature-spec.md#version-201)
- **Summary.** Recorded deployment of the implemented task scope in the shared release. [Railway release evidence](../../railway-release-evidence.md)

### Version 2.1.0

- **Date.** 2026-12-23
- **Feature spec.** [2.1.0](feature-spec.md#version-210)
- **Summary.** Adopted the reviewed store data for the fixed IDs and record counts. The Railway release still holds the earlier data. [Seed data](../../../fixtures/seed-data/README.md)
