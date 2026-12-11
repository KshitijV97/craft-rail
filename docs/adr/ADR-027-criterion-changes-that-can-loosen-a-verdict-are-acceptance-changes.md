# ADR-027: Criterion changes that can loosen a verdict are acceptance changes

- **Status:** accepted
- **Date:** 2026-12-11
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-006](ADR-006-acceptance-is-recorded-on-the-protected-branch.md), [ADR-007](ADR-007-acceptance-criteria-declare-a-required-verification-level.md), [ADR-014](ADR-014-acceptance-changes-are-flagged-for-human-review.md), [ADR-022](ADR-022-runtime-evidence-is-consumed-not-orchestrated.md)

## Context and forces

ADR-014 flags added, changed or removed verification links and waivers, so a software factory routes them to a human. It does not cover the criteria themselves. Two edits turn a status green without touching a link:

- Lowering a criterion's required level. A criterion that needs `acceptance` and has an accepted `unit` link is `unlinked` with reason `below-level`; changed to require `unit`, it becomes `verified` on the same link.
- Deleting a criterion. A failing criterion disappears, and nothing is failing.

Removing a required artifact (ADR-022) is the same kind of loosening. In a factory that merges its own pull requests, no human sees any of these.

## Decision

- An acceptance change also includes, relative to the base:
  - a removed acceptance criterion, including one whose feature folder is removed or whose ID is renamed;
  - a changed required level, in either direction;
  - a changed set of required artifacts, in either direction.
- These are reported and exit like any other acceptance change: code `3`, under the precedence of ADR-014.
- Not acceptance changes: a new criterion, a changed criterion text, a changed feature title, and the file form (ADR-017). A new criterion can only add work, and wording does not change what counts as evidence.
- Every change to level or artifacts is flagged, not only loosening ones, because the separate kinds of ADR-009 (contract, architecture, non-functional) have no order to call one direction looser.

## Alternatives considered

- **Flag only loosening changes.** Rejected: separate kinds have no order, and a rule that ranks some changes and not others is harder to trust than one that flags them all.
- **Leave criteria to code review and CODEOWNERS.** Rejected: the case ADR-014 exists for is the one where no human reviews the pull request.
- **Flag every edit to a criterion, including wording.** Rejected: wording edits are frequent and do not change what counts as evidence; flagging them would teach people to ignore code `3`.

## Consequences

- Positive: an agent cannot turn a criterion green by weakening or deleting it without a human seeing the change.
- Negative / risks: tightening a criterion also needs a human review. That is rare and cheap compared with missing a loosening.
- Negative / risks: rewording a criterion into a weaker requirement at the same level is not flagged. Requirement quality rules (ADR-018) and review of `specs/` cover it.

## Supersedes / superseded by

None. Amends [ADR-014](ADR-014-acceptance-changes-are-flagged-for-human-review.md).
