# CraftRail

**A deterministic verification gate for AI coding agents.**

Documentation: **<https://kshitijv97.github.io/craft-rail/>**

Agents build the software. CraftRail decides, for each acceptance criterion at each commit, whether real evidence proves it, and tells the agent what's missing when it doesn't. Humans accept which checks count as evidence and which criteria may go unverified. Nothing else gets a vote: not the agent's claim, not a model's opinion.

> **Status: pre-alpha (v0.3.0, M2 done).** `craftrail status` computes a verdict for every criterion at the current commit. On a pull request, it counts only links and waivers already on the protected base branch and flags every acceptance change for a human. The CraftRail GitHub Action makes CI's verdict the merge gate. The verification engine is being built milestone by milestone; see the [roadmap](docs/roadmap.md).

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

## Who it helps

To decide whether CraftRail fits and set it up in a new or existing project, read the [adoption guide](docs/adoption.md). The [user journeys](docs/user-journeys.md) show the same steps as diagrams.

These are design goals; the milestone that delivers each is in brackets.

### Solo builders

- **Catches false "done".** A criterion counts as proven only with passing evidence at the current commit. Evidence from an older commit goes stale (ADR-004). [M1]
- **Sends the agent back with specifics.** Each unproven criterion carries a reason code, so the agent can fix the work without you stepping in. An optional Claude Code Stop hook keeps the agent working until the criteria pass, and hands off to you after three blocks (ADR-024). [M3]
- **Flags vague criteria before coding starts.** Deterministic quality rules catch fuzzy requirements up front (ADR-018). [M4]
- **Quick to set up.** An agent sets CraftRail up from a published setup file (ADR-026). The v1 target is under 10 minutes from install to first verdict. [M3, M8]
- **Works with your existing tools.** CraftRail reads criteria from Spec Kit, OpenSpec and GitHub Issues where they already are, with no rewrite needed (ADR-019). [M7]

### Teams

- **CI decides.** Only the CI verdict for a commit can satisfy the merge gate, through a required GitHub check. Local runs are advisory (ADR-020). [M2]
- **Humans approve what counts.** Links between criteria and tests, and waivers, take effect only once accepted on the protected branch. This fits branch protection and CODEOWNERS (ADR-006, ADR-014). [M2]
- **A stable contract to build on.** Verdicts are byte-identical across runs, with a versioned JSON output and exit codes (ADR-013). [M1]
- **Optional independent reviewer.** A different model can check that a linked test really covers its criterion, citing file and line. A human can override the result (ADR-021). [M5]
- **End-to-end proof.** A criterion can require a passing Playwright or API run plus its artifacts at that commit (ADR-022). [M6]
- **Any agent, any developer.** The gate judges the evidence, not who or what wrote the code.

## Install

From source (Go 1.26 or later):

```bash
go install github.com/KshitijV97/craft-rail/cmd/craftrail@latest
```

