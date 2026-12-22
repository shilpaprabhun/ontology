# Ontology project rules

- Use Go (Golang) for all project code, including the GraphQL service, domain rules, database initialization, data generation and loading, and automated tests. Keep API specifications and deployment configuration in their native declarative formats.
- Use one Go module and the version in `go.mod` for development, CI, and container builds. Commit dependency checksums. Prefer the standard library and concrete types, keep domain logic independent of GraphQL, HTTP and MongoDB, and propagate request contexts with bounded I/O.
- Define domain reads in GraphQL SDL and implement them with gqlgen over `net/http`. Use one query-only endpoint and a separate HTTP readiness probe. Keep resolvers thin and business rules in the owning Go context.
- Pin the generator and runtime in the Go module, commit generated code, and check regeneration offline in `make verify` when the schema lands. Review schema changes against existing client operations.
- Bound page sizes, request size, query complexity and database time. Batch related lookups per page or cart. Test nullability, pagination, partial data and field errors through the GraphQL handler using fixed operations. Follow the [GraphQL read contract](contracts/graphql-api.md).
- Prioritize simplicity. Every entity, field, index, and service must support an agreed read or a named business rule. Choose the simplest design that satisfies those needs.
- Use the applicable ISO code set for standardized values whenever one exists. Name the standard and representation in the field definition and validate codes against that set.
- Give each entity one owning bounded context. Record cross-context references and cardinalities explicitly. Keep one authoritative definition for each term or rule.
- Deliver one independently verifiable outcome per change. Use the [work item template](factory/work-item.md) to state the owner, dependencies, scope, and checks. Obtain agreement on changes to business meaning before implementing them.
- Give each executable business rule a stable identifier. Test agreed examples and relevant failures with fixed inputs and independently specified expected results.
- Run `make verify` before handing off a change. Keep it usable without network access or cloud credentials. Run deployed integration checks through a separate command when those checks exist.
- Deploy the Go API and private, persistent MongoDB through Railway's native infrastructure configuration. Bind HTTP to the supplied `PORT`, set bounded readiness and graceful shutdown, and inject credentials at runtime. Give the API read-only database access. Run database initialization and seeding separately with scoped write access.
- Use the [Railway release checks](factory/railway-release.md) for infrastructure and runtime changes. Preview the linked target before applying and record the deployed revision, smoke results, and rollback path.
- The builder records the exact checks run and their results. The reviewer compares the diff with the agreed acceptance cases and identifies any missing evidence. Record decisions that future changes depend on in the repository.

See the [factory workflow](factory/README.md) for verification and agent roles.
