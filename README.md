# Pick & Parcel

Pick & Parcel is an e-commerce ontology spike. Its demonstration follows one shopper from a product's current price through a cart quote, a historical order, payment, and split shipments.

## Project documents

- [Domain model](contracts/domain-model.md) owns the vocabulary, bounded contexts, entity relationships, cardinalities, and business rules.
- [Entity schemas and storage](contracts/schemas.md) owns the field dictionary, shared types, document shapes, and collection keys.
- [GraphQL read contract](contracts/graphql-api.md) defines the eleven query fields, their read paths, pagination, and response behavior.
- [Seed dataset and examples](fixtures/README.md) owns the target volumes and the expected results for the demonstration.
- [Implementation plan](Plans/implementation-plan.md) describes the phased implementation and acceptance checks for review.
- [Feature specs and tasks](Plans/features/README.md) describe the delivery slices, their implementation tasks, and integration checks.

See [project rules](AGENTS.md) and the [work item template](factory/work-item.md) before proposing or implementing changes.