Prebuilt binaries for macOS, Linux and Windows are attached to each [GitHub release](https://github.com/KshitijV97/craft-rail/releases), with a `checksums.txt`.

```bash
craftrail --version
```

## Use

Write each feature's acceptance criteria, links and waivers in `specs/NNN-name/`, as Markdown (`spec.md` and `verification.md`), YAML (`feature.yaml`) or JSON (`feature.json`). Commit your work. Then, from the repository root, run your tests through `craftrail run`, naming the JUnit XML report they write:

```bash
craftrail run --junit reports/junit.xml -- pytest --junit-xml=reports/junit.xml
```

```bash
craftrail status --junit reports/junit.xml
```

`craftrail run` deletes the old report, runs your command, and records in the git directory which commit the new report belongs to. Without that record, a local `craftrail status` treats the report as `stale`, so one left over from an earlier commit can't verify anything (ADR-028). It exits with your command's own code. For a pipeline, use a script or `-- sh -c "..."`. It is newer than v0.3.0, which has no `run` command and counts any report given to it.

It prints each criterion's status, with a reason code when the criterion isn't satisfied. Add `--format json` for the versioned `craftrail.status/2` output that agents and CI read. Results only count when no tracked file differs from `HEAD`. A local run is advisory: CI's verdict for a commit is the merge gate.

On a pull-request branch, add `--base origin/main` (fetched, with enough history to reach where the branch started). Then only links and waivers already on the base count. Any link or waiver the branch adds, changes or removes, and any criterion it removes or gives a different required level or required artifacts, is listed as an acceptance change for a human to review.

Exit codes, highest first: `2` invalid input; `1` a criterion isn't verified or waived, even counting the branch's own links and waivers, so there's work left; `3` the only thing left is a human's review of acceptance changes; `0` every criterion is verified or waived.

For agents, two commands print documents that match the installed version (newer than v0.3.0):

```bash
craftrail guide
```

```bash
craftrail schema
```

`craftrail guide` prints the [guide for coding agents](docs/guide.md): the loop, what to do about each reason code, the feature-file forms, and what only a human may do. `craftrail schema` prints the JSON Schema for `feature.yaml` and `feature.json`.

To move a feature between forms:

```bash
craftrail convert --to yaml specs/001-account-recovery
```

### In GitHub Actions

The CraftRail gate is a GitHub Action in this repository. Run your tests with JUnit output, then:

```yaml
- uses: actions/checkout@v5
- run: ./run-tests --junit-out "$RUNNER_TEMP/junit.xml" # your test command
- uses: KshitijV97/craft-rail@v0.3.0 # a release tag; the first release with the action is v0.3.0
  with:
    junit: ${{ runner.temp }}/junit.xml
```

The action runs `craftrail status --ci`, which doesn't need `craftrail run`: it trusts the workflow to produce the reports in the same run. Never restore them from a cache or an earlier run.

On a pull request it compares with `origin/<base branch>`, fetching the history it needs. Then it:

- installs the release binary after checking it against the release's `checksums.txt`;
- runs `craftrail status --ci` on your reports and writes the verdict to the job summary;
- uploads the JSON verdict, the reports and their SHA-256 hashes as the `craftrail-verdict` artifact.

The check fails on exit `1` (work left) and `2` (invalid input). On exit `3` it passes with a warning, because acceptance changes need a human, not more work. Have CODEOWNERS require review of `specs/`, or set `fail-on-acceptance-changes: true` if nothing else routes those pull requests to a person. See [`action.yml`](action.yml) for every input and output.

## Repository map

```text
cmd/craftrail/    The CLI entry point
internal/         Feature files in three forms, JUnit evidence and run records, the test runner behind craftrail run, read-only git, acceptance against the base, and the verdict rules
schema/           JSON Schema for feature files (draft) and its Go embedding
examples/         Example feature files
specs/            This repository's own feature files, checked by craftrail status in CI
docs/guide.md     The guide for coding agents; guide.go embeds it for craftrail guide
docs/MANIFEST.md  Which document covers what, and the source files behind it
docs/adr/         Architecture decisions (start with ADR-002 and ADR-025)
docs/roadmap.md   Milestones M0 to M8 and their exit criteria
action.yml        The CraftRail gate as a GitHub Action
scripts/          Release build script, documentation check, and the action's install and gate scripts
.githooks/        Pre-commit hook
ops/              Redirect for the archived docs site on Vercel
tools/docs/       Markdown extension for the documentation site, and the documentation check
tools/gojunit/    Converts go test -json to JUnit for CI
zensical.toml     Documentation site config and navigation
GLOSSARY.md       CraftRail's vocabulary
```

## Develop

Start with the [architecture](docs/architecture.md), the [technical reference](docs/technical.md) and [how it behaves](docs/functional.md). Releases and CI are in the [runbook](docs/runbook.md). [`docs/MANIFEST.md`](docs/MANIFEST.md) lists every document.

Turn on the pre-commit hook once per clone. It runs `gofmt`, `go vet` and the documentation check:

```bash
git config core.hooksPath .githooks
```

```bash
go vet ./...
```

```bash
go test ./...
```

```bash
scripts/verify-docs.sh
```

```bash
scripts/build-release.sh v0.0.0-dev
```

Preview the documentation site (Python 3.10 or later; the site tool is not a dependency of the binary):

```bash
python3 -m venv .venv-docs && .venv-docs/bin/pip install -r requirements-docs.txt && PYTHONPATH=tools/docs .venv-docs/bin/zensical serve
```

Pages and navigation are listed in `zensical.toml`; a new page in `docs/` must be added to its `nav`. The site shows decisions by title rather than ADR number, through a small Markdown extension in `tools/docs/`; the Markdown files themselves keep their numbers. The `docs` workflow publishes `main` to GitHub Pages.

Contributors and coding agents: read [AGENTS.md](AGENTS.md) first.

## History

CraftRail began as a repository template and framework. That version is archived, read-only, at [KshitijV97/craft-rail-framework-archive](https://github.com/KshitijV97/craft-rail-framework-archive). Its decisions carried over; see [ADR-025](docs/adr/ADR-025-craftrail-restarts-as-a-fresh-repository.md).

## License

[Apache-2.0](LICENSE)
