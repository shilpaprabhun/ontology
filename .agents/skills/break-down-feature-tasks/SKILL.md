---
name: break-down-feature-tasks
description: Derives or reconciles Pick & Parcel implementation tasks from a specific feature-spec version. Use for work breakdown, dependency sequencing, task acceptance cases, or reviewing which tasks a spec revision affects.
disable-model-invocation: true
---

# Break down a feature into tasks

## Inputs

Read the selected `Plans/features/<feature>/feature-spec.md`, its current version and change history, any existing `tasks.md`, `Plans/features/README.md`, and `factory/work-item.md`. Read relevant contracts and prerequisite feature tasks. Use the agreed spec as the source of scope. Surface unresolved business meaning for the owner.

## Derive or revise the task list

1. Map each in-scope deliverable and feature acceptance case to the work that enables or verifies it. Split the work into assignable changes with one independently verifiable outcome each. Include the feature integration task and any applicable release task. Keep integrated acceptance criteria in the feature spec.
2. Give each task a stable ID, dependencies, a concrete deliverable, applicable engineering practices, and checks. Use exact task IDs for work prerequisites, including cross-feature prerequisites. Resolve existing references by finding the task that produces the needed artifact. Record external prerequisites and decisions explicitly.
3. Specify fixed inputs, expected results, and a relevant edge or failure case. Choose the smallest check that proves the claim. Use Go unit, handler, or contract tests for offline behavior and a targeted component check for MongoDB constraints, deployment configuration, or other claims that depend on a real environment.
4. Write `Plans/features/<feature>/tasks.md`. Preserve existing task IDs and earlier history. On revision, compare the pinned spec with the current one and update affected tasks before advancing `feature_spec_version`. Follow the repository metadata and history conventions, including a link from the task history entry to the exact spec version.

## Verify and hand off

Check that every agreed outcome has a task, task IDs are unique, prerequisites exist and have no cycles, and history references resolve. Record the dated document validation result. Run `make verify` after edits and report the spec version, first ready tasks, decisions that block work, and which checks remain to be executed.

See the [Shopping cart tasks](../../../Plans/features/shopping-cart/tasks.md) for a local arithmetic task, an integration task with a real price change, and a hosted smoke task.
