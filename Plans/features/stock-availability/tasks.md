---
name: "Stock availability"
written: "2026-12-05"
last_updated: "2026-12-05"
version: "1.0.0"
status: Defined
feature_spec_version: "1.0.0"
validation:
  status: validated
  date: "2026-12-05"
---

# Stock availability tasks

Parent [Stock availability feature spec](feature-spec.md). Use the [task issue template](../../../factory/work-item.md) when assigning a task. The feature owner records integrated acceptance in the spec.

### F06-T01 Define the stock read contract

- **Depends on.** Product catalog’s shared OpenAPI and INV-01.
- **Deliverable.** Add the stock lookup operation with the SKU and available quantity.
- **Practices.** Represent availability as a nonnegative integer in the response schema.
- **Checks.** Validate examples for quantity 7, sold-out quantity 0, and a missing SKU. Reject a negative or fractional quantity in a response example.

### F06-T02 Initialize the stock collection

- **Depends on.** F06-T01 and the Stock schema.
- **Deliverable.** Add its document validator and unique SKU key to the shared initializer.
- **Practices.** Use repeatable initialization and bounded calls.
- **Checks.** Initialize twice in disposable MongoDB. Verify zero is permitted and a negative quantity or duplicate SKU fails.

### F06-T03 Generate and load stock records

- **Depends on.** F06-T02 and the catalog seed.
- **Deliverable.** Seed one record per 500 catalog SKUs, including the fixed in-stock and sold-out fixtures.
- **Practices.** Validate exact SKU coverage and quantities before writes, then upsert by business key.
- **Checks.** Unit-test an unknown SKU, a missing or duplicate stock record, quantities -1 and 0, and a fractional quantity at the input boundary. Resume a partial load and verify the same 500 records.

### F06-T04 Serve stock by SKU

- **Depends on.** F06-T01 and F06-T02.
- **Deliverable.** Read Stock by SKU and project productId and availableQuantity.
- **Practices.** Keep the request bounded and use shared error handling. Preserve zero as a present quantity.
- **Checks.** Handler-test quantity 7, sold-out quantity 0, missing SKU as 404, and a failed lookup.

### F06-T05 Add Stock availability integration cases

- **Depends on.** F06-T03 and F06-T04. The cart comparison uses Shopping cart when available.
- **Deliverable.** Extend the shared local suite with the Stock availability feature spec scenarios.
- **Practices.** Use the real seeded API and compare SKU coverage after reseeding. Run the cross-context cart check when both features are present.
- **Checks.** Verify 7, 0, and 404 over HTTP. In the cart check, expect 7 before and after reading a two-unit cart selection.

### F06-T06 Release and smoke-check Stock availability

- **Depends on.** F06-T05.
- **Deliverable.** Initialize and seed Stock on Railway and release the new read.
- **Practices.** Use scoped one-off credentials and the shared release procedure.
- **Checks.** Verify sku-sold-out returns 200 with quantity 0. Record the revision and rollback path.

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Feature spec.** [1.0.0](feature-spec.md#version-100)
- **Summary.** Listed tasks for the stock contract, SKU coverage, fixtures, stock reads, integration, and release.
