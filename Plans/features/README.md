# Feature specs

A **Feature** is one shippable capability owned by one bounded context. Its **feature spec** describes the outcome, scope, dependencies, and integrated acceptance. A **Task** is a smaller, assignable change that contributes to that feature. Use its task ID when opening an issue or PR with the [work item template](../../factory/work-item.md). The specs and task lists record the deployed scopes and link to the verification evidence. [Implementation plan](../implementation-plan.md) · [Railway release evidence](../railway-release-evidence.md)

## Delivery order

1. [Product catalog](product-catalog/feature-spec.md) — Browse categories and read brands. Establish the shared runtime and load product records. [Tasks](product-catalog/tasks.md)
2. [Pricing](pricing/feature-spec.md) — Read individual products and browse category products with their current prices. Requires Product catalog. [Tasks](pricing/tasks.md)
3. [Shopper profiles](shopper-profiles/feature-spec.md) — Read a shopper profile. Requires the shared runtime from Product catalog and can proceed alongside Pricing. [Tasks](shopper-profiles/tasks.md)
4. [Shopping cart](shopping-cart/feature-spec.md) — Quote a shopper’s cart using current prices. Requires Pricing and Shopper profiles. [Tasks](shopping-cart/tasks.md)
5. [Ordering](ordering/feature-spec.md) — Read an order and browse order history at captured prices. Requires Pricing and Shopper profiles. Shopping cart provides the matching quote for the end-to-end demonstration. [Tasks](ordering/tasks.md)
6. [Stock availability](stock-availability/feature-spec.md) — Read a product’s available quantity. Requires the catalog records and can follow Product catalog directly. [Tasks](stock-availability/tasks.md)
7. [Payment capture](payment-capture/feature-spec.md) — Read a full capture against the historical order total. Requires Ordering. [Tasks](payment-capture/tasks.md)
8. [Shipping](shipping/feature-spec.md) — Read dispatches, including split shipments. Requires Payment capture and Ordering. Run full-spike verification after all features have landed. [Tasks](shipping/tasks.md)

Pricing delivers both priced product reads because the GraphQL contract exposes non-null `listPrice` on both. Product catalog owns product identity and product query indexes. Pricing owns current prices and composes the two reads from those catalog records and the price collection. The completed spike has all eleven GraphQL reads, ten collections, and three embedded line types. [Domain model](../../contracts/domain-model.md) · [Schema dictionary](../../contracts/schemas.md) · [GraphQL read contract](../../contracts/graphql-api.md)

Use `sku-nivia-storm-football-5`, `customer-1001`, and `order-1050` as the stable IDs for the shared demonstration. The catalog seed introduces the SKU, then each dependent seed adds its own records for those IDs. Check each new reference with the feature that introduces it. Check total one-to-one price and stock coverage after both contexts are available. [Seed acceptance cases](../../fixtures/README.md#seed-dataset-and-acceptance-cases)

## Document metadata and history

- Each feature folder contains `feature-spec.md` and `tasks.md`. Both files record the feature `name`, `written` date, `last_updated` date, `version`, and lifecycle `status` in YAML front matter. Use `Defined`, `Build In progress`, or `Deployed` for `status`.
- Set `validation.status` to `validated` or `failed` and record `validation.date` in `YYYY-MM-DD` format. Document validation checks the plan and its references. Record implementation and integration results in the feature spec’s verification evidence.
- Retain the original `written` date. When revising either document, update its `version` and `last_updated`, and append a change history entry with the version, date, and summary. Keep earlier entries so past revisions remain traceable in Git.
- In `tasks.md`, set `feature_spec_version` to the version the tasks implement. Link each task history entry to the corresponding version entry in `feature-spec.md`. When the spec changes, review the task list and record any resulting changes and the spec version it now follows.

## Task and feature verification

- **Task checks.** Each task names its deliverable, prerequisites, engineering practices, and the cases to verify. Add deterministic Go unit, handler, and contract tests to `make verify`. Use targeted component checks for actual MongoDB constraints or deployment configuration. Record commands and results in the task issue or PR. Resolve open contract details with the owner before implementing affected behavior. [Factory workflow](../../factory/README.md)
- **Feature integration.** Use Go integration tests against the running API and MongoDB in Docker Compose, with a disposable database and the read-only API role. Exercise the real initialization and seed commands, then assert the spec’s expected GraphQL data and errors. Run initialization and seeding twice, cover recovery after a partial load, and check the relevant collection keys and query plans. Product catalog establishes a separate local integration target that later features extend. Record the result in the feature spec. [Implementation plan](../implementation-plan.md#5-verify-the-complete-spike-locally)
- **Hosted verification.** Use the shared Go image and `.railway/railway.ts`. Release tasks specify the required one-offs and seeded smoke reads for the feature. Run the local gates first. Preview the linked target before applying infrastructure changes. Record the revision, smoke and applicable restart results, and previous image rollback path with the MongoDB volume retained. Keep hosted checks separate from `make verify`. [Railway release checks](../../factory/railway-release.md)

## Full-spike sign-off

Run the implementation plan’s local and hosted acceptance checks when all eight features are available. Start from a clean database, initialize it, seed it twice, and verify all eleven GraphQL reads, fixture counts, references, and pagination. Follow the same shopper from the INR 500.00 current unit price and INR 1,000.00 cart to the INR 900.00 order and capture and two one-unit dispatches. Verify persistence after restart and the planned idle, wake, latency, and usage checks on Railway. Record local and hosted evidence in the Shipping feature spec. [Local integration](../implementation-plan.md#5-verify-the-complete-spike-locally) · [Deployment and recovery](../implementation-plan.md#6-define-deployment-and-recovery) · [Seed acceptance cases](../../fixtures/README.md#seed-dataset-and-acceptance-cases)

These specs and tasks record the original delivery, including its record counts. The [model extension](../../contracts/domain-model.md#model-extension) and the [current seed data](../../fixtures/seed-data/README.md) came later.
