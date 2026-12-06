---
name: "Shopper profiles"
written: "2026-12-05"
last_updated: "2026-12-05"
version: "1.0.0"
status: Defined
feature_spec_version: "1.0.0"
validation:
  status: validated
  date: "2026-12-05"
---

# Shopper profiles tasks

Parent [Shopper profiles feature spec](feature-spec.md). Use the [task issue template](../../../factory/work-item.md) when assigning a task. The feature owner records integrated acceptance in the spec.

### F03-T01 Define the shopper profile contract

- **Depends on.** Product catalog’s shared OpenAPI and error envelope.
- **Deliverable.** Add the shopper detail operation and its response schema.
- **Practices.** Reuse the Customer fields in the schema dictionary. Keep the projection to the two contracted fields.
- **Checks.** Validate offline a successful customer-demo example and the 404 response. Reject a profile example missing displayName.

### F03-T02 Initialize the customer collection

- **Depends on.** F03-T01 and the Customers schema.
- **Deliverable.** Add a document validator and the unique customerId key to the Go initializer.
- **Practices.** Reuse the repeatable initialization path and bounded MongoDB calls.
- **Checks.** Run initialization twice in disposable MongoDB. Verify a duplicate customerId and a missing required name fail.

### F03-T03 Generate and load shopper fixtures

- **Depends on.** F03-T02.
- **Deliverable.** Seed 1,000 synthetic shoppers including customer-demo and a shopper for the empty-order-history case.
- **Practices.** Use stable IDs and synthetic names. Upsert by customerId and validate required fields before writing.
- **Checks.** Unit-test generation with fixed inputs and verify the named demo shopper. Resume a partial component load and compare the 1,000 IDs and names with a clean load.

### F03-T04 Serve shopper profiles

- **Depends on.** F03-T01 and F03-T02.
- **Deliverable.** Read Customers by key and return customerId and displayName.
- **Practices.** Project only the contracted fields and distinguish store failure from a missing row using the shared errors.
- **Checks.** Handler-test customer-demo and Demo Shopper, an unknown ID returning 404, and a timed-out or failed lookup.

### F03-T05 Add Shopper profiles integration cases

- **Depends on.** F03-T03 and F03-T04.
- **Deliverable.** Extend the local feature suite with real seeded customer reads.
- **Practices.** Run the Go initializer and loader, then use the read-only API role in Compose.
- **Checks.** Verify exact customer-demo fields over HTTP and 404 for an unknown customer. Rerun seeding and verify the same records and HTTP response.

### F03-T06 Release and smoke-check Shopper profiles

- **Depends on.** F03-T05.
- **Deliverable.** Run Customers initialization and seed on Railway and release the route.
- **Practices.** Use the shared image, scoped one-off credentials, and the release checklist.
- **Checks.** Read customer-demo and verify Demo Shopper through the agreed access path. Record the revision and rollback path.

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Feature spec.** [1.0.0](feature-spec.md#version-100)
- **Summary.** Listed tasks for the profile contract, Customers collection, fixture loading, profile handler, integration, and release.
