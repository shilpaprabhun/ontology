# Software factory

Use the [work item template](work-item.md) for one outcome, one owner, and independently specified acceptance cases. An API slice can include its contract, Go code, fixtures, and tests in one review when they prove the same behavior. Use the [implementation plan](../Plans/implementation-plan.md) for sequencing.

## Verification

- Run `make verify` for factory changes. It checks the scaffold in a repository that has yet to add an application. When `go.mod` is present, it also checks Go formatting, runs vet and uncached tests, and builds all packages. [Go command reference](https://pkg.go.dev/cmd/go)
- Once the module exists, install the Go version in `go.mod` and prepare dependencies with `GOTOOLCHAIN=local GOWORK=off go mod download` before running the offline gate. CI does the same preparation and checks that module files stay clean. When dependencies change, run `go mod tidy` and review `go.mod` and `go.sum` together.
- Give tests fixed inputs and independently specified expected values. Keep the default test run independent of external services, wall-clock time, and ambient credentials. Run `go test -race ./...` when changing concurrent code or the service lifecycle.
- Exercise real MongoDB separately using Docker Compose and a disposable database. Run the [Railway release checks](railway-release.md) for a hosted change. Record the commands and results in the work item.

## Agent roles and skill candidates

- **Builder.** Use a general-purpose coding agent to implement one work item and record evidence for each acceptance case.
- **Independent reviewer.** Reproduce the checks in a read-only role. Look for drift from the agreed contract, expected values derived from the implementation, and missing failure or boundary cases.
- **Release operator.** Add this role when an image and a Railway target are ready. Verify the linked environment, preview the infrastructure plan, and capture runtime and rollback evidence. Scope deployment credentials to the target.

Extract a **Deliver an ontology slice** skill once the workflow has been used on real slices. It takes an agreed work item and produces a reviewable diff and verification evidence. Extract a **Verify a Railway release** skill after the first hosted run establishes the commands and evidence. Put contract validation and seed repeatability in executable checks as the implementation lands.
