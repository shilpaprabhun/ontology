# Software factory

Plan shippable capabilities as [features](../Plans/features/README.md) and describe each in a feature spec. Use the [work item template](work-item.md) for each child task, with one outcome, one owner, and independently specified acceptance cases. Keep the feature's integration criteria in its spec. Use the [implementation plan](../Plans/implementation-plan.md) for sequencing.

## Verification

- Run `make verify` for factory changes. It checks the scaffold in a repository that has yet to add an application. When `go.mod` is present, it also checks Go formatting, runs vet and uncached tests, and builds all packages. [Go command reference](https://pkg.go.dev/cmd/go)
- Once the module exists, install the Go version in `go.mod` and prepare dependencies with `GOTOOLCHAIN=local GOWORK=off go mod download` before running the offline gate. CI does the same preparation and checks that module files stay clean. When dependencies change, run `go mod tidy` and review `go.mod` and `go.sum` together.
- Give tests fixed inputs and independently specified expected values. Keep the default test run independent of external services, wall-clock time, and ambient credentials. Run `go test -race ./...` when changing concurrent code or the service lifecycle.
- Verify each task with the smallest appropriate check. Use offline unit, handler, or contract tests for deterministic behavior, and targeted real MongoDB or environment checks for claims that depend on those systems. Record commands and results under the task.
- At feature acceptance, exercise the running Go API with real MongoDB in Docker Compose and a disposable database. Verify the feature's initialization, fixture loading, and agreed reads together. Run the [Railway release checks](railway-release.md) for a hosted change. Record feature integration and release evidence in the feature spec.

## Planning skills and agents

- Use `$plan-bounded-context-feature` to draft or revise a versioned feature spec for one shippable capability.
- Use `$break-down-feature-tasks` to turn a specific spec version into assignable tasks or reconcile the task list after a spec change.
- Ask `planning-reviewer` to review the feature spec and its tasks before assignment. It reports evidence-backed findings and pending checks. Run it from a read-only parent session when filesystem enforcement is required.

## Delivery roles and skill candidates

- **Builder.** Use a general-purpose coding agent to implement one task and record evidence for each acceptance case.
- **Independent reviewer.** Reproduce the checks in a read-only role. Look for drift from the agreed contract, expected values derived from the implementation, and missing failure or boundary cases.
- **Release operator.** Add this role when an image and a Railway target are ready. Verify the linked environment, preview the infrastructure plan, and capture runtime and rollback evidence. Scope deployment credentials to the target.

Extract a **Deliver an ontology slice** skill once the workflow has been used on real slices. It takes an agreed feature spec and its tasks and produces reviewable diffs and integration evidence. Extract a **Verify a Railway release** skill after the first hosted run establishes the commands and evidence. Put contract validation and seed repeatability in executable checks as the implementation lands.
