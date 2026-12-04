# Ontology project rules

- Use Go (Golang) for all project code, including the HTTP service, domain rules, database initialization, data generation and loading, and automated tests. Keep API specifications and deployment configuration in their native declarative formats.
- Prioritize simplicity. Every entity, field, index, and service must support an agreed read or a named business rule. Choose the simplest design that satisfies those needs.
- Use the applicable ISO code set for standardized values whenever one exists. Name the standard and representation in the field definition and validate codes against that set.
- Give each entity one owning bounded context. Record cross-context references and cardinalities explicitly. Keep one authoritative definition for each term or rule.
- Deliver one independently verifiable outcome per change. Use the [work item template](factory/work-item.md) to state the owner, dependencies, scope, and checks. Obtain agreement on changes to business meaning before implementing them.
- Give each executable business rule a stable identifier. Test agreed examples and relevant failures with fixed inputs and independently specified expected results.
- Run `make verify` before handing off a change. Keep it usable without network access or cloud credentials. Run deployed integration checks through a separate command when those checks exist.
- The builder records the exact checks run and their results. The reviewer compares the diff with the agreed acceptance cases and identifies any missing evidence. Record decisions that future changes depend on in the repository.
