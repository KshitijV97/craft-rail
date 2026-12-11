# ADR-026: CraftRail is set up by agents from an agent-first setup file

- **Status:** accepted
- **Date:** 2026-12-11
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-016](ADR-016-craftrail-ships-as-a-single-static-go-binary.md), [ADR-021](ADR-021-an-optional-independent-reviewer-may-accept-links.md), [ADR-024](ADR-024-the-agent-loop-runs-through-thin-optional-adapters.md), [ADR-025](ADR-025-craftrail-restarts-as-a-fresh-repository.md), the project owner's post [Hand your coding agent the setup doc, keep the keys yourself](https://kshitijv.vercel.app/blog/agent-first-tool-setup)

## Context and forces

A user's first contact with CraftRail will often be their coding agent reading its docs. The agent-first setup pattern hands the agent a setup file written for it: the agent does the safe, reversible work, hands the human the steps that need their hands, and finishes with a harmless first job that proves the loop works. CraftRail needs no service account or API key of its own (ADR-021), so the pattern fits with few human steps. A private repository would block it: outside agents could not download releases or run `go install`, and GitHub Pages on a private repository needs a paid plan.

## Decision

- **The repository is public.** Releases and `go install` work for anyone.
- **A setup file for agents.** `agent-setup.md` and an `llms.txt` index are published on a public GitHub Pages site served from this repository, at a stable URL with one copy per release and a `latest` alias.
- **Every step has an owner and a reason.**
  - Human: install the binary (it runs remote code), turn on branch protection, CODEOWNERS and the required check (repository security settings), and restart the agent after adding a plugin or MCP server.
  - Agent: everything else. It scans the repository for test runners, CI and Spec Kit or OpenSpec files, asks which features to cover before assuming, writes the first feature file, installs the instruction template, and proposes CI changes as a pull request.
- **An inspectable install.** A versioned install script that verifies release checksums and ends by printing the next command (`craftrail doctor`), with Homebrew and `go install` as alternatives. The setup file tells agents never to pipe a remote script into a shell themselves.
- **Docs as tools.** The binary embeds its own guide and schema, so agents learn the format of the version they run, not one from their training data:
  - `craftrail guide`: the current agent guide.
  - `craftrail schema`: the feature-file schema.
  - `craftrail doctor`: version, repository, features found, CI wiring and, where the `gh` CLI is signed in, branch protection.
  - `craftrail init --agent`: writes the `AGENTS.md` snippet or skill so future sessions follow the process. Safe to re-run.
- **An MCP server.** `craftrail mcp` serves the same guide, schema, doctor and status as read-only MCP tools over stdio. It is an optional adapter and ships in M3 alongside the CLI commands.
- **A harmless first job.** Setup ends with a read-only, advisory `craftrail status` run that proves the loop before anything gates a merge.
- **Keys stay with the human.** CraftRail holds no credentials. GitHub access goes through the human's own `gh` sign-in, and the independent reviewer runs through the human's own agent CLI.

## Alternatives considered

- **A human-only "Getting started" page.** Rejected: agents follow an explicit instruction set more faithfully, and the human steps get a stated reason.
- **CLI only, no MCP.** Not chosen: the project owner wants MCP; it is kept read-only and optional so the CLI contract stays primary (ADR-013).
- **A separate public repository for the site.** Not needed once this repository is public.

## Consequences

- Positive: an agent can take a project from "never heard of CraftRail" to a first advisory verdict with three or four human actions, each with a stated reason.
- Negative / risks: the setup file, guide and MCP tools must stay in step with each release; embedding them in the binary and versioning the site limit drift.
- Open: whether the MCP adapter uses the official Go MCP SDK (a second isolated dependency, which would amend ADR-016) or a standard-library implementation of the stdio protocol.

## Supersedes / superseded by

None. Amends [ADR-024](ADR-024-the-agent-loop-runs-through-thin-optional-adapters.md) (adds MCP and the setup commands) and [ADR-025](ADR-025-craftrail-restarts-as-a-fresh-repository.md) (adds a public site and makes the repository public).
