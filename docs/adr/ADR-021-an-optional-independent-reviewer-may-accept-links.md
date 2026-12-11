# ADR-021: An optional independent reviewer may accept links

- **Status:** accepted
- **Date:** 2026-12-11
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-003](ADR-003-verification-status-is-computed.md), [ADR-006](ADR-006-acceptance-is-recorded-on-the-protected-branch.md), [ADR-014](ADR-014-acceptance-changes-are-flagged-for-human-review.md)

## Context and forces

Human acceptance of every link (ADR-003, ADR-006) is the right default, but a software factory with few humans needs another trustworthy path. An agent that writes both a test and its link must not be the one that accepts the link. A model's opinion alone is not reproducible.

## Decision

- Acceptance by a human merging to the protected branch stays the default.
- A project may opt in to an **independent reviewer** that accepts links. The reviewer judges one thing: whether a check actually exercises a criterion. Pass and fail stay deterministic.
- Guardrails:
  - The reviewer runs as a separate identity with no write access to code or tests, and sees only the criterion text, the linked test source and the diff.
  - It must run on a different model or provider from the builder agent. CraftRail warns when they match.
  - It must cite the assertions that cover the criterion. CraftRail checks that each cited assertion exists at the cited file and line in the linked test at this commit; a link without a valid citation is rejected.
  - Every verdict is recorded with the model, prompt version and rationale, so each acceptance is auditable and replayable.
  - Humans can always override. Waivers stay human-only.
- `craftrail review` writes a review packet and runs a configured reviewer command (for example `claude -p` or `codex exec`). CraftRail holds no API keys.
- A naming convention, such as a criterion ID in a test name, only proposes a link; it never accepts one.

## Alternatives considered

- **Humans only.** Not chosen as the only path: blocks factories with few humans.
- **Trust links as written.** Rejected: an agent could verify any criterion with a trivial test.
- **Reviewer opinion without citations.** Rejected: not checkable.

## Consequences

- Positive: factories can run without a human per link while keeping each acceptance checkable.
- Negative / risks: reviewer quality varies by model; the citation check and the recorded verdicts limit and expose that.

## Supersedes / superseded by

None. Amends [ADR-003](ADR-003-verification-status-is-computed.md) and [ADR-006](ADR-006-acceptance-is-recorded-on-the-protected-branch.md).
