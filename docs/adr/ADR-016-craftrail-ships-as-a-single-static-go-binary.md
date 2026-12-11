# ADR-016: CraftRail ships as a single static Go binary

- **Status:** accepted
- **Date:** 2026-12-11
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-005](ADR-005-craftrail-ships-as-an-installable-cli.md), [ADR-013](ADR-013-the-cli-output-is-the-integration-contract.md), [ADR-024](ADR-024-the-agent-loop-runs-through-thin-optional-adapters.md)

## Context and forces

CraftRail runs in two hot paths: at the end of an agent's turn (through a Stop hook) and in every CI job. In both, install friction and start-up time are paid on every run. A Python package needs a Python runtime and an installer such as pipx or uv, and an interpreter start costs roughly 50 to 150 ms. The verdict rules are small and already specified by ADR-002 to ADR-015 and the archived Python engine's tests.

## Decision

- CraftRail is written in Go and ships as one statically linked binary per platform (macOS, Linux and Windows on amd64 and arm64).
- It is distributed through GitHub Releases with checksums, `go install`, Homebrew, and a GitHub Action that downloads the pinned binary.
- The verdict core uses only the Go standard library. The single exception is one maintained YAML library, isolated in a format package that the core never imports (ADR-017).
- Each project pins the CraftRail version it uses, as ADR-005 required.
- The archived Python engine and its tests are the reference specification for the rewrite, not code to port.

## Alternatives considered

- **Python package installed with pipx (ADR-005).** Rejected: needs a runtime, and its start-up cost recurs on every agent turn.
- **npm package.** Rejected: also needs a runtime, and ties distribution to one ecosystem.
- **Rust.** Not chosen: comparable result, but a slower path for a small team and for agent-written code.

## Consequences

- Positive: zero-install CI step, near-instant start-up, one artifact to audit per platform.
- Positive: official Go SDKs exist for MCP and for the major model providers if an adapter ever needs them.
- Negative / risks: the existing Python code is rewritten rather than reused; the contributor pool is somewhat smaller than Python's.

## Supersedes / superseded by

Supersedes [ADR-005](ADR-005-craftrail-ships-as-an-installable-cli.md).
