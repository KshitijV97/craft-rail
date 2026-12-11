# ADR-019: Importers read criteria in place or as pinned snapshots

- **Status:** accepted
- **Date:** 2026-12-11
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-004](ADR-004-evidence-is-fresh-only-at-its-commit.md), [ADR-012](ADR-012-acceptance-criteria-live-in-craftrail-spec-files.md), [ADR-014](ADR-014-acceptance-changes-are-flagged-for-human-review.md), [ADR-018](ADR-018-requirement-quality-rules-are-deterministic-and-gate-verification.md)

## Context and forces

ADR-012 made CraftRail spec files the only home for criteria. In practice teams already write criteria in Spec Kit, OpenSpec, GitHub Issues and Projects, and Jira, and asking them to restate criteria is a large adoption cost. Issue trackers change without a commit, so reading them live would let the same commit get different verdicts on different days.

## Decision

- CraftRail's own format (ADR-017) stays canonical. Accepted links and waivers always live in CraftRail's files.
- Spec Kit and OpenSpec criteria are read **in place** from the repository.
- GitHub Issues and Projects (through the `gh` CLI) and, later, Jira are read by `craftrail import <source>`, a separate, optional command. It writes a **snapshot** into the repository recording the source, item key, fetch time and content hash.
- `craftrail status` reads only files in the repository and never uses the network.
- Re-importing a changed source produces a diff in the snapshot, which counts as an acceptance change (ADR-014).
- Imported criteria go through the quality rules (ADR-018).
- Order: Spec Kit, OpenSpec and GitHub in v1; Jira in v1.1.

## Alternatives considered

- **No importers (ADR-012).** Rejected: high adoption cost for teams that already write criteria elsewhere.
- **Live reads from trackers during status.** Rejected: breaks reproducibility from the commit alone.

## Consequences

- Positive: teams keep writing criteria where they already do.
- Negative / risks: each source format needs its own reader and tests, and trackers often keep criteria in custom fields.

## Supersedes / superseded by

Supersedes [ADR-012](ADR-012-acceptance-criteria-live-in-craftrail-spec-files.md). Amends [ADR-002](ADR-002-evidence-gated-acceptance-is-the-core.md).
