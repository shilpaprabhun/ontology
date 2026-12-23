---
name: "Shopping cart"
written: "2026-12-05"
last_updated: "2026-12-23"
version: "2.1.0"
status: Deployed
validation:
  status: validated
  date: "2026-12-23"
---

# 04 · Quote a cart at current prices

## Outcome and owner

Shopping cart owns Cart and CartLine. A caller can retrieve a shopper’s current selections and their estimated total using current list prices.

## Scope and dependencies

- **Contract and API.** Add `Query.cart` to the GraphQL schema and the Go service. Read the Cart by `customerId`. Fetch the cart’s prices in one batch by SKU and return the projected lines with `listPrice` and the derived `estimatedTotal`.
- **Database and ingestion.** Initialize Carts with unique `customerId` and embedded lines keyed within the cart by SKU. Store selections and quantities. Validate customer, product, and price references, unique SKUs per cart, positive quantities, and a single currency. Seed 27 carts, including 3 empty carts, after customers, products, and prices.
- **Deployment.** Run Carts initialization and the cart seed through the shared Go one-offs. Release the new read and smoke-check the demonstration cart’s INR 1,000.00 estimate.
- **Dependencies.** Pricing provides current prices and `Money`. Shopper profiles provides customer identities.

## Tasks

[Shopping cart implementation tasks](tasks.md)

## Acceptance cases

- Under CART-01 and MONEY-01, `customer-1001` has two units of `sku-nivia-storm-football-5` at a current list price of INR 500.00 and gets an INR 1,000.00 estimate. Updating that SKU’s price to INR 550.00 in a disposable fixture changes the estimate to INR 1,100.00 on the next read.
- A stored empty cart returns empty `lines` and an INR 0.00 estimate. A known customer without a cart returns null.
- A repeated SKU, a quantity of zero, a missing product or price, or lines priced in different currencies fail validation. A cart with multiple SKUs uses one batched price lookup.
- As an INV-01 check, reading a cart leaves stock quantities intact once Stock availability is available.

## Feature integration

Initialize and load the cart and its dependent fixtures into disposable MongoDB. Read the present, empty, and absent carts through the running API. With the fixture writer, change `sku-nivia-storm-football-5` from INR 500.00 to INR 550.00 and verify that the next quote changes from INR 1,000.00 to INR 1,100.00. Run the Stock availability cross-check when both features are available.

## Verification evidence

The hosted cart returned INR 1,000.00 and distinguished empty from absent carts. A local change to INR 550.00 made the quote INR 1,100.00. [Railway release evidence](../../railway-release-evidence.md)

## Decisions

Shopping cart derives the estimate on read using current prices from Pricing. An empty cart uses the shop currency. [Domain rules](../../../contracts/domain-model.md#business-rules) · [GraphQL read contract](../../../contracts/graphql-api.md)

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Summary.** Defined current-price cart quotes and acceptance for changed prices, empty carts, and missing carts.

### Version 2.0.0

- **Date.** 2026-12-06
- **Summary.** Revised the public contract and acceptance cases for cart quotes and empty versus absent carts.

### Version 2.0.1

- **Date.** 2026-12-22
- **Summary.** Recorded feature acceptance on the shared Railway release. [Railway release evidence](../../railway-release-evidence.md)

### Version 2.1.0

- **Date.** 2026-12-23
- **Summary.** Adopted the reviewed store data for the fixed IDs and record counts. The Railway release still holds the earlier data. [Seed data](../../../fixtures/seed-data/README.md)
