---
name: "Shipping"
written: "2026-12-05"
last_updated: "2026-12-23"
version: "2.1.0"
status: Deployed
feature_spec_version: "2.1.0"
validation:
  status: validated
  date: "2026-12-23"
---

# Shipping tasks

Parent [Shipping feature spec](feature-spec.md). Use the [task issue template](../../../factory/work-item.md) when assigning a task. The feature owner records integrated acceptance in the spec.

### F08-T01 Define the paginated shipment contract

- **Depends on.** F05-T01, F01-T02 (pagination), and the agreed timestamp format.
- **Deliverable.** Add the order shipments operation with shipment lines and optional deliveredAt.
- **Practices.** Document shipment ID ordering and require the parent Order to exist. Use reusable collection and error conventions.
- **Checks.** Validate examples for split shipments, a shipment with a selected null deliveredAt, an empty existing order, an unknown order, and invalid pagination.

### F08-T02 Initialize the shipments collection

- **Depends on.** F08-T01 and the Shipments schema.
- **Deliverable.** Add the validator and the unique compound orderId and shipmentId key to the Go initializer.
- **Practices.** Reuse the compound key for browsing within one order and keep cross-shipment checks in Go.
- **Checks.** Initialize twice in disposable MongoDB. Reject a duplicate pair and allow the same shipment ID for another order. Inspect the paginated query plan.

### F08-T03 Implement dispatch validation

- **Depends on.** F05-T02, F07-T02, and SHIP-01.
- **Deliverable.** Implement pure Go validation of payment and order references, shipment lines, cumulative dispatch, and delivery order.
- **Practices.** Sum quantities by SKU within one order and validate against ordered quantities across the complete shipment set.
- **Checks.** Unit-test two one-unit shipments against a two-unit order and reject a third unit. Also cover unpaid orders, foreign SKUs, duplicate SKUs, nonpositive quantities, and delivery before dispatch.

### F08-T04 Generate and load shipments

- **Depends on.** F08-T02, F08-T03, F05-T04, and F07-T04.
- **Deliverable.** Seed 61 dispatches, including 49 orders with one shipment and 6 with two. Leave 4 paid orders awaiting dispatch.
- **Practices.** Validate a complete order’s shipment set before writes. Upsert by compound key so retries converge without duplicating quantities.
- **Checks.** Unit-test deterministic counts and the paid-but-undispatched case. Resume an interrupted split-shipment load and confirm both shipments appear once.

### F08-T05 Serve shipment pages

- **Depends on.** F08-T01 and F08-T02, plus F05-T05.
- **Deliverable.** Check the parent order and paginate by shipment ID using the compound key.
- **Practices.** Bound request and database time, preserve optional delivery timestamps, and reuse pagination errors.
- **Checks.** Query the GraphQL handler with the two shipment pages at limit 1, the empty existing order, unknown order, null selected delivery timestamp, and malformed cursor.

### F08-T06 Add Shipping integration cases

- **Depends on.** F01-T10, F08-T04 and F08-T05.
- **Deliverable.** Extend the local suite with the Shipping feature spec scenarios.
- **Practices.** Use the actual initializer, loader, and read-only API. Verify complete pagination and paid/unshipped distinction.
- **Checks.** Check two one-unit pages for order-1050, an empty items list for a paid undispatched order, and null for an unknown order. Repeat after reseeding.

### F08-T07 Release and smoke-check Shipping

- **Depends on.** F01-T12, F08-T06, F05-T08, and F07-T07.
- **Deliverable.** Run the Shipments one-offs and release the verified image.
- **Practices.** Use scoped credentials and the Railway release procedure.
- **Checks.** Read both one-unit shipments for order-1050 and the empty result for a paid order awaiting dispatch. Record the revision and rollback path.

### F08-T08 Verify the full spike locally

- **Depends on.** F08-T06, F01-T10, F02-T07, F03-T05, F04-T06, F05-T07, F06-T05, and F07-T06.
- **Deliverable.** Run the complete local acceptance suite from a fresh database.
- **Practices.** Use the plan’s fixed dataset and keep the checks in the local integration target. Record the exact commands and results in the Shipping spec.
- **Checks.** Verify initialize and seed reruns, all eleven GraphQL reads, reference counts, stable pagination, and the shared example from INR 500.00 current price through two one-unit dispatches.

### F08-T09 Verify the full spike on Railway

- **Depends on.** F08-T07, F08-T08, F01-T12, F02-T08, F03-T06, F04-T07, F05-T08, F06-T06, and F07-T07.
- **Deliverable.** Record the hosted full-spike evidence for the combined release.
- **Practices.** Use the scoped credentials and Railway release checks. Record the deployed revision, the previous image rollback path, and synthetic dataset recovery steps.
- **Checks.** Verify the cross-feature values. Check seeded data after restart, observe configured idle and wake, and record cold-read latency and budget usage.

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Feature spec.** [1.0.0](feature-spec.md#version-100)
- **Summary.** Listed tasks for shipment contracts, storage, dispatch validation, fixtures, shipment reads, integration, and full-spike verification.

### Version 2.0.0

- **Date.** 2026-12-06
- **Feature spec.** [2.0.0](feature-spec.md#version-200)
- **Summary.** Updated contract, resolver and verification tasks for orderShipments, nullable delivery times and full-spike query coverage.

### Version 2.0.1

- **Date.** 2026-12-22
- **Feature spec.** [2.0.1](feature-spec.md#version-201)
- **Summary.** Recorded deployment of the implemented task scope in the shared release. [Railway release evidence](../../railway-release-evidence.md)

### Version 2.1.0

- **Date.** 2026-12-23
- **Feature spec.** [2.1.0](feature-spec.md#version-210)
- **Summary.** Adopted the reviewed store data for the fixed IDs and record counts. The Railway release still holds the earlier data. [Seed data](../../../fixtures/seed-data/README.md)
