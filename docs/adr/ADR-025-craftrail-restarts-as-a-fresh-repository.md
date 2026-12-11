# ADR-025: CraftRail restarts as a fresh repository

- **Status:** accepted; amended by ADR-026
- **Date:** 2026-12-11
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-010](ADR-010-craftrail-is-the-verification-loop-for-software-factories.md), [ADR-011](ADR-011-craftrail-conventions-stay-its-lifecycle-becomes-a-reference.md), [ADR-016](ADR-016-craftrail-ships-as-a-single-static-go-binary.md)

## Context and forces

The original repository combined a template, a nine-step lifecycle, starter documentation and a partly built Python engine. Its product story no longer matched ADR-010. A market review on 10 December 2026 found that popular workflow tools confirm "done" with model-assisted review, and that a deterministic, commit-bound verdict per criterion is open space.

## Decision

- CraftRail continues in a fresh repository, `KshitijV97/craft-rail`, built only around the verification gate.
- The original repository is renamed `craft-rail-framework-archive` and archived read-only.
- Carried over: ADR-002 to ADR-015 (with supersession notes) and the glossary. The archived Python engine and its tests serve as the reference specification.
- Not carried over: the template, the lifecycle and workflow prompts, the starter documentation, the MCP knowledge server, and the Studio and graph-export proposals. ADR-001 is retired.
- First user: solo developers and small teams running coding agents, built so autonomous factories work unchanged.
- License: Apache-2.0. No paid tier until there are users.
- Documentation lives in the repository (README and `docs/`); no hosted site until needed.

## Alternatives considered

- **Prune the original repository.** Not chosen by the project owner.
- **Delete the original repository.** Rejected: its history and decisions remain useful references.

## Consequences

- Positive: one product story, one language, no template baggage.
- Negative / risks: the earlier Python work is rewritten; links to the old repository now point to its archive name.

## Supersedes / superseded by

Supersedes in part [ADR-011](ADR-011-craftrail-conventions-stay-its-lifecycle-becomes-a-reference.md).

Amended by [ADR-026](ADR-026-craftrail-is-set-up-by-agents-from-an-agent-first-setup-file.md): the repository is public, and a public GitHub Pages site hosts the agent setup file and `llms.txt`.
