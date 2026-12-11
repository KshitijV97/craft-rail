# ADR-024: The agent loop runs through thin, optional adapters

- **Status:** accepted; amended by ADR-026
- **Date:** 2026-12-11
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-010](ADR-010-craftrail-is-the-verification-loop-for-software-factories.md), [ADR-013](ADR-013-the-cli-output-is-the-integration-contract.md), [ADR-020](ADR-020-ci-computes-the-authoritative-verdict.md)

## Context and forces

The loop should feel seamless: an agent should hear "not proven, here's why" before it claims to be done, and a pull request should not merge with unproven criteria. The core must stay agent-neutral.

## Decision

- The core is the CLI and its JSON contract. Everything else is an optional adapter.
- v1 adapters:
  - a GitHub Action that runs CraftRail as a required pull-request check;
  - an `AGENTS.md` snippet any agent can follow: run status, act on reason codes;
  - a Claude Code plugin with a skill and an optional Stop hook.
- The Stop hook **fails closed**. In block mode it blocks every time criteria are unproven and blocks if the CLI is missing or errors. After 3 consecutive blocks (configurable) it stops the agent and hands off to a human with the reasons, instead of letting the turn end as done.
- First workflow integrations: a Spec Kit extension and a Compound Engineering-compatible skill, adding a deterministic check next to their reviews.
- Adapters for other agents follow demand.

## Alternatives considered

- **A plugin for one ecosystem as the product.** Rejected by ADR-010.
- **A Stop hook that gives up after one block.** Rejected: the agent could end its turn with unproven work.

## Consequences

- Positive: agents get feedback inside their own loop; CI enforces it at merge.
- Negative / risks: each adapter tracks a host that changes; adapters stay thin to limit that.

## Supersedes / superseded by

None.

Amended by [ADR-026](ADR-026-craftrail-is-set-up-by-agents-from-an-agent-first-setup-file.md): adds the `craftrail mcp` server and the agent setup commands (`guide`, `schema`, `doctor`, `init --agent`).
