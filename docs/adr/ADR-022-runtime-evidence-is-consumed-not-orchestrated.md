# ADR-022: Runtime evidence is consumed, not orchestrated

- **Status:** accepted; amended by ADR-028
- **Date:** 2026-12-11
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-007](ADR-007-acceptance-criteria-declare-a-required-verification-level.md), [ADR-008](ADR-008-links-live-in-spec-files-and-evidence-comes-from-junit.md), [ADR-009](ADR-009-failing-outranks-waived-and-levels-form-one-chain.md)

## Context and forces

"The software works as specified" is stronger than "the unit tests passed". End-to-end checks against the running application give that evidence, but starting applications differs for every stack, and owning that would put environment problems inside the deterministic core.

## Decision

- CraftRail never starts or drives the application. The project's own runners (for example Playwright or an HTTP test suite) run against the app and emit JUnit plus attachments such as screenshots, traces and HTTP logs.
- A criterion may declare **required artifacts**. A check satisfies it only if it passed at this commit and the required artifacts exist and match their recorded hashes.
- The end-to-end level is ADR-009's `acceptance` level, the top of the ordered chain. The vocabulary of ADR-007 and ADR-009 is unchanged.
- CraftRail ships tested recipes for Playwright and for an HTTP or API runner.
- ADR-004's flaky rule applies unchanged: a check that both passed and failed at one commit is failing.

## Alternatives considered

- **CraftRail boots the app and runs checks.** Rejected: owns every stack's start-up and environment, and the determinism promise fails there.
- **Unit-level evidence only.** Rejected: does not show that the software works.

## Consequences

- Positive: runtime evidence becomes deterministic and commit-bound.
- Negative / risks: end-to-end checks flake more often, so the `flaky` reason code (ADR-023) will appear more; that is intended.

## Supersedes / superseded by

None.

Amended by [ADR-028](ADR-028-local-evidence-counts-only-with-a-record-of-its-run.md): CraftRail may start the project's test command when asked to, through `craftrail run`; it still never starts or drives the application.
