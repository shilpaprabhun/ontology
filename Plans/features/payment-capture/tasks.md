---
name: "Payment capture"
written: "2026-12-05"
last_updated: "2026-12-23"
version: "2.1.0"
status: Deployed
feature_spec_version: "2.1.0"
validation:
  status: validated
  date: "2026-12-23"
---

# Payment capture tasks

Parent [Payment capture feature spec](feature-spec.md). Use the [task issue template](../../../factory/work-item.md) when assigning a task. The feature owner records integrated acceptance in the spec.

### F07-T01 Define the payment read contract

- **Depends on.** F05-T01, F02-T01 (Money), and the agreed UTC timestamp format.
- **Deliverable.** Add the payment lookup operation with order ID, captured Money, and capture time.
- **Practices.** Reuse the shared schema and error response.
- **Checks.** Validate a full INR 900.00 capture example and the null field for an order without payment. Select capturedAmount with amount and currency and verify both values.

### F07-T02 Initialize the payments collection

- **Depends on.** F07-T01 and the Payments schema.
- **Deliverable.** Add the Payments document validator and unique orderId to the Go initializer.
- **Practices.** Use repeatable initialization. Validate the shape in MongoDB and leave order-dependent validation to Go.
- **Checks.** Run the initializer twice in a disposable database. Verify a duplicate capture for the same order and a missing timestamp fail.

### F07-T03 Implement capture validation

- **Depends on.** F05-T03, MONEY-01, and PAY-01.
- **Deliverable.** Validate capture amount, currency, and time against the referenced order.
- **Practices.** Reuse the historical order total and the shared exact Money operations. Compare timestamps as instants.
- **Checks.** Unit-test INR 900.00 at placement and after placement. Reject INR 899.99, USD 900.00, and a timestamp one second before placement.

### F07-T04 Generate and load payments

- **Depends on.** F07-T02, F07-T03, and F05-T04.
- **Deliverable.** Seed 59 payments after orders, leaving 4 awaiting payment.
- **Practices.** Derive capture records from their order fixtures and validate before writing. Upsert deterministically by order ID.
- **Checks.** Unit-test deterministic counts and rejection of an unknown order reference. Resume a partial component run and compare all 59 captures with a clean load.

### F07-T05 Serve captured payments

- **Depends on.** F07-T01 and F07-T02.
- **Deliverable.** Read a capture by order ID and return the contracted fields.
- **Practices.** Use the unique key and bounded request context. Use the shared error mapper.
- **Checks.** Query the GraphQL handler with an INR 900.00 capture, known unpaid order and unknown order both yielding a null payment, and an injected store error.

### F07-T06 Add Payment capture integration cases

- **Depends on.** F01-T10, F05-T05, F07-T04 and F07-T05.
- **Deliverable.** Extend the shared local suite with real Orders and Payments fixtures.
- **Practices.** Compare the order and capture through HTTP to independently specified historical values.
- **Checks.** Verify order-1050 and its capture are INR 900.00, a known unpaid order has no payment, and the same results hold after reseeding.

### F07-T07 Release and smoke-check Payment capture

- **Depends on.** F01-T12, F07-T06.
- **Deliverable.** Run Payments initialization and seed on Railway and release the capture read.
- **Practices.** Use scoped one-off credentials and the shared release procedure.
- **Checks.** Read the INR 900.00 capture for order-1050 and a null payment for a known unpaid order. Record the revision and rollback path.

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Feature spec.** [1.0.0](feature-spec.md#version-100)
- **Summary.** Listed tasks for the payment contract, storage, capture validation, fixtures, payment reads, integration, and release.

### Version 2.0.0

- **Date.** 2026-12-06
- **Feature spec.** [2.0.0](feature-spec.md#version-200)
- **Summary.** Updated contract, resolver and verification tasks for payment lookup and absent captures.

### Version 2.0.1

- **Date.** 2026-12-22
- **Feature spec.** [2.0.1](feature-spec.md#version-201)
- **Summary.** Recorded deployment of the implemented task scope in the shared release. [Railway release evidence](../../railway-release-evidence.md)

### Version 2.1.0

- **Date.** 2026-12-23
- **Feature spec.** [2.1.0](feature-spec.md#version-210)
- **Summary.** Adopted the reviewed store data for the fixed IDs and record counts. The Railway release still holds the earlier data. [Seed data](../../../fixtures/seed-data/README.md)
