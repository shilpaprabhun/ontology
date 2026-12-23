---
name: "Shopper profiles"
written: "2026-12-05"
last_updated: "2026-12-23"
version: "2.1.0"
status: Deployed
feature_spec_version: "2.1.0"
validation:
  status: validated
  date: "2026-12-23"
---

# Shopper profiles tasks

Parent [Shopper profiles feature spec](feature-spec.md). Use the [task issue template](../../../factory/work-item.md) when assigning a task. The feature owner records integrated acceptance in the spec.

### F03-T01 Define the shopper profile contract

- **Depends on.** F01-T02 (catalog SDL and GraphQL error conventions).
- **Deliverable.** Add the shopper detail operation and its response schema.
- **Practices.** Reuse the Customer fields in the schema dictionary. Keep the projection to the two contracted fields.
- **Checks.** Validate offline a successful customer-1001 example and the null field. Select only customerId and verify that displayName is absent from the response.

### F03-T02 Initialize the customer collection

- **Depends on.** F03-T01 and the Customers schema.
- **Deliverable.** Add a document validator and the unique customerId key to the Go initializer.
- **Practices.** Reuse the repeatable initialization path and bounded MongoDB calls.
- **Checks.** Run initialization twice in disposable MongoDB. Verify a duplicate customerId and a missing required name fail.

### F03-T03 Generate and load shopper fixtures

- **Depends on.** F03-T02.
- **Deliverable.** Seed 40 synthetic shoppers including customer-1001 and a shopper for the empty-order-history case.
- **Practices.** Use stable IDs and synthetic names. Upsert by customerId and validate required fields before writing.
- **Checks.** Unit-test generation with fixed inputs and verify the named demo shopper. Resume a partial component load and compare the 40 IDs and names with a clean load.

### F03-T04 Serve shopper profiles

- **Depends on.** F03-T01 and F03-T02.
- **Deliverable.** Read Customers by key and return customerId and displayName.
- **Practices.** Project only the contracted fields and distinguish store failure from a missing row using the shared errors.
- **Checks.** Select displayName for customer-1001 and expect Ananya Iyer. Check an unknown ID returns null without errors and a timed-out lookup produces a field error.

### F03-T05 Add Shopper profiles integration cases

- **Depends on.** F01-T10, F03-T03 and F03-T04.
- **Deliverable.** Extend the local feature suite with real seeded customer reads.
- **Practices.** Run the Go initializer and loader, then use the read-only API role in Compose.
- **Checks.** Verify exact customer-1001 fields over HTTP and null for an unknown customer. Rerun seeding and verify the same records and HTTP response.

### F03-T06 Release and smoke-check Shopper profiles

- **Depends on.** F01-T12, F03-T05.
- **Deliverable.** Run Customers initialization and seed on Railway and release the query field.
- **Practices.** Use the shared image, scoped one-off credentials, and the release checklist.
- **Checks.** Read customer-1001 and verify Ananya Iyer through the agreed access path. Record the revision and rollback path.

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Feature spec.** [1.0.0](feature-spec.md#version-100)
- **Summary.** Listed tasks for the profile contract, Customers collection, fixture loading, profile handler, integration, and release.

### Version 2.0.0

- **Date.** 2026-12-06
- **Feature spec.** [2.0.0](feature-spec.md#version-200)
- **Summary.** Updated contract, resolver and verification tasks for customer lookup and unknown IDs.

### Version 2.0.1

- **Date.** 2026-12-22
- **Feature spec.** [2.0.1](feature-spec.md#version-201)
- **Summary.** Recorded deployment of the implemented task scope in the shared release. [Railway release evidence](../../railway-release-evidence.md)

### Version 2.1.0

- **Date.** 2026-12-23
- **Feature spec.** [2.1.0](feature-spec.md#version-210)
- **Summary.** Adopted the reviewed store data for the fixed IDs and record counts. The Railway release still holds the earlier data. [Seed data](../../../fixtures/seed-data/README.md)
