# Documentation manifest

This file says which document covers what, and which source files govern it. Read it before a change to find the right document, and after a change to see which one to update.

**Status:** Phase 1 audit at commit `cedb1e8` (25 December 2026), awaiting the project owner's approval. Documents marked *to create* don't exist yet.

Paths are written as code, relative to the repository root. They aren't links, because the documentation site is built in strict mode and rejects links to files outside `docs/`.

## Existing documents

- **KEEP**: accurate; leave as it is.
- **EXTEND**: accurate; add what is missing.
- **CONFLICT — NEEDS REVIEW**: disagrees with the code or another document. See [conflicts](#conflicts).

### Entry points and project files

| Document | Covers | Proposed action |
|---|---|---|
| `README.md` | What CraftRail is, who it helps, install, use, the GitHub Action, repository map, development | EXTEND: link the new documents |
| `AGENTS.md` | Rules for contributors and agents: product rules, workflow, layout | EXTEND in Phase 3; one phrase is in C3 |
| `CLAUDE.md` | One line, `@AGENTS.md` | KEEP: it already points to `AGENTS.md` |
| `GLOSSARY.md` | CraftRail's vocabulary | CONFLICT — NEEDS REVIEW (C2, C3) |
| `CHANGELOG.md` | Changes per release and unreleased | EXTEND: one entry for this work |
| `ops/legacy-docs-redirect/README.md` | How the archived site's redirect works and is redeployed | KEEP: the runbook will point to it |

### Site pages

| Document | Covers | Proposed action |
|---|---|---|
| `docs/index.md` | Site home page: summary, flow diagram, install, where to read next | EXTEND: link the new pages |
| `docs/adoption.md` | Who CraftRail is for, setup in new and existing projects, reason codes, evidence | CONFLICT — NEEDS REVIEW (C1, C5) |
| `docs/roadmap.md` | Milestones M0 to M8, scope, exit criteria, settled questions | EXTEND: known gaps and technical debt |
| `docs/plans/m1.md` | M1 slices and detailed design decisions | KEEP: record of finished work |
| `docs/plans/m2.md` | M2 slices, results and design decisions | CONFLICT — NEEDS REVIEW (C4, C7) |
| `docs/plans/m3.md` | M3 slices and decisions, in progress | KEEP |

### Decision records

Accepted records are history and are never rewritten to match the code (`AGENTS.md`). At most, one gets a forward note to a newer record.

| Document | Decision | Proposed action |
|---|---|---|
| `docs/adr/README.md` | Index of every decision and its status | EXTEND: how decisions, plans and the changelog together record how the work was done |
| `docs/adr/ADR-002-evidence-gated-acceptance-is-the-core.md` | Evidence-gated acceptance is CraftRail's core | KEEP |
| `docs/adr/ADR-003-verification-status-is-computed.md` | Verification status is computed; humans accept links and waivers | KEEP |
| `docs/adr/ADR-004-evidence-is-fresh-only-at-its-commit.md` | Evidence is fresh only at the commit it ran against | KEEP |
| `docs/adr/ADR-005-craftrail-ships-as-an-installable-cli.md` | CraftRail ships as a versioned, installable CLI | KEEP |
| `docs/adr/ADR-006-acceptance-is-recorded-on-the-protected-branch.md` | A link or waiver is accepted when it is on the protected base branch | KEEP |
| `docs/adr/ADR-007-acceptance-criteria-declare-a-required-verification-level.md` | Each acceptance criterion declares a required verification level | KEEP |
| `docs/adr/ADR-008-links-live-in-spec-files-and-evidence-comes-from-junit.md` | Links and waivers live in spec files; evidence starts with JUnit XML | CONFLICT — NEEDS REVIEW (C3) |
| `docs/adr/ADR-009-failing-outranks-waived-and-levels-form-one-chain.md` | Failing outranks waived; verification levels form one ordered chain | KEEP |
| `docs/adr/ADR-010-craftrail-is-the-verification-loop-for-software-factories.md` | CraftRail is the verification loop for software factories, alongside existing agent workflows | KEEP |
| `docs/adr/ADR-011-craftrail-conventions-stay-its-lifecycle-becomes-a-reference.md` | CraftRail's conventions stay; its lifecycle becomes a reference workflow | KEEP |
| `docs/adr/ADR-012-acceptance-criteria-live-in-craftrail-spec-files.md` | Acceptance criteria live in CraftRail spec files; workflow tools refer to them | KEEP |
| `docs/adr/ADR-013-the-cli-output-is-the-integration-contract.md` | The CLI's exit code and JSON output are the integration contract | KEEP |
| `docs/adr/ADR-014-acceptance-changes-are-flagged-for-human-review.md` | Changes to links or waivers are flagged for human review | KEEP |
| `docs/adr/ADR-015-criteria-links-and-waivers-are-written-as-markdown-in-the-feature-folder.md` | Criteria, links, and waivers are written as Markdown in the feature folder | KEEP |
| `docs/adr/ADR-016-craftrail-ships-as-a-single-static-go-binary.md` | CraftRail ships as a single static Go binary | KEEP |
| `docs/adr/ADR-017-criteria-may-be-written-in-markdown-yaml-or-json.md` | Criteria, links and waivers may be written in Markdown, YAML or JSON | KEEP |
| `docs/adr/ADR-018-requirement-quality-rules-are-deterministic-and-gate-verification.md` | Requirement quality rules are deterministic and gate verification | KEEP |
| `docs/adr/ADR-019-importers-read-criteria-in-place-or-as-pinned-snapshots.md` | Importers read criteria in place or as pinned snapshots | KEEP |
| `docs/adr/ADR-020-ci-computes-the-authoritative-verdict.md` | CI computes the authoritative verdict; local runs are advisory | KEEP |
| `docs/adr/ADR-021-an-optional-independent-reviewer-may-accept-links.md` | An optional independent reviewer may accept links | KEEP |
| `docs/adr/ADR-022-runtime-evidence-is-consumed-not-orchestrated.md` | Runtime evidence is consumed, not orchestrated | KEEP |
| `docs/adr/ADR-023-unverifiable-status-and-new-reason-codes.md` | A sixth status, unverifiable, and new reason codes | KEEP |
| `docs/adr/ADR-024-the-agent-loop-runs-through-thin-optional-adapters.md` | The agent loop runs through thin, optional adapters | KEEP |
| `docs/adr/ADR-025-craftrail-restarts-as-a-fresh-repository.md` | CraftRail restarts as a fresh repository | KEEP |
| `docs/adr/ADR-026-craftrail-is-set-up-by-agents-from-an-agent-first-setup-file.md` | CraftRail is set up by agents from an agent-first setup file | KEEP |
| `docs/adr/ADR-027-criterion-changes-that-can-loosen-a-verdict-are-acceptance-changes.md` | Criterion changes that can loosen a verdict are acceptance changes | KEEP |
| `docs/adr/ADR-028-local-evidence-counts-only-with-a-record-of-its-run.md` | Local evidence counts only with a record of its run | KEEP |

### Specifications and inline documentation

| Document | Covers | Proposed action |
|---|---|---|
| `specs/001-commit-bound-verdict-core/spec.md` | M1's 14 acceptance criteria | CONFLICT — NEEDS REVIEW (C6) |
| `specs/001-commit-bound-verdict-core/verification.md` | Links from those criteria to Go tests | KEEP: changing a link is an acceptance change |
| `schema/feature.schema.json` | Field descriptions of the feature-file format | KEEP: related to C1 |
| `action.yml` | Every input and output of the GitHub Action | KEEP |
| `cmd/craftrail/main.go` | Help text of each command | KEEP |

Every Go package under `internal/` also has a package comment. The new technical document will summarise and point to them.

## Coverage matrix

The governing sources are what a change is checked against: if one changes, review the document in the same pull request.

| Domain | Document | State | Governing sources |
|---|---|---|---|
| 1. Architecture (`architecture`) | `docs/architecture.md` | to create | `cmd/craftrail/main.go`, `internal/status/status.go`, `internal/testrun/testrun.go`, `internal/gitrepo/`, `action.yml` |
| 2. Technical (`technical`) | `docs/technical.md` | to create | `internal/`, `schema/`, `tools/gojunit/`, `go.mod` |
| 3. Functional (`functional`) | `docs/functional.md` | to create | `internal/verdict/`, `internal/acceptance/`, `internal/status/`, `specs/` |
| 4. User journeys (`user-journeys`) | `docs/user-journeys.md` | to create | `cmd/craftrail/main.go`, `internal/status/render.go`, `scripts/action/gate.sh`, `action.yml` |
| 5. User guide (`user-guide`) | `docs/adoption.md` | exists, extend | `cmd/craftrail/main.go`, `internal/feature/`, `internal/featuredir/`, `action.yml` |
| 6. Decisions (`decisions`) | `docs/adr/README.md` | exists, extend | `docs/adr/`, `docs/plans/` |
| 7. Operations (`runbook`) | `docs/runbook.md` | to create | `.github/workflows/`, `scripts/`, `ops/`, `tools/docs/`, `zensical.toml`, `requirements-docs.txt` |
| 8. Roadmap (`roadmap`) | `docs/roadmap.md` | exists, extend | `docs/plans/` |

## Conflicts

Each needs a decision from the project owner before the document is changed.

| ID | What the document says | What the code or repository shows | Recommendation |
|---|---|---|---|
| C1 | `docs/adoption.md`: use `-` in Dependencies for none | `internal/feature/feature.go` rejects an `integration` link without dependencies. Reproduced: exit `2`. The JSON Schema doesn't mention the rule either | Correct the guide: `-` works at every level except `integration` |
| C2 | `GLOSSARY.md`: *unlinked* means no accepted link; *pending* means accepted links exist; *verified* means every accepted link's check passed | `internal/verdict/rules.go`: a criterion with only a `below-level` link is `unlinked`; one with only a proposed link is `pending`; links below the required level are ignored | Correct the three definitions |
| C3 | `docs/adr/ADR-008-links-live-in-spec-files-and-evidence-comes-from-junit.md`, `AGENTS.md` and `GLOSSARY.md`: evidence is tied to a commit **and environment** | `internal/verdict/model.go` and the JSON output hold a commit only. No environment is recorded | Leave the decision as written, and list the missing environment as a known gap |
| C4 | `docs/plans/m2.md`, slice 5, marked done: CODEOWNERS covers `specs/` | There is no CODEOWNERS file. `.github/workflows/ci.yml` explains the alternative used: the gate fails on acceptance changes and the maintainer overrides it | Add a note to the plan that the alternative replaced CODEOWNERS |
| C5 | `docs/adoption.md`: CraftRail doesn't run your tests | True of v0.3.0, which the guide describes. On `main`, `craftrail run` runs the test command | Correct it with the next release, or add an "after v0.3.0" note now |
| C6 | `specs/001-commit-bound-verdict-core/spec.md`: the check is advisory until M2; `AC-011` lists exit codes `0`, `1` and `2` | M2 is released, the gate is required, and exit `3` exists | Update the introduction. Leave `AC-011`, which describes M1 |
| C7 | `docs/plans/m2.md`: the Homebrew tap is an open question, deferred to M3 | `docs/plans/m3.md` and `docs/roadmap.md` defer it to M8 | Add a note pointing to the M3 plan |

## Gaps to record in the roadmap

- Only M1 has a feature file. M2's acceptance rules and `craftrail run` have tests but no acceptance criteria.
- Required artifacts are read but not checked. This is planned for M6.
- There is no linter beyond `gofmt` and `go vet`, no shell-script lint and no pre-commit hook.
