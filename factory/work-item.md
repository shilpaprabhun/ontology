# Work item template

Copy these headings into an issue or PR description for one independently verifiable outcome.

## Outcome and owner

Describe the observable result and name the owning bounded context or repository area.

## Scope and dependencies

List the contracts or artifacts this change may modify, its prerequisites, and any scope boundaries a reviewer needs to know.

## Acceptance cases

For each case, record the relevant contract or rule ID, the fixed input, and the expected output or failure. Include a valid case and a relevant failure or boundary case when applicable.

## Verification evidence

Record the commands run, their results, and any acceptance case still awaiting evidence. Include `make verify` and any checks specific to the change.

## Decisions

Link to the agreed decisions that affect the work. Record new decisions in the relevant contract or repository guidance.
