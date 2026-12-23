---
name: "Shipping"
written: "2026-12-05"
last_updated: "2026-12-23"
version: "2.1.0"
status: Deployed
validation:
  status: validated
  date: "2026-12-23"
---

# 08 · Read an order’s dispatches

## Outcome and owner

Shipping owns Shipment and ShipmentLine. A caller can browse an order’s dispatches, including an order dispatched in multiple shipments.

## Scope and dependencies

- **Contract and API.** Add `Query.orderShipments` to the GraphQL schema and the Go service. Verify the parent Order exists, query Shipments by `orderId`, and paginate by `shipmentId`. Return each shipment’s lines, `dispatchedAt`, and `deliveredAt` when known.
- **Database and ingestion.** Initialize Shipments with the unique `(orderId, shipmentId)` key and embedded lines identified within each shipment by SKU. Validate a captured payment, that each SKU identifies a line on the same order, positive quantities, uniqueness within the shipment, cumulative dispatched quantity, and delivery time. Seed 61 shipments after orders and payments, with 49 orders dispatched once, 6 twice, and 4 paid orders awaiting dispatch.
- **Deployment.** Run Shipments initialization and seed through the shared Go one-offs. Release the new read and smoke-check both dispatches for the demo order. When all features have landed, run local and hosted full-spike sign-off against the combined release.
- **Dependencies.** Ordering supplies order lines and Payment capture supplies captures. Full-spike sign-off requires all eight features.

## Tasks

[Shipping implementation tasks](tasks.md)

## Acceptance cases

- Under SHIP-01, the paid `order-1050` has `shipment-a` and `shipment-b`, each dispatching one unit of `sku-nivia-storm-football-5`. The first leaves one unit outstanding and the second completes dispatch. A read with `limit: 1` returns `shipment-a`, followed by `shipment-b` alone when using `nextCursor`. A fixed single-shipment order returns one shipment. The MongoDB query plan uses the compound key.
- A known order awaiting dispatch returns a page with empty `items`. An unknown order returns null. A selected `deliveredAt` is null when the time is unknown.
- Reject a third dispatched unit against the two-unit line, dispatch for an unpaid order, a SKU absent from the order, a repeated SKU inside one shipment, a nonpositive quantity, and a delivery timestamp earlier than dispatch. MongoDB rejects a duplicate shipment ID within an order and allows the same shipment ID under another order.
- From a clean database, verify the [full-spike sign-off](../README.md#full-spike-sign-off), including the fixed demo shopper and the hosted restart and wake checks.

## Feature integration

Seed the shipped, paid awaiting dispatch, and missing-order cases with the other dependencies in disposable MongoDB. Use the running API to page the two `order-1050` dispatches, check both one-unit quantities and optional delivery times, and assert the empty page and null field respectively. Reseed and repeat the reads. Run the full-spike acceptance after all eight features are integrated.

## Verification evidence

Hosted reads returned the two individual one-unit shipments, an empty page for a paid order awaiting dispatch, and null for a missing parent. [Railway release evidence](../../railway-release-evidence.md)

## Decisions

Calculate dispatch progress from the ordered and dispatched quantities for validation. The shipment response exposes the shipment records defined in the read contract. [Domain rules](../../../contracts/domain-model.md#business-rules) · [GraphQL read contract](../../../contracts/graphql-api.md)

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Summary.** Defined order shipments, pagination, cumulative dispatch validation, and full-spike sign-off.

### Version 2.0.0

- **Date.** 2026-12-06
- **Summary.** Revised the public contract and acceptance cases for orderShipments, nullable delivery times and full-spike query coverage.

### Version 2.0.1

- **Date.** 2026-12-22
- **Summary.** Recorded feature acceptance on the shared Railway release. [Railway release evidence](../../railway-release-evidence.md)

### Version 2.1.0

- **Date.** 2026-12-23
- **Summary.** Adopted the reviewed store data for the fixed IDs and record counts. The Railway release still holds the earlier data. [Seed data](../../../fixtures/seed-data/README.md)
