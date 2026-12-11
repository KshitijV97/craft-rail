# ADR-023: A sixth status, unverifiable, and new reason codes

- **Status:** accepted
- **Date:** 2026-12-11
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-004](ADR-004-evidence-is-fresh-only-at-its-commit.md), [ADR-013](ADR-013-the-cli-output-is-the-integration-contract.md), [ADR-018](ADR-018-requirement-quality-rules-are-deterministic-and-gate-verification.md), [ADR-021](ADR-021-an-optional-independent-reviewer-may-accept-links.md), [ADR-022](ADR-022-runtime-evidence-is-consumed-not-orchestrated.md)

## Context and forces

ADR-004 defines five statuses and ADR-013 seven reason codes. Requirement quality rules, the independent reviewer and required artifacts introduce outcomes that the agent must be able to tell apart in machine-readable output.

## Decision

- A sixth verification status, **unverifiable**: the criterion has a quality error (ADR-018) that no human has waived. It outranks every status except `failing`.
- New reason codes, alongside those in ADR-013:
  - `flaky`: a linked check passed and failed at this commit (status `failing`).
  - `link-unaccepted`: links exist but none is accepted yet.
  - `artifact-missing`: a required artifact is absent or its hash does not match.
  - `quality-error`: the criterion failed a quality rule.
- The JSON contract version increases when these land, as ADR-013 requires.

## Alternatives considered

- **Report quality problems as `pending`.** Rejected: hides why the criterion cannot progress.
- **Treat flaky checks as a separate status.** Rejected: ADR-004 already makes them failing; a reason code is enough to tell the agent to fix the test.

## Consequences

- Positive: agents get a precise next action for each criterion.
- Negative / risks: a larger contract to keep stable.

## Supersedes / superseded by

None. Amends [ADR-004](ADR-004-evidence-is-fresh-only-at-its-commit.md) and [ADR-013](ADR-013-the-cli-output-is-the-integration-contract.md).
