# Contracts

The following references describe the proposed contracts for the spike.

- [Domain model](domain-model.md) defines the owning bounded context, vocabulary, business rules, and cardinalities in both directions.
- [Entity schemas and storage](schemas.md) defines the data dictionary and persistence mapping.
- [GraphQL read contract](graphql-api.md) defines the read operations, response behavior, and query paths.

The [implementation plan](../Plans/implementation-plan.md) schedules the executable GraphQL SDL and its offline checks. Keep each executable rule tied to a stable ID so fixtures and verification output can reference the governing definition.
