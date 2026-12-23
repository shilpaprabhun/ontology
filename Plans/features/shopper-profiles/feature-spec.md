---
name: "Shopper profiles"
written: "2026-12-05"
last_updated: "2026-12-23"
version: "2.1.0"
status: Deployed
validation:
  status: validated
  date: "2026-12-23"
---

# 03 · Read a shopper profile

## Outcome and owner

Shopper profiles owns Customer. A caller can retrieve a seeded shopper’s ID and display name. Cart and Ordering can use the same customer identity.

## Scope and dependencies

- **Contract and API.** Add `Query.customer` to the GraphQL schema and the Go service. Read the Customers collection by its business key and project `customerId` and `displayName`.
- **Database and ingestion.** Initialize Customers with a unique `customerId` and its document validator. Seed 40 shoppers with stable IDs and synthetic names. Include the demonstration shopper and a shopper intended to have no orders. Load shoppers before dependent carts and orders.
- **Deployment.** Run the Customers initialization and seed using the shared Go one-offs. Release the new query field in the shared image and smoke-check the demonstration shopper by ID.
- **Dependencies.** Product catalog supplies the shared runtime and deployment configuration.

## Tasks

[Shopper profiles implementation tasks](tasks.md)

## Acceptance cases

- The fixed shopper `customer-1001` with display name `Ananya Iyer` returns those two fields. An unknown ID returns null.
- A profile without a required `displayName` fails validation. MongoDB rejects a second record for `customer-1001` under the unique key.
- Initialization and seed reruns leave 40 customer records with the same IDs and names. The demonstration shopper’s profile is readable with the API database role.

## Feature integration

Initialize and seed Customers with the shared commands. Start the API with its read-only role and verify the exact seeded profile and unknown-ID response over HTTP. After a second seed run, check that the shopper remains readable and the 40 IDs and names match the first run.

## Verification evidence

The hosted journey read Demo Shopper, and the deterministic seed verified all 1,000 customer records on readback. [Railway release evidence](../../railway-release-evidence.md)

## Decisions

A Customer can have zero or one cart and zero or more orders. Those records belong to their respective contexts. [Domain model](../../../contracts/domain-model.md#relationships-and-cardinalities) · [Schema dictionary](../../../contracts/schemas.md)

## Change history

### Version 1.0.0

- **Date.** 2026-12-05
- **Summary.** Defined shopper lookup, synthetic profile fixtures, and integration checks for present and missing profiles.

### Version 2.0.0

- **Date.** 2026-12-06
- **Summary.** Revised the public contract and acceptance cases for customer lookup and unknown IDs.

### Version 2.0.1

- **Date.** 2026-12-22
- **Summary.** Recorded feature acceptance on the shared Railway release. [Railway release evidence](../../railway-release-evidence.md)

### Version 2.1.0

- **Date.** 2026-12-23
- **Summary.** Adopted the reviewed store data for the fixed IDs and record counts. The Railway release still holds the earlier data. [Seed data](../../../fixtures/seed-data/README.md)
