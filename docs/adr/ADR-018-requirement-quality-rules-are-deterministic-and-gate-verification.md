# ADR-018: Requirement quality rules are deterministic and gate verification

- **Status:** accepted
- **Date:** 2026-12-11
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-002](ADR-002-evidence-gated-acceptance-is-the-core.md), [ADR-023](ADR-023-unverifiable-status-and-new-reason-codes.md)

## Context and forces

A vague criterion ("the page loads fast") can be "verified" by any passing test, which is exactly the false "done" CraftRail exists to prevent. ADR-002 left spec authoring to other tools, but criterion quality decides whether verification means anything. ISO/IEC/IEEE 29148 names the characteristics of a good requirement; the standard itself is not freely redistributable.

## Decision

- CraftRail checks each acceptance criterion against deterministic rules mapped to 29148 characteristics, in CraftRail's own wording. Examples:
  - **Unambiguous:** vague terms with no measurable threshold.
  - **Verifiable:** no observable outcome; "should" or "may" instead of "must"; `TBD` or `TBC`.
  - **Singular:** compound criteria that need splitting.
  - **Complete:** a missing actor or trigger, or Given/When/Then with a missing part.
  - **Conforming:** a missing ID or required level.
- Findings are **errors** or **warnings**. An error makes the criterion `unverifiable` (ADR-023): it cannot become verified and the gate fails until it is fixed or a human waives the finding with a reason. Warnings are reported and never block.
- The rules run on import, in `craftrail lint` (for agents right after drafting), and inside `craftrail status`.
- Any model-based suggestion is labelled advisory and never affects the verdict.

## Alternatives considered

- **No quality checks (ADR-002's original scope).** Rejected: a vague criterion makes "verified" meaningless.
- **An LLM judges quality.** Rejected as an authority: not reproducible.
- **Warnings only.** Rejected: an unverifiable criterion would still pass the gate.

## Consequences

- Positive: bad criteria are caught at spec time, when they are cheapest to fix.
- Negative / risks: rule-based checks miss some vagueness and will produce some false positives; the waiver path and rule tuning handle both.

## Supersedes / superseded by

None. Amends [ADR-002](ADR-002-evidence-gated-acceptance-is-the-core.md).
