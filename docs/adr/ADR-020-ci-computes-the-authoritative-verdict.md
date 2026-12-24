# ADR-020: CI computes the authoritative verdict; local runs are advisory

- **Status:** accepted; amended by ADR-028
- **Date:** 2026-12-11
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-004](ADR-004-evidence-is-fresh-only-at-its-commit.md), [ADR-008](ADR-008-links-live-in-spec-files-and-evidence-comes-from-junit.md), [ADR-014](ADR-014-acceptance-changes-are-flagged-for-human-review.md)

## Context and forces

An agent can write any file in the repository, so an evidence or verdict file committed to the repository can be forged. Storing evidence per commit in Git would also churn history.

## Decision

- The authoritative verdict is computed in CI, from JUnit results produced by that CI run, for that commit SHA. It is published as the pull-request check and as a CI artifact holding the JSON verdict, evidence hashes and attachments.
- Local runs, including the agent loop and the Stop hook, use the same rules but are labelled `advisory`. An advisory verdict never satisfies the merge gate.
- No evidence or verdict files are committed. The repository holds criteria, accepted links, waivers and import snapshots only.

## Alternatives considered

- **Committed evidence files.** Rejected: forgeable by the agent being judged, and noisy in history.
- **Signed local evidence.** Rejected for now: key management is heavy; CI already provides an independent runner.

## Consequences

- Positive: the only verdict that gates a merge comes from a run the agent does not control.
- Negative / risks: depends on the project's CI and branch protection being set up; CraftRail documents the setup and can check for it.

## Supersedes / superseded by

None.

Amended by [ADR-028](ADR-028-local-evidence-counts-only-with-a-record-of-its-run.md): local runs count a report only if `craftrail run` recorded it at the commit; CI runs do not need a record.
