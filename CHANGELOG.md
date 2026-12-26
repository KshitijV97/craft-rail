# Changelog

All notable changes are recorded here. The project follows semantic versioning; before 1.0, a minor version can change the command line and the JSON contract.

## Unreleased

- ADR-028 amends ADR-008, ADR-020 and ADR-022: `craftrail run` will record which commit the tests ran on, and local reports without a matching record will count as stale.
- M3 slice 0: `craftrail run --junit REPORT -- COMMAND` runs your test command and records the commit its reports belong to. It deletes the named reports first, refuses to delete tracked files, and exits with the command's own code.
- **Breaking for local use:** without `--ci`, `craftrail status` counts a report only if `craftrail run` recorded it at `HEAD`. Any other report is `stale`, so a leftover report from an earlier commit no longer verifies anything (issue 26). Run your tests through `craftrail run`. CI verdicts, exit codes and the `craftrail.status/2` contract are unchanged.
- M3 slice 1: `craftrail guide` prints the guide for coding agents and `craftrail schema` prints the JSON Schema for feature files, both embedded in the binary. The guide is also a page on the site.
- Docs: an adoption guide (`docs/adoption.md`) covering who CraftRail is for, setup in new and existing projects, and what counts as evidence.
- Docs: architecture, technical, functional, user-journey and runbook pages, and a manifest (`docs/MANIFEST.md`) mapping each document to the source files behind it. The adoption guide and the agent guide now say that an `integration` link must give its dependencies, and the glossary's statuses match the rules for links below the required level.
- `scripts/verify-docs.sh` checks manifest paths, links and Mermaid diagrams, lists open questions, and warns when a document falls behind its sources. CI runs it, and a pre-commit hook in `.githooks/` runs it with `gofmt` and `go vet`.
- CI: when the arm64 macOS test job never starts, usually because no runner was free, the same steps run on an Intel macOS runner. The first version of this fallback was skipped when it was needed.

## v0.3.0 (2026-12-11): M2, accepted links, waivers and the CI gate

A link or waiver now counts only once it is on the protected base branch. `craftrail status --base` lists every acceptance change and exits `3` when a human's review is all that's left. The CraftRail GitHub Action makes CI's verdict the merge gate, and this repository's `main` requires it. The JSON contract is `craftrail.status/2`.

- M2 slice 1: links and waivers can be proposed. A proposed one never counts toward a status, and a criterion whose only qualifying link is proposed is `pending` with reason `link-unaccepted` (ADR-014, ADR-023). `internal/acceptance` compares a branch's links and waivers with the base's and lists every added, changed or removed one. Nothing calls it yet: `craftrail status --base` arrives in slice 3.
- ADR-027 amends ADR-014: removing an acceptance criterion, or changing its required level or required artifacts, is also an acceptance change, so an agent can't turn a criterion green by weakening or deleting it. `internal/acceptance` reports these; a new or reworded criterion is not flagged.
- M2 slice 2: `status.LoadBase` reads every feature at the merge base of a base ref and `HEAD` straight from git's object store, with nothing checked out or written. A malformed base file is reported as `SHA:specs/folder/file:line`; an unknown ref, a shallow clone without the merge base, and unrelated histories each get a message saying what to do. The git runner moves to `internal/gitrepo`, and feature folders can be loaded from memory as well as from disk.
- M2 slice 3: `craftrail status --base REF` compares links, waivers and criteria with the base at its merge base with `HEAD`. Only links and waivers on the base count, and every acceptance change is listed in the text and JSON output. Exit `3` means the only thing left is a human's review: every criterion would be verified or waived once the changes were accepted. Exit `1` still means work is left, and outranks `3`. The JSON contract is now `craftrail.status/2` (ADR-023), adding the `acceptance` object and the `link-unaccepted` reason.
- M2 slice 4: the CraftRail gate as a GitHub Action (`action.yml` at the repository root). It installs a release after checking the archive against `checksums.txt`, fetches the base with enough history, runs `craftrail status --ci`, writes the job summary and uploads the verdict, the reports and their hashes. It fails the check on exit `1` or `2`; exit `3` passes with a warning unless `fail-on-acceptance-changes` is set. `craftrail status --ci` labels the verdict as CI's (`advisory: false`) and is refused unless `CI=true`. This repository's CI now runs its own action.
- M2 slice 5: `main` is protected, and the required `craftrail gate` check runs the released action (`v0.3.0-rc.1`, a pre-release) with `fail-on-acceptance-changes: true`, so a pull request can't change the gate that judges it. Two demonstration pull requests were blocked: one adding an unaccepted link (exit `3`), one with a failing criterion (exit `1`). The release workflow publishes hyphenated tags as pre-releases.

## v0.2.0 (2026-12-11): M1, commit-bound verdict core

`craftrail status` computes each acceptance criterion's status at the current commit from feature files and JUnit evidence, as text or as the `craftrail.status/1` JSON contract, with exit codes `0`, `1` and `2`. Verdicts are advisory until M2. This repository checks its own M1 criteria with it in CI.

- ADR-026: CraftRail is set up by agents from an agent-first setup file, with a public site, setup commands and a read-only MCP server planned for M3. The repository is now public.
- Docs: documentation site built with Zensical and published to GitHub Pages at <https://kshitijv97.github.io/craft-rail/> by the `docs` workflow; pull requests that touch the docs get a strict build check. The archived repository's site now redirects here.
- M1 slice 1: the verification status rules in Go (`internal/verdict`): levels, outcomes, the five statuses and the reason codes, with `Compute` as one pure function. Ports the archived rules and their tests, and adds the `flaky` reason (ADR-023).
- M1 slice 2: feature files in Markdown, YAML and JSON parse into one model, with malformed input rejected as `file:line` (exit `2`). `craftrail convert` moves a feature between forms. The YAML library is `go.yaml.in/yaml/v3` v3.0.6, confined to `internal/feature/yamlform`.
- M1 slice 3: `internal/evidence` reads JUnit XML reports safely (size cap, no DTDs or entities) and stamps each run with the commit CraftRail observed from git, which is no commit when the working tree differs from `HEAD`, so such results are never fresh. Ports the archived JUnit and git test cases.
- M1 slice 4: `craftrail status` finds the features under `specs/`, reads JUnit reports given with `--junit`, and prints each criterion's status and reason as text or as the `craftrail.status/1` JSON contract (`--format json`). It exits `0` when every criterion is verified or waived, `1` when one isn't, and `2` on invalid input. Local runs are labelled advisory (ADR-020). Two runs give byte-identical output, and a run leaves the repository untouched.
- M1 slice 5: CraftRail checks its own M1 criteria (`specs/001-commit-bound-verdict-core`, 14 criteria linked to the Go tests). A new `dogfood` CI job converts `go test -json` to JUnit with `tools/gojunit` and puts the `craftrail status` verdict in the job summary; it is advisory until M2.

## v0.1.0 (2026-12-11): M0, fresh repository and decisions

- M0: Go module and `craftrail` command skeleton with `--version`, `version` and `help`; exit code `2` for invalid input (ADR-013).
- M0: CI on macOS, Linux and Windows (gofmt, vet, tests, build) and a release dry run; tag-triggered release workflow publishing archives for six platforms with checksums.
- M0: ADR-002 to ADR-015 carried over from the archived repository with supersession notes; ADR-016 to ADR-025 record the decisions of 10–11 December 2026.
- M0: Draft JSON Schema for feature files, an example feature, and the glossary.
