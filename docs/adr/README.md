# CraftRail architecture decisions

Each record is named `ADR-NNN-short-title.md`. Accepted ADRs are historical records: to change a decision, write a new ADR that supersedes or amends it, and add a forward note to the old one. Never rewrite an accepted decision to match the code.

ADR-002 to ADR-015 come from the [archived original repository](https://github.com/KshitijV97/craft-rail-framework-archive) and were reconfirmed on 10–11 December 2026. ADR-016 to ADR-025 record the decisions made then; ADR-026 and ADR-027 followed the same day. ADR-028 was accepted on 24 December 2026. ADR-001 (the Studio proposal) is retired.

## How the work was done

Three records together say what was decided, how it was built and what shipped:

| Record | Answers | Changes when |
|---|---|---|
| The decisions below | Why CraftRail works as it does, and what was rejected | A decision is made or amended |
| The milestone plans: [M1](../plans/m1.md), [M2](../plans/m2.md), [M3](../plans/m3.md) | How each milestone was split into pull requests, and the smaller choices made on the way | A slice is planned, finished or changed |
| The [changelog](https://github.com/KshitijV97/craft-rail/blob/main/CHANGELOG.md) | What each release contains | A change is merged |

Write a new record when a choice changes the product's rules, its contract or its dependencies. A choice that only affects how one milestone is built goes in that milestone's plan.

## Index

| ADR | Decision | Status |
|---|---|---|
| [ADR-002](ADR-002-evidence-gated-acceptance-is-the-core.md) | Evidence-gated acceptance is CraftRail's core | accepted; amended by ADR-018, ADR-019 |
| [ADR-003](ADR-003-verification-status-is-computed.md) | Verification status is computed; humans accept links and waivers | accepted; amended by ADR-021 |
| [ADR-004](ADR-004-evidence-is-fresh-only-at-its-commit.md) | Evidence is fresh only at the commit it ran against | accepted; amended by ADR-023 |
| [ADR-005](ADR-005-craftrail-ships-as-an-installable-cli.md) | CraftRail ships as a versioned, installable CLI | superseded by ADR-016 |
| [ADR-006](ADR-006-acceptance-is-recorded-on-the-protected-branch.md) | A link or waiver is accepted when it is on the protected base branch | accepted; amended by ADR-021 |
| [ADR-007](ADR-007-acceptance-criteria-declare-a-required-verification-level.md) | Each acceptance criterion declares a required verification level | accepted |
| [ADR-008](ADR-008-links-live-in-spec-files-and-evidence-comes-from-junit.md) | Links and waivers live in spec files; evidence starts with JUnit XML | accepted; amended by ADR-028 |
| [ADR-009](ADR-009-failing-outranks-waived-and-levels-form-one-chain.md) | Failing outranks waived; verification levels form one ordered chain | accepted |
| [ADR-010](ADR-010-craftrail-is-the-verification-loop-for-software-factories.md) | CraftRail is the verification loop for software factories | accepted |
| [ADR-011](ADR-011-craftrail-conventions-stay-its-lifecycle-becomes-a-reference.md) | Conventions stay; the lifecycle becomes a reference workflow | superseded in part by ADR-025 |
| [ADR-012](ADR-012-acceptance-criteria-live-in-craftrail-spec-files.md) | Acceptance criteria live only in CraftRail spec files | superseded by ADR-019 |
| [ADR-013](ADR-013-the-cli-output-is-the-integration-contract.md) | The CLI's exit code and JSON output are the integration contract | accepted; amended by ADR-023 |
| [ADR-014](ADR-014-acceptance-changes-are-flagged-for-human-review.md) | Changes to links or waivers are flagged for human review | accepted; amended by ADR-027 |
| [ADR-015](ADR-015-criteria-links-and-waivers-are-written-as-markdown-in-the-feature-folder.md) | Criteria, links and waivers are written as Markdown | accepted; superseded in part by ADR-017 |
| [ADR-016](ADR-016-craftrail-ships-as-a-single-static-go-binary.md) | CraftRail ships as a single static Go binary | accepted |
| [ADR-017](ADR-017-criteria-may-be-written-in-markdown-yaml-or-json.md) | Criteria, links and waivers may be written in Markdown, YAML or JSON | accepted |
| [ADR-018](ADR-018-requirement-quality-rules-are-deterministic-and-gate-verification.md) | Requirement quality rules are deterministic and gate verification | accepted |
| [ADR-019](ADR-019-importers-read-criteria-in-place-or-as-pinned-snapshots.md) | Importers read criteria in place or as pinned snapshots | accepted |
| [ADR-020](ADR-020-ci-computes-the-authoritative-verdict.md) | CI computes the authoritative verdict; local runs are advisory | accepted; amended by ADR-028 |
| [ADR-021](ADR-021-an-optional-independent-reviewer-may-accept-links.md) | An optional independent reviewer may accept links | accepted |
| [ADR-022](ADR-022-runtime-evidence-is-consumed-not-orchestrated.md) | Runtime evidence is consumed, not orchestrated | accepted; amended by ADR-028 |
| [ADR-023](ADR-023-unverifiable-status-and-new-reason-codes.md) | A sixth status, unverifiable, and new reason codes | accepted |
| [ADR-024](ADR-024-the-agent-loop-runs-through-thin-optional-adapters.md) | The agent loop runs through thin, optional adapters | accepted; amended by ADR-026 |
| [ADR-025](ADR-025-craftrail-restarts-as-a-fresh-repository.md) | CraftRail restarts as a fresh repository | accepted; amended by ADR-026 |
| [ADR-026](ADR-026-craftrail-is-set-up-by-agents-from-an-agent-first-setup-file.md) | CraftRail is set up by agents from an agent-first setup file | accepted |
| [ADR-027](ADR-027-criterion-changes-that-can-loosen-a-verdict-are-acceptance-changes.md) | Criterion changes that can loosen a verdict are acceptance changes | accepted |
| [ADR-028](ADR-028-local-evidence-counts-only-with-a-record-of-its-run.md) | Local evidence counts only with a record of its run | accepted |
