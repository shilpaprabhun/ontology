---
name: "Ordering"
written: "2026-12-05"
last_updated: "2026-12-23"
version: "2.1.0"
status: Deployed
validation:
  status: validated
  date: "2026-12-23"
---

# 05 · Read orders at captured prices

## Outcome and owner

Ordering owns Order and OrderLine. A caller can retrieve an order or browse a shopper’s order history with totals derived from the unit prices captured at placement.

## Scope and dependencies

- **Contract and API.** Add `Query.order` and `Query.customerOrders` to the GraphQL schema and the Go service. Read detail by `orderId`. For history, check the parent Customer and query Orders using `(customerId, placedAt desc, orderId desc)`. Return captured lines and derive `total` with the exact `Money` arithmetic.
- **Database and ingestion.** Initialize Orders with unique `orderId`, the history index, UTC timestamps, and one or more embedded lines identified within each order by SKU. Validate referenced customers and products, positive quantities, unique SKUs, and a single currency. Seed 63 orders with 112 lines after customers and products. Preserve the demo order’s INR 450.00 captured price in the seeded record.
- **Deployment.** Run Orders initialization and seed through the shared Go one-offs. Release the new reads and smoke-check the demonstration order’s INR 900.00 total and its presence in the shopper’s history.
- **Dependencies.** Pricing provides the `Money` rules and current-price comparison. Shopper profiles supplies customers. Shopping cart provides the matching quote for the cross-context demonstration.

## Tasks

[Ordering implementation tasks](tasks.md)

## Acceptance cases

- Under ORD-01 and MONEY-01, `order-1050` returns two units of `sku-nivia-storm-football-5` at captured INR 450.00 and total INR 900.00 while the current price is INR 500.00. After a later price or cart edit in a disposable fixture, the captured order lines and total have the same values. An unknown order returns null.
- For a customer with `order-1038` and `order-1039` at `2026-11-21T09:00:00Z` and `order-1037` at `2026-11-21T08:30:00Z`, `limit: 2` returns `order-1039` then `order-1038`. The cursor returns `order-1037` first. Check the history index with MongoDB’s query plan.
- A known customer with no orders returns a page with empty `items`. An unknown customer returns null. A malformed cursor produces a `BAD_USER_INPUT` field error.
- A record with no lines, a nonpositive quantity, a duplicate SKU, or mixed currencies fails validation. MongoDB rejects a duplicate order ID.

## Feature integration

Initialize and seed Customers, Catalog, Pricing, and Orders in disposable MongoDB. Verify order detail and the timestamp-tie history pages through the running API. Change the current SKU price with the fixture writer, then read the historical order again and expect the same INR 900.00 total. Include the cart quote comparison when Shopping cart is available.

## Verification evidence

Hosted order detail returned INR 900.00 and history pagination handled tied timestamps. A local price change preserved the historical amount. [Railway release evidence](../../railway-release-evidence.md)

## Decisions

Ordering owns the historical unit price and derives merchandise totals from it. The spike exposes order reads and represents placement in seed data. [Domain rules](../../../contracts/domain-model.md#business-rules) · [GraphQL read contract](../../../contracts/graphql-api.md)

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Summary.** Defined order detail and history with captured prices and stable pagination when timestamps tie.

### Version 2.0.0

- **Date.** 2026-12-06
- **Summary.** Revised the public contract and acceptance cases for order detail, customerOrders and stable history cursors.

### Version 2.0.1

- **Date.** 2026-12-22
- **Summary.** Recorded feature acceptance on the shared Railway release. [Railway release evidence](../../railway-release-evidence.md)

### Version 2.1.0

- **Date.** 2026-12-23
- **Summary.** Adopted the reviewed store data for the fixed IDs and record counts. The Railway release still holds the earlier data. [Seed data](../../../fixtures/seed-data/README.md)
