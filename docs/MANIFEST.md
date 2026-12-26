# Documentation manifest

This file says which document covers what, and which source files govern it. Read it before a change to find the right document, and after a change to see which one to update.

**Status:** audited at commit `cedb1e8` (25 December 2026). The project owner approved the plan, and the documents were written, on 26 December 2026.

To check the documents against this file, run `scripts/verify-docs.sh`. It reads the coverage matrix, so keep that table's shape: a numbered domain, one document per row, its state, and its governing sources.

Paths are written as code, relative to the repository root. They aren't links, because the documentation site is built in strict mode and rejects links to files outside `docs/`.

## Existing documents

The last column records the outcome of the audit. *C1* to *C7* refer to the [resolved conflicts](#resolved-conflicts).

### Entry points and project files

| Document | Covers | Outcome |
|---|---|---|
| `README.md` | What CraftRail is, who it helps, install, use, the GitHub Action, repository map, development | Extended: links to the new documents, hook and documentation check |
| `AGENTS.md` | Rules for contributors and agents: product rules, workflow, layout | Extended: Documentation & Context Protocol. C3 left as it is |
| `CLAUDE.md` | One line, `@AGENTS.md` | Kept: it already points to `AGENTS.md` |
| `GLOSSARY.md` | CraftRail's vocabulary | Corrected (C2). C3 left as it is |
| `CHANGELOG.md` | Changes per release and unreleased | Extended: entries for this work |
| `ops/legacy-docs-redirect/README.md` | How the archived site's redirect works and is redeployed | Kept: the runbook points to it |

### Site pages

| Document | Covers | Outcome |
|---|---|---|
| `docs/index.md` | Site home page: summary, flow diagram, install, where to read next | Extended: links to the new pages |
| `docs/adoption.md` | Who CraftRail is for, setup in new and existing projects, reason codes, everyday tasks, problems, evidence | Corrected (C1, C5) and extended |
| `docs/guide.md` | The loop, statuses, reason codes and file forms for coding agents. `craftrail guide` prints it | Added by the project after the audit; corrected (C1) |
| `docs/roadmap.md` | Milestones M0 to M8, scope, exit criteria, settled questions | Extended: known gaps and technical debt |
| `docs/plans/m1.md` | M1 slices and detailed design decisions | Kept: record of finished work |
| `docs/plans/m2.md` | M2 slices, results and design decisions | Notes added (C4, C7) |
| `docs/plans/m3.md` | M3 slices and decisions, in progress | Kept |

### Decision records

Accepted records are history and are never rewritten to match the code (`AGENTS.md`). At most, one gets a forward note to a newer record.

| Document | Decision | Outcome |
|---|---|---|
| `docs/adr/README.md` | Index of every decision and its status | Extended: how decisions, plans and the changelog together record how the work was done |
| `docs/adr/ADR-002-evidence-gated-acceptance-is-the-core.md` | Evidence-gated acceptance is CraftRail's core | Kept |
| `docs/adr/ADR-003-verification-status-is-computed.md` | Verification status is computed; humans accept links and waivers | Kept |
| `docs/adr/ADR-004-evidence-is-fresh-only-at-its-commit.md` | Evidence is fresh only at the commit it ran against | Kept |
| `docs/adr/ADR-005-craftrail-ships-as-an-installable-cli.md` | CraftRail ships as a versioned, installable CLI | Kept |
| `docs/adr/ADR-006-acceptance-is-recorded-on-the-protected-branch.md` | A link or waiver is accepted when it is on the protected base branch | Kept |
| `docs/adr/ADR-007-acceptance-criteria-declare-a-required-verification-level.md` | Each acceptance criterion declares a required verification level | Kept |
| `docs/adr/ADR-008-links-live-in-spec-files-and-evidence-comes-from-junit.md` | Links and waivers live in spec files; evidence starts with JUnit XML | Kept: C3 is a known gap |
| `docs/adr/ADR-009-failing-outranks-waived-and-levels-form-one-chain.md` | Failing outranks waived; verification levels form one ordered chain | Kept |
| `docs/adr/ADR-010-craftrail-is-the-verification-loop-for-software-factories.md` | CraftRail is the verification loop for software factories, alongside existing agent workflows | Kept |
| `docs/adr/ADR-011-craftrail-conventions-stay-its-lifecycle-becomes-a-reference.md` | CraftRail's conventions stay; its lifecycle becomes a reference workflow | Kept |
| `docs/adr/ADR-012-acceptance-criteria-live-in-craftrail-spec-files.md` | Acceptance criteria live in CraftRail spec files; workflow tools refer to them | Kept |
| `docs/adr/ADR-013-the-cli-output-is-the-integration-contract.md` | The CLI's exit code and JSON output are the integration contract | Kept |
| `docs/adr/ADR-014-acceptance-changes-are-flagged-for-human-review.md` | Changes to links or waivers are flagged for human review | Kept |
| `docs/adr/ADR-015-criteria-links-and-waivers-are-written-as-markdown-in-the-feature-folder.md` | Criteria, links, and waivers are written as Markdown in the feature folder | Kept |
| `docs/adr/ADR-016-craftrail-ships-as-a-single-static-go-binary.md` | CraftRail ships as a single static Go binary | Kept |
| `docs/adr/ADR-017-criteria-may-be-written-in-markdown-yaml-or-json.md` | Criteria, links and waivers may be written in Markdown, YAML or JSON | Kept |
| `docs/adr/ADR-018-requirement-quality-rules-are-deterministic-and-gate-verification.md` | Requirement quality rules are deterministic and gate verification | Kept |
| `docs/adr/ADR-019-importers-read-criteria-in-place-or-as-pinned-snapshots.md` | Importers read criteria in place or as pinned snapshots | Kept |
| `docs/adr/ADR-020-ci-computes-the-authoritative-verdict.md` | CI computes the authoritative verdict; local runs are advisory | Kept |
| `docs/adr/ADR-021-an-optional-independent-reviewer-may-accept-links.md` | An optional independent reviewer may accept links | Kept |
| `docs/adr/ADR-022-runtime-evidence-is-consumed-not-orchestrated.md` | Runtime evidence is consumed, not orchestrated | Kept |
| `docs/adr/ADR-023-unverifiable-status-and-new-reason-codes.md` | A sixth status, unverifiable, and new reason codes | Kept |
| `docs/adr/ADR-024-the-agent-loop-runs-through-thin-optional-adapters.md` | The agent loop runs through thin, optional adapters | Kept |
| `docs/adr/ADR-025-craftrail-restarts-as-a-fresh-repository.md` | CraftRail restarts as a fresh repository | Kept |
| `docs/adr/ADR-026-craftrail-is-set-up-by-agents-from-an-agent-first-setup-file.md` | CraftRail is set up by agents from an agent-first setup file | Kept |
| `docs/adr/ADR-027-criterion-changes-that-can-loosen-a-verdict-are-acceptance-changes.md` | Criterion changes that can loosen a verdict are acceptance changes | Kept |
| `docs/adr/ADR-028-local-evidence-counts-only-with-a-record-of-its-run.md` | Local evidence counts only with a record of its run | Kept |

### Specifications and inline documentation

| Document | Covers | Outcome |
|---|---|---|
| `specs/001-commit-bound-verdict-core/spec.md` | M1's 14 acceptance criteria | Introduction corrected (C6) |
| `specs/001-commit-bound-verdict-core/verification.md` | Links from those criteria to Go tests | Kept: changing a link is an acceptance change |
| `schema/feature.schema.json` | Field descriptions of the feature-file format | Kept: related to C1 |
| `action.yml` | Every input and output of the GitHub Action | Kept |
| `cmd/craftrail/main.go` | Help text of each command | Kept |

Every Go package under `internal/` also has a package comment. `docs/technical.md` summarises them.

## Coverage matrix

If a governing source changes, review its document in the same pull request. Go test files and test data don't count.

| Domain | Document | State | Governing sources |
|---|---|---|---|
| 1. Architecture (`architecture`) | `docs/architecture.md` | written | `cmd/craftrail/main.go`, `internal/status/status.go`, `internal/testrun/testrun.go`, `internal/gitrepo/`, `action.yml` |
| 2. Technical (`technical`) | `docs/technical.md` | written | `internal/`, `schema/`, `tools/gojunit/`, `go.mod` |
| 3. Functional (`functional`) | `docs/functional.md` | written | `internal/verdict/`, `internal/acceptance/`, `internal/status/`, `specs/` |
| 4. User journeys (`user-journeys`) | `docs/user-journeys.md` | written | `cmd/craftrail/main.go`, `internal/status/render.go`, `scripts/action/gate.sh`, `action.yml` |
| 5. User guide (`user-guide`) | `docs/adoption.md` | extended | `cmd/craftrail/main.go`, `internal/feature/`, `internal/featuredir/`, `action.yml` |
| 5. User guide, for agents (`user-guide`) | `docs/guide.md` | corrected | `guide.go`, `cmd/craftrail/main.go`, `internal/verdict/model.go`, `internal/feature/`, `schema/feature.schema.json` |
| 6. Decisions (`decisions`) | `docs/adr/README.md` | extended | `docs/adr/`, `docs/plans/` |
| 7. Operations (`runbook`) | `docs/runbook.md` | written | `.github/workflows/`, `scripts/`, `ops/`, `tools/docs/`, `zensical.toml`, `requirements-docs.txt` |
| 8. Roadmap (`roadmap`) | `docs/roadmap.md` | extended | `docs/plans/` |

## Resolved conflicts

What the audit found on 25 December 2026, and what the project owner approved. The second column quotes the documents as they were.

| ID | What the document said | What the code or repository shows | Resolution |
|---|---|---|---|
| C1 | `docs/adoption.md`: use `-` in Dependencies for none | `internal/feature/feature.go` rejects an `integration` link without dependencies. Reproduced: exit `2`. The JSON Schema doesn't mention the rule either | Guide corrected: `-` works at every level except `integration` |
| C2 | `GLOSSARY.md`: *unlinked* means no accepted link; *pending* means accepted links exist; *verified* means every accepted link's check passed | `internal/verdict/rules.go`: a criterion with only a `below-level` link is `unlinked`; one with only a proposed link is `pending`; links below the required level are ignored | Definitions corrected, *waived* included |
| C3 | `docs/adr/ADR-008-links-live-in-spec-files-and-evidence-comes-from-junit.md`, `AGENTS.md` and `GLOSSARY.md`: evidence is tied to a commit **and environment** | `internal/verdict/model.go` and the JSON output hold a commit only. No environment is recorded | Decision left as written; the missing environment is a known gap in the roadmap |
| C4 | `docs/plans/m2.md`, slice 5, marked done: CODEOWNERS covers `specs/` | There is no CODEOWNERS file. `.github/workflows/ci.yml` explains the alternative used: the gate fails on acceptance changes and the maintainer overrides it | Note added to the plan |
| C5 | `docs/adoption.md`: CraftRail doesn't run your tests | True of v0.3.0, which the guide describes. On `main`, `craftrail run` runs the test command | "After v0.3.0" note added |
| C6 | `specs/001-commit-bound-verdict-core/spec.md`: the check is advisory until M2; `AC-011` lists exit codes `0`, `1` and `2` | M2 is released, the gate is required, and exit `3` exists | Introduction updated. `AC-011` left, because it describes M1 |
| C7 | `docs/plans/m2.md`: the Homebrew tap is an open question, deferred to M3 | `docs/plans/m3.md` and `docs/roadmap.md` defer it to M8 | Note added |

## Known gaps

Gaps between the documentation, the decisions and the code are listed in `docs/roadmap.md`.
