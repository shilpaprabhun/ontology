---
name: "Payment capture"
written: "2026-12-05"
last_updated: "2026-12-06"
version: "2.0.0"
status: Defined
validation:
  status: validated
  date: "2026-12-06"
---

# 07 · Read a captured payment

## Outcome and owner

Payment capture owns Payment. A caller can retrieve a successful capture tied to the order’s historical amount and currency.

## Scope and dependencies

- **Contract and API.** Add `Query.payment` to the GraphQL schema and the Go service. Read Payments by `orderId` and return the order ID, `capturedAmount`, and UTC `capturedAt`.
- **Database and ingestion.** Initialize Payments with unique `orderId` and the stored `Money` and timestamp shapes. Validate each order reference, the captured amount and currency against the order total, and the capture time against placement. Seed 2,400 payments after orders, leaving 600 orders awaiting payment.
- **Deployment.** Run Payments initialization and seed through the shared Go one-offs. Release the new read and smoke-check the INR 900.00 capture for the demonstration order.
- **Dependencies.** Ordering supplies order IDs, placement times, and totals derived from captured prices.

## Tasks

[Payment capture implementation tasks](tasks.md)

## Acceptance cases

- Under PAY-01 and MONEY-01, `order-demo` placed at `2026-12-04T09:30:00Z` for INR 900.00 and captured at that same time returns the INR 900.00 capture and exact timestamp. A later capture is also valid.
- An existing order awaiting payment returns null for the payment read. An unknown order also returns null.
- Reject capture at `2026-12-04T09:29:59Z`, a capture of INR 899.99, a capture of USD 900.00, and a payment referencing an unknown order. MongoDB rejects a second capture record for the same order.
- Seed readback finds 2,400 payments and 600 orders without a payment after a rerun.

## Feature integration

Initialize and seed Orders and Payments with their prerequisites. Read `order-demo` and its payment through the running API and compare the captured amount and currency to the fixed INR 900.00 historical total. Read a second existing order and verify the payment field returns null. Check seed readback counts and repeat the reads after reseeding.

## Verification evidence

Pending implementation. Record `make verify`, MongoDB initialization, key and seed rerun and resume checks, and the hosted capture and missing payment results. [Railway release checks](../../../factory/railway-release.md)

## Decisions

Payment represents one successful full capture. Use the historical order total to validate the capture. [Domain rules](../../../contracts/domain-model.md#business-rules) · [GraphQL read contract](../../../contracts/graphql-api.md)

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Summary.** Defined capture lookup and acceptance against the order’s historical amount, currency, and placement time.

### Version 2.0.0

- **Date.** 2026-12-06
- **Summary.** Revised the public contract and acceptance cases for payment lookup and absent captures.
