# Work item template

Use these headings for a task issue or PR description. Link the owning feature spec and keep each task to one independently verifiable outcome.

## Outcome and owner

Describe the observable result and name the owning bounded context or repository area.

## Scope and dependencies

List the contracts or artifacts this change may modify, its prerequisites, and any scope boundaries a reviewer needs to know. Call out the engineering practices that matter for this change, such as idempotent writes or request timeouts.

## Acceptance cases

For each case, record the relevant contract or rule ID, the fixed input, and the expected output or failure. Include a valid case and a relevant failure or boundary case when applicable. Identify the smallest check that can prove each case, such as a Go unit test, HTTP handler test, contract check, or targeted component check.

## Verification evidence

Record the commands run, their results, and any acceptance case still awaiting evidence. Include `make verify`. For MongoDB changes, include the relevant local integration results. For deployment changes, record the tested revision and environment and use the [Railway release checks](railway-release.md).

## Decisions

Link to the agreed decisions that affect the work. Record new decisions in the relevant contract or repository guidance.
