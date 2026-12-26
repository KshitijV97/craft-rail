# CraftRail

**A deterministic verification gate for AI coding agents.**

Agents build the software. CraftRail decides, for each acceptance criterion at each commit, whether real evidence proves it, and tells the agent what's missing when it doesn't. Humans accept which checks count as evidence and which criteria may go unverified. Nothing else gets a vote: not the agent's claim, not a model's opinion.

!!! note "Status: pre-alpha (v0.3.0)"
    v0.3.0 completes M2: `craftrail status` computes a verdict for every criterion at the current commit. On a pull request, it counts only links and waivers already on the protected base branch and flags every acceptance change for a human. The CraftRail GitHub Action makes CI's verdict the merge gate. The verification engine is being built milestone by milestone; see the [roadmap](roadmap.md).

## How it will work

```mermaid
flowchart LR
    A[Agent changes code] --> C[CI runs your tests<br/>JUnit + artifacts]
    C --> S[craftrail status<br/>per criterion, per commit]
    S -->|unproven: reason codes| A
    S -->|all verified or waived| M[Merge]
    H[Human or independent reviewer<br/>accepts links and waivers] -.-> S
```

- **Criteria** live in your repository in Markdown, YAML or JSON, or are read from Spec Kit, OpenSpec and GitHub Issues.
- **Evidence** is JUnit XML from any test runner, including end-to-end runs with screenshots and traces. CraftRail never runs your app.
- **Verdicts** are computed, never typed in: `verified`, `failing`, `pending`, `unlinked`, `waived` or `unverifiable`, each with a reason code an agent can act on.
- **CI is the source of truth.** Local runs give the agent fast, advisory feedback; only the CI verdict for a commit can satisfy the merge gate.
- **Vague criteria are flagged** by deterministic quality rules before anyone writes code.

CraftRail works alongside agent workflow tools such as Spec Kit, OpenSpec, Compound Engineering and Matt Pocock's skills. They plan and build; CraftRail adds a deterministic check.

## Install

From source (Go 1.26 or later):

```bash
go install github.com/KshitijV97/craft-rail/cmd/craftrail@latest
```

Prebuilt binaries for macOS, Linux and Windows are attached to each [GitHub release](https://github.com/KshitijV97/craft-rail/releases), with a `checksums.txt`.

```bash
craftrail --version
```

## Read next

- [Who CraftRail is for, and how to adopt it](adoption.md): whether it fits, and setup in new and existing projects.
- [Guide for coding agents](guide.md): the loop, every status and reason code, and the feature-file forms. `craftrail guide` prints the same text for your version.
- [User journeys](user-journeys.md): what each person or agent does, step by step.
- [How it behaves](functional.md): the rules behind every status and exit code.
- [Architecture](architecture.md) and [technical reference](technical.md): how it is built, and the JSON output.
- [Runbook](runbook.md): CI, releases and common problems.
- [Roadmap](roadmap.md): milestones M0 to M8 and what each must prove.
- [Decisions](adr/README.md): the architecture decision records. Start with [ADR-002](adr/ADR-002-evidence-gated-acceptance-is-the-core.md) and [ADR-025](adr/ADR-025-craftrail-restarts-as-a-fresh-repository.md).
- [Glossary](https://github.com/KshitijV97/craft-rail/blob/main/GLOSSARY.md): CraftRail's vocabulary.
- [Source code](https://github.com/KshitijV97/craft-rail) and [contributor instructions](https://github.com/KshitijV97/craft-rail/blob/main/AGENTS.md).

## History

CraftRail began as a repository template and framework. That version is archived, read-only, at [KshitijV97/craft-rail-framework-archive](https://github.com/KshitijV97/craft-rail-framework-archive); its old documentation site now redirects here. Its decisions carried over; see [ADR-025](adr/ADR-025-craftrail-restarts-as-a-fresh-repository.md).
