# ADR-015: Criteria, links, and waivers are written as Markdown in the feature folder

- **Status:** accepted; superseded in part by ADR-017
- **Date:** 2026-12-03
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-007](ADR-007-acceptance-criteria-declare-a-required-verification-level.md), [ADR-008](ADR-008-links-live-in-spec-files-and-evidence-comes-from-junit.md), [ADR-012](ADR-012-acceptance-criteria-live-in-craftrail-spec-files.md), [ADR-014](ADR-014-acceptance-changes-are-flagged-for-human-review.md), feature 002 plan

## Context and forces

ADR-008 and ADR-012 put criteria, links, and waivers in spec files but left the syntax open. The format has to stay readable in review, parse with the Python standard library (no YAML), let CODEOWNERS cover acceptance edits, and survive copying between projects. Every adopter will write it, so changing it later is expensive.

## Decision

- Each acceptance criterion is a bullet in `spec.md`: `` - `AC-NNN` (required level: `LEVEL`) Given ..., when ..., then ... ``.
- Links and waivers are two Markdown tables in the same feature's `verification.md`, under the headings `## Verification links` (`Criterion | Check | Level | Dependencies`) and `## Waivers` (`Criterion | Approver | Reason | Scope`).
- A check is named `<JUnit classname>::<JUnit name>`.
- `verification.md` no longer carries a hand-typed status column.
- A feature without the `## Verification links` heading has not adopted the format. It is reported and skipped, not judged.
- Lowering a criterion's required level, and removing a criterion, count as acceptance changes alongside link and waiver edits.

## Alternatives considered

- **`verification.json` per feature.** Not chosen: precise, but a second file reviewers skip.
- **Links inline in `spec.md`.** Not chosen: mixes prose edits with acceptance edits.
- **YAML front matter.** Rejected: needs a third-party parser in the core.

## Consequences

- Positive: one human-readable file per feature holds everything a reviewer must accept.
- Negative / risks: Markdown tables are easy to break by hand. The CLI must reject malformed rows with file and line (exit `2`), not guess.
- Negative / risks: existing features need a one-time migration of `verification.md`.

## Supersedes / superseded by

None. Extends ADR-014's definition of an acceptance change.

Superseded in part by [ADR-017](ADR-017-criteria-may-be-written-in-markdown-yaml-or-json.md): the Markdown syntax here remains the Markdown form, and YAML and JSON forms are now allowed too.
