# Roadmap to v1

Agreed on 11 December 2026. The five differentiators land in this order: commit-bound verdicts, accepted links and waivers, independent reviewer, end-to-end evidence, importers. The agent loop comes early so the tool is usable sooner, and requirement quality rules sit alongside. Every milestone ends with this repository gating its own pull requests.

| Milestone | Scope | Exit when | Status |
|---|---|---|---|
| **M0** Fresh repo and decisions | Rename and archive the old repository; create this one. Go module, CI on macOS, Linux and Windows, release pipeline. New ADR set: ADR-002 to ADR-015 carried over, ADR-016 to ADR-025 recorded. Draft JSON Schema for feature files. | `craftrail --version` ships as a downloadable binary from a tagged release; CI green | done (v0.1.0) |
| **M1** Commit-bound verdict core | Feature files in Markdown, YAML and JSON, and `craftrail convert`. JUnit reader, git commit binding, staleness fingerprints. Statuses and reason codes (ADR-004, ADR-013, ADR-023). JSON contract and exit codes. Reference cases ported from the archived Python tests. | Two runs give byte-identical output; the three forms give identical verdicts; the repository reports on itself | done (v0.2.0, [plan](plans/m1.md)) |
| **M2** Accepted links, waivers and the CI gate | Proposed versus accepted links and waivers against the protected base (ADR-006, ADR-014). GitHub Action as a required check; the CI verdict and artifact are authoritative, local runs advisory (ADR-020). | The gate blocks a pull request here that adds an unaccepted link or a failing criterion | done (v0.3.0, [plan](plans/m2.md)) |
| **M3** Agent loop and agent-first setup | `AGENTS.md` snippet for any agent. Claude Code plugin with a skill and an optional Stop hook that fails closed and hands off after 3 blocks (ADR-024). Agent setup file and `llms.txt` on a public GitHub Pages site; checksum-verifying install script; `craftrail guide`, `schema`, `doctor` and `init --agent`; read-only `craftrail mcp` server (ADR-026). | Starting from the published setup file, an agent takes a fresh demo repository to a first advisory verdict with only the owner-labelled human steps; an agent in that repository is sent back with reason codes and fixes the work without help | in progress ([plan](plans/m3.md)) |
| **M4** Requirement quality rules | Deterministic rules mapped to 29148 characteristics; errors versus warnings; the `unverifiable` status and human waivers; `craftrail lint` (ADR-018). | Seeded vague criteria are all caught; no false errors on this repository's own criteria | planned |
| **M5** Independent reviewer | Review packet, configured reviewer command, different-model check, citation check at file and line, verdict log, human override (ADR-021). | A link with no real covering assertion is rejected; a valid one is accepted and replayable | planned |
| **M6** End-to-end evidence | Required artifacts per criterion, presence and hash checks, Playwright and API runner recipes (ADR-022). | An `acceptance`-level criterion passes only with a passing end-to-end result and its artifacts at this commit | planned |
| **M7** Importers and integrations | Spec Kit and OpenSpec read in place; GitHub Issues and Projects snapshots with drift review (ADR-019). Spec Kit extension and Compound Engineering-compatible skill (ADR-024). | A Spec Kit project gets its first verdict without rewriting its specs | planned |
| **M8** v1 validation and release | Run on a real project with an agent building a feature; time install to first verdict; fix what breaks; Homebrew tap (deferred from M3); tag 1.0. The Jira importer starts as v1.1. | At least one false "done" caught in the wild; under 10 minutes from install to first verdict | planned |

## Open questions

Settled in the [M1 plan](plans/m1.md): the YAML library (`go.yaml.in/yaml/v3`) and the YAML and JSON file names (`feature.yaml`, `feature.json`).

Settled in the [M2 plan](plans/m2.md): the GitHub Action lives at this repository's root.

Settled in the [M3 plan](plans/m3.md): the MCP server uses the standard library, and the Homebrew tap is deferred to M8.

Settled on 24 December 2026 by [ADR-028](adr/ADR-028-local-evidence-counts-only-with-a-record-of-its-run.md): a leftover local report must not count as fresh evidence. `craftrail run` is built as the first slice of M3.

## Known gaps and technical debt

Found by comparing the documentation with the code on 25 December 2026. None is scheduled unless a milestone is named.

| Gap | Evidence | Next step |
|---|---|---|
| Evidence records a commit but no environment, though ADR-008 says both | `verdict.Result` and the JSON output have no environment field | [NEEDS HUMAN INPUT: should CraftRail record the environment, or should a new decision drop it from ADR-008?] |
| Only M1 has acceptance criteria. M2's acceptance rules and `craftrail run` are tested but not gated by CraftRail itself | `specs/` holds one feature | [NEEDS HUMAN INPUT: should M2 and M3 behaviour get their own feature files, and in which milestone?] |
| Required artifacts are read but not checked | `craftrail status` warns about each criterion that lists them | M6 |
| `unverifiable`, `artifact-missing` and `quality-error` are in the glossary but never produced | `internal/verdict/model.go` has no constant for them | M4 and M6 |
| The JSON Schema is still labelled a draft, although M1 has shipped | The description in `schema/feature.schema.json` | Decide whether to drop the label |
| The schema doesn't say that an `integration` link needs dependencies | The rule is only in `internal/feature` | Add it to the schema |
| The Intel macOS fallback doesn't start when no arm64 runner is found | Skipped in two CI runs on 25 December 2026 | Fix the condition in `.github/workflows/ci.yml` |
| Go code is checked by `gofmt` and `go vet` only, and shell scripts by nothing | `golangci-lint` with default settings reports 18 findings, 17 of them unchecked errors | Choose a linter configuration, then fix or accept the findings |
