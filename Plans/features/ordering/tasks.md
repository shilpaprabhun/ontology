---
name: "Ordering"
written: "2026-12-05"
last_updated: "2026-12-23"
version: "2.1.0"
status: Deployed
feature_spec_version: "2.1.0"
validation:
  status: validated
  date: "2026-12-23"
---

# Ordering tasks

Parent [Ordering feature spec](feature-spec.md). Use the [task issue template](../../../factory/work-item.md) when assigning a task. The feature owner records integrated acceptance in the spec.

### F05-T01 Define order detail and history contracts

- **Depends on.** F02-T01 (Money), F03-T01 (shopper identity), and F01-T02 (shared SDL).
- **Deliverable.** Add order detail and history operations with captured line Money and calculated totals.
- **Practices.** Specify the history cursor over descending timestamp and order ID. Use the agreed UTC timestamp representation.
- **Checks.** Validate examples for historical prices, a final history page, a known shopper without orders, a missing resource, and malformed pagination.

### F05-T02 Initialize the orders collection and history index

- **Depends on.** F05-T01 and the Orders schema.
- **Deliverable.** Add the document validator, unique orderId, and history index on customerId, descending placedAt, and descending orderId.
- **Practices.** Use the shared repeatable initializer. Keep captured prices in embedded order lines.
- **Checks.** Run initialization twice in disposable MongoDB. Verify a duplicate key and malformed order fail and inspect the history query plan.

### F05-T03 Implement captured order validation and totals

- **Depends on.** F02-T02 and ORD-01.
- **Deliverable.** Implement pure Go validation and totals for captured order lines.
- **Practices.** Use exact Money arithmetic on stored unit prices with one currency. Keep the computation independent of cart and price lookups.
- **Checks.** Unit-test two units at INR 450.00 for INR 900.00, no lines, zero and negative quantity, duplicate SKUs, and mixed currencies.

### F05-T04 Generate and load orders

- **Depends on.** F05-T02, F05-T03, F03-T03, and F01-T05.
- **Deliverable.** Seed 63 orders with 112 lines, including the INR 450.00 captured demo price and fixtures with tied timestamps.
- **Practices.** Use stable IDs and fixed UTC timestamps. Check product and customer references before writing and upsert by order ID.
- **Checks.** Unit-test missing product and customer references and repeatable generation. Resume a partial load and compare the order counts and captured demo price.

### F05-T05 Serve captured order detail

- **Depends on.** F05-T01 through F05-T03.
- **Deliverable.** Read a single order by key and return its captured lines and calculated total.
- **Practices.** Propagate deadlines and use the shared error model. Reuse order arithmetic from the domain code.
- **Checks.** Query the GraphQL handler with order-1050 at INR 900.00, unknown order as null, and a failed store lookup.

### F05-T06 Serve shopper order history

- **Depends on.** F05-T01 through F05-T03 and F03-T04.
- **Deliverable.** Check the parent customer and paginate orders newest first using the history index.
- **Practices.** Use both sort keys in cursor comparisons. Reuse the order projections and calculation from detail.
- **Checks.** Query the GraphQL handler with equal timestamps across a page boundary, empty history for an existing customer, missing customer, and malformed cursor.

### F05-T07 Add Ordering integration cases

- **Depends on.** F01-T10, F02-T04, and F05-T04 through F05-T06.
- **Deliverable.** Extend the shared local suite with the Ordering feature spec scenarios.
- **Practices.** Use real MongoDB and the running API. Mutate current pricing through the fixture writer and use fixed independent expectations.
- **Checks.** Check order detail still totals INR 900.00 after the price change. Assert order-1039 and order-1038 precede order-1037 on the next page, and confirm the history query plan.

### F05-T08 Release and smoke-check Ordering

- **Depends on.** F01-T12, F05-T07.
- **Deliverable.** Initialize and seed Orders on Railway and release the detail and history reads.
- **Practices.** Use scoped one-off credentials and the shared release procedure.
- **Checks.** Verify order-1050 shows INR 900.00 and appears in customer-1001 history. Record the revision and rollback path.

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Feature spec.** [1.0.0](feature-spec.md#version-100)
- **Summary.** Listed tasks for order contracts, storage and indexing, historical totals, fixtures, reads, integration, and release.

### Version 2.0.0

- **Date.** 2026-12-06
- **Feature spec.** [2.0.0](feature-spec.md#version-200)
- **Summary.** Updated contract, resolver and verification tasks for order detail, customerOrders and stable history cursors.

### Version 2.0.1

- **Date.** 2026-12-22
- **Feature spec.** [2.0.1](feature-spec.md#version-201)
- **Summary.** Recorded deployment of the implemented task scope in the shared release. [Railway release evidence](../../railway-release-evidence.md)

### Version 2.1.0

- **Date.** 2026-12-23
- **Feature spec.** [2.1.0](feature-spec.md#version-210)
- **Summary.** Adopted the reviewed store data for the fixed IDs and record counts. The Railway release still holds the earlier data. [Seed data](../../../fixtures/seed-data/README.md)
