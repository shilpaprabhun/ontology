---
name: "Shopping cart"
written: "2026-12-05"
last_updated: "2026-12-23"
version: "2.1.0"
status: Deployed
feature_spec_version: "2.1.0"
validation:
  status: validated
  date: "2026-12-23"
---

# Shopping cart tasks

Parent [Shopping cart feature spec](feature-spec.md). Use the [task issue template](../../../factory/work-item.md) when assigning a task. The feature owner records integrated acceptance in the spec.

### F04-T01 Define the cart quote contract

- **Depends on.** F02-T01 (Money) and F01-T02 (shared SDL).
- **Deliverable.** Add the cart read response with lines, current list price, and estimated total.
- **Practices.** Distinguish stored selections from derived or supplied-on-read fields. Reuse Money and the shared error model.
- **Checks.** Validate examples for two units totaling INR 1,000.00, the empty cart at INR 0.00, and the absent cart as null.

### F04-T02 Initialize the cart collection

- **Depends on.** F04-T01 and the Carts schema.
- **Deliverable.** Add a unique customerId key and an embedded-line document validator.
- **Practices.** Store selections and quantities. Keep cross-record and per-cart SKU validation in Go.
- **Checks.** Run initialization twice in disposable MongoDB. Verify an empty line array is valid, a duplicate customer key fails, and a malformed line fails.

### F04-T03 Implement cart validation and arithmetic

- **Depends on.** F02-T02 and CART-01.
- **Deliverable.** Implement pure Go validation and quote arithmetic for quantities, per-cart SKU uniqueness, and current prices.
- **Practices.** Use exact shared Money operations and the shop currency for zero. Treat a missing price as a failed quote under the agreed error contract.
- **Checks.** Unit-test two units at INR 500.00, an empty cart, duplicate SKU, zero or negative quantity, missing price, and mixed currencies.

### F04-T04 Generate and load carts

- **Depends on.** F04-T02, F04-T03, F03-T03, and F02-T04.
- **Deliverable.** Seed 27 carts, including 3 empty carts and the two-unit demo cart.
- **Practices.** Validate referenced customers, products, and prices before writes. Upsert deterministically by customer ID.
- **Checks.** Unit-test missing customer or product references, fixture counts, and the seeded demo selections. Resume a partial load and verify the same record set.

### F04-T05 Serve the cart quote

- **Depends on.** F04-T01 through F04-T03.
- **Deliverable.** Look up the cart, batch prices by SKU, and return the Go-computed total.
- **Practices.** Use a bounded request context, one batch for a nonempty cart, and the shared GraphQL field errors.
- **Checks.** Query the GraphQL handler with empty and absent carts, a multi-SKU cart with one price query, and injected failures from cart or price lookup.

### F04-T06 Add Shopping cart integration cases

- **Depends on.** F01-T10, F04-T04 and F04-T05.
- **Deliverable.** Extend the shared local suite with the Shopping cart feature spec scenarios.
- **Practices.** Use the actual loader and read-only API. Change price through the fixture writer in a disposable database.
- **Checks.** Verify the quote changes from INR 1,000.00 to INR 1,100.00 on reread, with distinct empty and absent cart responses. Record repeatable seed evidence.

### F04-T07 Release and smoke-check Shopping cart

- **Depends on.** F01-T12, F04-T06.
- **Deliverable.** Initialize and seed Carts on Railway, then release the cart read.
- **Practices.** Use scoped one-off credentials and the shared release procedure.
- **Checks.** Check customer-1001 returns two units at INR 500.00 and totals INR 1,000.00. Record the revision and rollback path.

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Feature spec.** [1.0.0](feature-spec.md#version-100)
- **Summary.** Listed tasks for the cart contract, storage, arithmetic, fixtures, quote handler, integration, and release.

### Version 2.0.0

- **Date.** 2026-12-06
- **Feature spec.** [2.0.0](feature-spec.md#version-200)
- **Summary.** Updated contract, resolver and verification tasks for cart quotes and empty versus absent carts.

### Version 2.0.1

- **Date.** 2026-12-22
- **Feature spec.** [2.0.1](feature-spec.md#version-201)
- **Summary.** Recorded deployment of the implemented task scope in the shared release. [Railway release evidence](../../railway-release-evidence.md)

### Version 2.1.0

- **Date.** 2026-12-23
- **Feature spec.** [2.1.0](feature-spec.md#version-210)
- **Summary.** Adopted the reviewed store data for the fixed IDs and record counts. The Railway release still holds the earlier data. [Seed data](../../../fixtures/seed-data/README.md)
