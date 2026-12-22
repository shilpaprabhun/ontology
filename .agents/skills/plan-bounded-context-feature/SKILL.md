---
name: plan-bounded-context-feature
description: Drafts or revises a Pick & Parcel feature spec for one shippable bounded-context capability. Use when scoping a thin slice or defining ownership, dependencies, and end-to-end acceptance.
disable-model-invocation: true
---

# Plan a bounded-context feature

## Inputs

Read `AGENTS.md`, `Plans/implementation-plan.md`, and `Plans/features/README.md` from the repository root. Read the domain model, schema dictionary, GraphQL read contract, and seed cases for the proposed capability. Inspect an existing feature spec and any specs that supply prerequisites. Use the repository references for business meaning and raise any decision that requires the owner's agreement.

## Draft or revise the spec

1. Define one observable outcome owned by one bounded context. Name the entities and rule IDs involved. Identify cross-context references and the producer of each dependency, including its task ID when one exists.
2. Scope the contract, MongoDB records and indexes, fixture generation and loading, Go reads or rules, and shared deployment changes that this outcome requires. Make each layer serve the same capability. Reuse shared runtime and release work when available.
3. Specify fixed inputs and independently known expected results for the feature's success and relevant boundary or failure cases. Include an integrated acceptance scenario using the running Go API, MongoDB, and agreed fixtures. Add the hosted smoke expectation when the feature changes the Railway release. Leave future execution evidence pending.
4. Write `Plans/features/<feature>/feature-spec.md` using the repository's sections, YAML metadata, and change history. Reuse the existing feature folder and ID for revisions. Preserve the written date and earlier history. Record a new version, last-updated date, and summary when revising. Update the feature index when adding a feature or changing its delivery dependencies.
5. If task breakdown is in scope, use `$break-down-feature-tasks` to create or reconcile the companion `tasks.md`. If its pinned spec version is stale, report which task decisions need review before it can be advanced.

## Verify and hand off

Check the metadata, history, links, ownership, and agreement with source contracts. Record the dated document validation result using the feature index conventions. Run `make verify` after edits and report the result, unresolved decisions, and any pending integration or release evidence.

Use the [Shopping cart feature spec](../../../Plans/features/shopping-cart/feature-spec.md) as a worked example of task-sized implementation feeding one end-to-end quote check.
