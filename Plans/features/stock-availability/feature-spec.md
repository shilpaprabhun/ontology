---
name: "Stock availability"
written: "2026-12-05"
last_updated: "2026-12-23"
version: "2.1.0"
status: Deployed
validation:
  status: validated
  date: "2026-12-23"
---

# 06 · Read available stock for a SKU

## Outcome and owner

Stock availability owns StockItem. A caller can see the available quantity for a product at the shop’s stock location, including when the product is sold out.

## Scope and dependencies

- **Contract and API.** Add `Query.stock` to the GraphQL schema and the Go service. Read Stock by SKU and project `productId` and `availableQuantity`.
- **Database and ingestion.** Initialize Stock with unique `productId` and nonnegative integer `availableQuantity`. Seed one record for each of the 114 catalog products, including a sold-out SKU. Verify reference integrity and one-to-one coverage.
- **Deployment.** Run Stock initialization and seed through the shared Go one-offs. Release the new read and smoke-check the sold-out SKU with `availableQuantity` equal to `0`.
- **Dependencies.** Product catalog supplies catalog SKUs and the shared runtime. Shopping cart supplies the cart for the cross-context check.

## Tasks

[Stock availability implementation tasks](tasks.md)

## Acceptance cases

- Under INV-01, fixed SKU `sku-samsung-crystal-4k-55` returns quantity `7`, and `sku-google-pixel-8a-128gb` returns quantity `0`. An unknown SKU returns null.
- A negative or fractional stock quantity, unknown product reference, or product with a missing stock record fails seed validation. MongoDB rejects a second record for the same SKU.
- With Shopping cart available, read a cart containing two units of `sku-samsung-crystal-4k-55` between two stock reads. Both stock reads return `7`.

## Feature integration

Seed catalog and stock using the real commands. Check the seeded quantity `7`, sold-out quantity `0`, and unknown SKU response through the running API. Compare one-to-one SKU coverage after a second seed run. When Shopping cart is available, include the unchanged stock case across the two public reads.

## Verification evidence

The hosted sold-out SKU returned zero. The local cart comparison preserved the available quantity of seven. [Railway release evidence](../../railway-release-evidence.md)

## Decisions

The single stock record represents the shop’s available quantity per SKU. Cart selections leave availability unchanged under INV-01. [Domain rules](../../../contracts/domain-model.md#business-rules) · [Schema dictionary](../../../contracts/schemas.md)

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Summary.** Defined stock lookup and acceptance for positive, zero, and missing quantities.

### Version 2.0.0

- **Date.** 2026-12-06
- **Summary.** Revised the public contract and acceptance cases for stock and the distinction between zero quantity and an unknown SKU.

### Version 2.0.1

- **Date.** 2026-12-22
- **Summary.** Recorded feature acceptance on the shared Railway release. [Railway release evidence](../../railway-release-evidence.md)

### Version 2.1.0

- **Date.** 2026-12-23
- **Summary.** Adopted the reviewed store data for the fixed IDs and record counts. The Railway release still holds the earlier data. [Seed data](../../../fixtures/seed-data/README.md)
