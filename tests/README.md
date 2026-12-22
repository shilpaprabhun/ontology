# Tests

Write deterministic schema, business rule, and GraphQL-over-HTTP checks as Go tests discoverable by `make verify`. Name the contract or rule and scenario in failures. Use `httptest` with fixed repository fixtures and execute named operations with fixed variables. Assert transport status, selected data, error codes and paths, including a successful sibling field beside a failed lookup. Validate operation documents and check generated Go for drift offline.

Take expectations from the [business rules](../contracts/domain-model.md#business-rules) and [seed cases](../fixtures/README.md). Include invalid ISO codes, differences between current and captured prices, and shipments whose combined quantity exceeds the order when those behaviors are implemented.

Keep real MongoDB checks in a separate local integration run against a disposable database. Verify unique keys and indexes, stable pagination when sort keys tie, and initialization and seed reruns. For feature acceptance, run the real Go commands and exercise the seeded reads through the running API as described in the [feature specs](../Plans/features/README.md#task-and-feature-verification). Run the [Railway release checks](../factory/railway-release.md) separately against the intended environment.

Set `PARCEL_TEST_URL` to a running seeded service and run `make verify-integration`. The Go suite invokes all eleven fields over HTTP, verifies fixed seed values, checks empty and missing relationships, and follows each cursor through its next page. Run the command against both the Compose service and the Railway deployment.
