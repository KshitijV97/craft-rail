# CraftRail

**A deterministic verification gate for AI coding agents.**

Documentation: **<https://kshitijv97.github.io/craft-rail/>**

Agents build the software. CraftRail decides, for each acceptance criterion at each commit, whether real evidence proves it, and tells the agent what's missing when it doesn't. Humans accept which checks count as evidence and which criteria may go unverified. Nothing else gets a vote: not the agent's claim, not a model's opinion.

> **Status: pre-alpha (M0).** Only the command skeleton exists today: `craftrail --version`. The verification engine is being built milestone by milestone; see the [roadmap](docs/roadmap.md).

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

Prebuilt binaries for macOS, Linux and Windows will be attached to each [GitHub release](https://github.com/KshitijV97/craft-rail/releases), with a `checksums.txt`.

```bash
craftrail --version
```

## Repository map

```text
cmd/craftrail/    The CLI entry point
schema/           JSON Schema for feature files (draft) and its Go embedding
examples/         Example feature files
docs/adr/         Architecture decisions (start with ADR-002 and ADR-025)
docs/roadmap.md   Milestones M0 to M8 and their exit criteria
scripts/          Release build script
ops/              Redirect for the archived docs site on Vercel
zensical.toml     Documentation site config and navigation
GLOSSARY.md       CraftRail's vocabulary
```

## Develop

```bash
go vet ./...
```

```bash
go test ./...
```

```bash
scripts/build-release.sh v0.0.0-dev
```

Preview the documentation site (Python 3.10 or later; the site tool is not a dependency of the binary):

```bash
python3 -m venv .venv-docs && .venv-docs/bin/pip install -r requirements-docs.txt && .venv-docs/bin/zensical serve
```

Pages and navigation are listed in `zensical.toml`; a new page in `docs/` must be added to its `nav`. The `docs` workflow publishes `main` to GitHub Pages.

Contributors and coding agents: read [AGENTS.md](AGENTS.md) first.

## History

CraftRail began as a repository template and framework. That version is archived, read-only, at [KshitijV97/craft-rail-framework-archive](https://github.com/KshitijV97/craft-rail-framework-archive). Its decisions carried over; see [ADR-025](docs/adr/ADR-025-craftrail-restarts-as-a-fresh-repository.md).

## License

[Apache-2.0](LICENSE)
