# CraftRail repository instructions

These instructions apply to every contributor and coding agent. They are agent-neutral; any agent-specific file (such as `CLAUDE.md`) only points here.

## What this repository is

CraftRail is a deterministic verification gate for AI coding agents: a single Go binary that decides, per acceptance criterion and per commit, whether real evidence proves the criterion. Read `README.md`, `GLOSSARY.md` and the relevant ADRs in `docs/adr/` before substantial work. `docs/roadmap.md` says which milestone is in progress and what is in scope.

## Rules that protect the product

- **Determinism.** The verdict must depend only on the repository at a commit and the evidence given to it: the report files and, outside CI, the run records `craftrail run` left in the git directory (ADR-028). No network access, clocks, randomness or environment-dependent behaviour in the verdict path. Two runs on the same inputs produce byte-identical output.
- **Standard library only in the core.** The single allowed dependency is one pinned YAML library, isolated in a format package the verdict core never imports (ADR-016, ADR-017). Ask before adding any other dependency.
- **Nothing is trusted from the agent.** Status is computed, never stored (ADR-003). Only `craftrail run` starts a command it is given; `status` never does (ADR-028). Commit and environment come from git and the run, never from a report file (ADR-008). Local verdicts are advisory (ADR-020).
- **Accepted ADRs are historical records.** Never edit an accepted decision to match the code. Propose a new ADR that supersedes or amends it, and add a forward note to the old one.
- **The JSON output and exit codes are a contract** (ADR-013). Changing them needs a version bump and a changelog entry.

## How to work

- Stay within the current milestone's scope. Surface ambiguity or a conflict with an ADR before coding.
- Work in small, reviewable pull requests from a branch; never commit to `main` directly.
- Every behaviour change comes with tests. Prefer table-driven tests and test through the CLI's `run` function or a package's public API.
- Before opening a pull request, run and report:
  - `gofmt -l .` (must print nothing)
  - `go vet ./...`
  - `go test ./...`
  - `./scripts/verify-docs.sh`
- Report exact commands and outcomes. Never claim a check passed that you did not run.
- Update `GLOSSARY.md`, the ADR index, `docs/roadmap.md` and `CHANGELOG.md` when a change affects them.

## Documentation & Context Protocol

This applies to every agent and tool, whichever one you are.

1. **Before a change,** read `docs/MANIFEST.md`. Its coverage matrix says which document covers what. Read the ones for the area you are changing.
2. **After a change,** check the matrix again. If a file you changed is listed as a governing source, update that document in the same pull request, or say in the pull request why it is still accurate. If you add a document, add it to the manifest, and to `nav` in `zensical.toml` if it is in `docs/`.
3. **Never delete or rewrite what a person wrote** to make it shorter or tidier. Add to it, or correct what is wrong. Accepted ADRs follow the stricter rule above.
4. **Don't guess.** Base every technical claim on the code, tests, configuration or git history. For anything the repository can't tell you, write `[NEEDS HUMAN INPUT: <specific question>]`.
5. **Draw diagrams in Mermaid.**
6. **Before finishing,** run `./scripts/verify-docs.sh`. Fix every error, and deal with every warning as in step 2.

## Layout

- `cmd/craftrail/`: CLI entry point; keep `main` thin and logic in `run`.
- `internal/`: packages that are not a public API (added from M1).
- `schema/`: JSON Schema for feature files, embedded for the binary.
- `examples/`: example feature files used by tests and docs.
- `specs/`: this repository's own feature files. CI checks them with `craftrail status`; when a change adds or alters behaviour covered by a criterion, keep its links accurate. Never edit a link or waiver to make a verdict pass.
- `main` is protected: merging needs a pull request and a passing `craftrail gate` check, which runs the released action pinned in `.github/workflows/ci.yml`. A pull request that adds, changes or removes a link or waiver, or removes or re-levels a criterion, fails that check with exit 3 until the maintainer accepts it by overriding as an admin. Say so in the pull request; don't try to get around it.
- CI tests macOS on arm64 (`macos-latest`). If GitHub cancels that job, usually because no runner was free, `test (macos-26-intel, fallback)` runs the same steps on Intel. The arm64 check stays red; a passing fallback shows macOS works on Intel only, so re-run the arm64 job when runners are free.
- `tools/`: CI and documentation helpers (`tools/gojunit` turns `go test -json` into JUnit), not part of the binary. `tools/docs/verify_docs.py` is the check behind `scripts/verify-docs.sh`.
- `.githooks/`: the pre-commit hook; turn it on with `git config core.hooksPath .githooks`.
- `docs/MANIFEST.md`: which document covers what, and the source files that govern it.
- `docs/guide.md`: the guide for coding agents, embedded by `guide.go` and printed by `craftrail guide`. A new status, reason code, level or exit code must be added there; a test checks it. Don't name ADRs in it, because the site rewrites their numbers.
- `docs/adr/`: decisions. `docs/roadmap.md`: milestones.

## Issues

Issues are tracked in GitHub Issues for `KshitijV97/craft-rail` through the `gh` CLI.
