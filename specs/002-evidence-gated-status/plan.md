# Technical plan: 002 Evidence-gated status

- **Status:** approved
- **Related spec:** [spec.md](spec.md) (approved 2026-12-03)
- **Related decisions:** ADR-003 to ADR-014; [ADR-015](../../docs/adr/ADR-015-criteria-links-and-waivers-are-written-as-markdown-in-the-feature-folder.md) (accepted with this plan, 2026-12-03)

## Proposed solution and alternatives

`craftrail status` is a standard-library Python package with one pure function at its centre:

```text
compute(criteria, accepted_links, waivers, results, head) -> tuple[CriterionStatus, ...]
```

Everything around that function only gathers inputs (spec files, JUnit XML, git) or renders the output (text, JSON, exit code). The rules from ADR-004 and ADR-009 live in one module with no file or process access, so every status rule is checked by fast unit tests, and the input readers are checked by integration tests against real files and a real git repository.

### Where criteria, links, and waivers are written (ADR-015, proposed)

- **Criteria** stay in `spec.md`, in the form feature 002 already uses:

    ```text
    - `AC-003` (required level: `integration`) Given ..., when ..., then ...
    ```

- **Links and waivers** move into `verification.md`, as two Markdown tables under fixed headings. The hand-typed status column is removed (CON-001).

    ```text
    ## Verification links

    | Criterion | Check | Level | Dependencies |
    |---|---|---|---|
    | AC-001 | tests.test_status_rules.RuleTests::test_no_link_is_unlinked | unit | |
    | AC-003 | tests.test_status_git.GitTests::test_old_evidence_is_stale | integration | real: git; simulated: none |

    ## Waivers

    | Criterion | Approver | Reason | Scope |
    |---|---|---|---|
    | AC-012 | @KshitijV97 | Agent-run checks are not ingested in the first version | Until feature 003 |
    ```

- A **check ID** is the JUnit `classname`, `::`, and the JUnit `name`, exactly as the runner writes them. For this repository's tests under pytest that is, for example, `tests.test_scripts.NewFeatureTests::test_cli_success_and_failure` (confirmed against real `pytest --junitxml` output).
- The `Dependencies` column must be filled in for `integration` links (ADR-007) and may be empty otherwise.
- `scripts/validate_docs.py` currently treats any table row whose first cell is an ID as a declaration of that ID, and reports repeats as duplicates. A criterion with two links would fail validation. The validator must stop counting rows under `## Verification links` and `## Waivers` as declarations (TASK-008); `craftrail status` takes over checking those tables.
- A feature takes part only when its `verification.md` has the `## Verification links` heading. Features without it are listed as "not adopted" with a warning and are not judged, so old-format features don't break the run.

Alternatives considered:

| Option | Why not chosen |
|---|---|
| Links and waivers in `verification.json` | Strictest to parse, but a second file per feature that people don't read in review. Markdown tables render on GitHub and parse with the standard library when the headings are fixed. |
| Links and waivers in `spec.md` next to each criterion | The prose spec would change every time a check is renamed, and CODEOWNERS could not tell spec edits from acceptance edits. |
| YAML front matter | Needs a YAML parser, which breaks NFR-001. |

### Where evidence comes from, and how staleness is detected

- `--junit PATH` (repeatable) reads reports produced in this checkout. Every result is stamped with `HEAD` at the moment `craftrail status` runs. If tracked files differ from `HEAD`, those results are marked `stale`, because the tests ran against a tree that is not the commit being judged.
- `--evidence-out PATH` writes the stamped results as a CraftRail evidence file (JSON) to a path the caller picks, outside the repository's tracked files. A CI job can keep it as an artifact.
- `--evidence PATH` (repeatable) reads earlier evidence files. A result whose stamped commit is not `HEAD` is `stale` (AC-003).
- The commit inside an evidence file is one CraftRail wrote, not one the test runner claimed. Anything a JUnit report says about commits (for example in `<properties>`) is ignored. Trust assumption, stated in the docs: evidence is as trustworthy as the CI job that produced it.

### Acceptance changes against a base ref (FR-005, ADR-014)

- `--base REF` finds the merge base with `git merge-base`, then reads every adopted feature's `spec.md` and `verification.md` at that commit with `git show`.
- Links and waivers present at the merge base are accepted. Links and waivers present only in the working tree are proposed and don't count.
- An acceptance change is a link or waiver that was added, removed, or edited. **This plan adds two more cases** that ADR-014 does not name: lowering a criterion's required level, and removing a criterion. Without them an agent could make its own unit test count by editing `(required level: integration)` to `unit`. The required level used for computing is the one at the merge base when the criterion existed there.
- Without `--base`, everything in the working tree counts as accepted. That is correct on the protected branch itself.

### Output contract (ADR-013)

- The default output is a text table, one line per criterion, then the summary and the exit-code meaning.
- `--format json` output has this shape. Keys are sorted, lists are ordered by feature then criterion, and nothing time-based is included, so NFR-002 holds:

    ```json
    {
      "schema": "craftrail.status/1",
      "commit": "<sha>",
      "base": "<sha or null>",
      "exit_code": 1,
      "summary": {"failing": 0, "pending": 2, "unlinked": 5, "verified": 4, "waived": 1},
      "criteria": [
        {"key": "002:AC-001", "feature": "002", "criterion": "AC-001",
         "required_level": "unit", "status": "verified", "reason": null,
         "checks": ["tests.test_status_rules.RuleTests::test_no_link_is_unlinked"]}
      ],
      "acceptance_changes": [],
      "not_adopted": ["000-example-feature"],
      "warnings": []
    }
    ```

- `key` is `feature:criterion`, the identity form proposed in PR #2, because criterion IDs repeat across features.
- `reason` is `null` for `verified` and `waived`. Otherwise it is one code from FR-004.
- The schema version changes only when an existing field changes meaning or disappears. Adding fields doesn't change it.

## Impacted components and interfaces

| Module (under `src/craftrail/`) | Responsibility | Touches |
|---|---|---|
| `status/model.py` | Frozen dataclasses: `Criterion`, `Link`, `Waiver`, `Result`, `CriterionStatus`, `StatusReport` | nothing |
| `status/rules.py` | `compute(...)`: ADR-004 and ADR-009 rules, precedence, one reason code | nothing (pure) |
| `status/specs.py` | Parse criteria from `spec.md` and the two tables from `verification.md`; input errors with file and line | files, or text from git |
| `status/junit.py` | Parse JUnit XML safely; collect pass, fail, error, and skip per check ID across runs and files | files |
| `status/git.py` | `HEAD`, dirty-tree check, merge base, `git show REF:path`, via `subprocess` with fixed arguments | git |
| `status/evidence.py` | Write and read CraftRail evidence files | files |
| `status/report.py` | Text and JSON rendering; exit-code selection (`2` > `1` > `3` > `0`) | nothing |
| `cli.py`, `__main__.py` | `craftrail status` argument parsing; `craftrail --version` | stdout, stderr |

Other repository changes:

- `pyproject.toml` gets packaging metadata and a `craftrail = "craftrail.cli:main"` script. ruff, mypy, and coverage start covering `src/craftrail/status` and `cli.py`.
- `templates/feature/verification.md` and `specs/000-example-feature/verification.md` move to the new format.
- A docs page, "Use `craftrail status`", goes under the adoption guide.

PR #6 (feature 001) also adds packaging metadata and `src/craftrail/`. Whichever of the two lands second rebases onto the other. Coverage is scoped to the `status` package and `cli.py`, so feature 001's untested `knowledge.py` doesn't fail this feature's gate.

## Data and migration

- No stored state. Evidence files are caller-owned artifacts.
- Migration: features adopt the new `verification.md` format one at a time. Feature 002 adopts it first, then feature 001 when PR #6 is revised. Unadopted features are reported and skipped.
- Rollback: remove the CI step. Nothing else depends on the CLI.

## Diagrams

```mermaid
flowchart LR
    S[spec.md<br/>criteria + levels] --> P[specs.py]
    V[verification.md<br/>links + waivers] --> P
    G[git: HEAD, dirty tree,<br/>merge base, files at base] --> P
    G --> R
    J[JUnit XML] --> X[junit.py] --> R
    E[evidence files] --> EV[evidence.py] --> R
    P --> R[rules.compute]
    R --> O[report.py<br/>text / JSON / exit code]
```

## Security and trust boundaries

- JUnit XML, evidence files, and spec files are untrusted. Before parsing, reject any input containing `<!DOCTYPE` or `<!ENTITY`, and cap each input at 50 MB. `xml.etree.ElementTree` is then used without external entity resolution.
- `git` runs through `subprocess.run` with an argument list, never a shell, and refs are passed after `--` where git allows it.
- The CLI writes only to stdout, stderr, and the `--evidence-out` path. It never writes inside the repository's tracked files and makes no network calls (NFR-003). A test asserts that `git status --porcelain` is unchanged after a run.

## Errors, retries, idempotency, and consistency

- Input errors exit `2` with `path:line: message` on stderr. Cases: duplicate criterion ID, a link to an unknown criterion, a waiver missing a field, an unknown level, an `integration` link without dependencies, an unparseable report, no git repository, or no merge base.
- The same check appearing several times at one commit: any failure or error means `failed`. Skipped only when every run was skipped.
- Running twice on the same inputs gives byte-identical output (AC-009).

## Operations and rollout

- Dogfood in this repository's CI. The `quality` job runs the test suite with `--junitxml`, then `python -m craftrail status --junit reports/junit.xml`, with `--base origin/main` on pull requests.
- The CI step fails on exit `1` or `2`. On exit `3` it passes with a warning annotation, because CraftRail has a single maintainer, so a red build for every link change would block all link work. CODEOWNERS on `specs/*/verification.md` and `specs/*/spec.md` records who must accept those changes. Branch protection remains the owner's setting.
- Until feature 002's own criteria are linked, the step runs with `continue-on-error: true`. That is removed in the task that links them.
- Distribution for now is `pipx install git+https://github.com/KshitijV97/craft-rail@<tag>`. Publishing to PyPI is out of scope.

## Test strategy

Each acceptance criterion's required level decides where its test sits.

| AC | Level | Test |
|---|---|---|
| AC-001, 002, 004, 005, 006 | unit | `tests/test_status_rules.py`: table-driven cases against `rules.compute` |
| AC-009 | unit | Run report rendering twice on the same model and compare bytes |
| AC-011 | unit | Import every `craftrail.status` module in a subprocess with `-I -S` and check that only standard-library modules load |
| AC-003, AC-007 | integration (real git) | `tests/test_status_git.py`: build a temporary git repository, commit, run the CLI as a subprocess |
| AC-010 | integration | Malformed spec and report fixtures: exit `2`, message names the file, tree unchanged |
| AC-008 | acceptance | The CI step on this repository, linked in feature 002's `verification.md` once the CI job's JUnit includes a check that runs the CLI end to end |
| AC-012 (FR-008) | acceptance | Waived in the first version (agent-run checks aren't ingested). This is the first real waiver, and it exercises the waiver path |

Tests stay `unittest.TestCase` so they run under both `python -m unittest` and pytest (CODING_STANDARDS.md).

## Resolved while implementing TASK-002

The spec leaves a few cases open. `rules.compute` settles them as below. Each is covered by a test in `tests/test_status_rules.py`. The owner confirmed the three items marked **owner** on 2026-12-03, and the spec's AC-002, AC-005, AC-006, and FR-004 now say the same.

- **`compute` does not take acceptance changes.** The plan's first sketch passed `base_changes`. Accepted-versus-proposed filtering happens before `compute` (TASK-007), and `StatusReport` with `acceptance_changes` and the exit code is built in `report.py` (TASK-006). `compute` returns one `CriterionStatus` per criterion.
- **AC-002 and AC-006 overlap (owner, confirmed).** Both cover "an accepted link whose check has no result in the reports". The rules read them as: `no-evidence` when no results at all were supplied (the spec's "no reports given" edge case); `check-not-found` when results exist but none belongs to this check. A check with results only from other commits is `stale`, not `check-not-found`.
- **A link below the required level (AC-005) leaves the criterion `unlinked`, reason `below-level` (owner, confirmed).** No link counts, so there is nothing to be pending on. A waiver then applies. A failing below-level check does not make the criterion failing, because the link does not count.
- **Several unsatisfied links, several reasons (owner, confirmed).** One reason code is reported: `check-not-found`, then `no-evidence`, then `stale`, then `skipped`. `checks` lists only the checks behind that reason. For `failing` it lists the failed checks, and for `verified` every passing counting check.
- **Waivers.** A waiver turns `unlinked` and `pending` into `waived`. It never changes `failing` or `verified`.
- **Input errors.** Duplicate criterion keys, and links or waivers naming an unknown criterion, raise `ValueError`. The CLI maps these to exit `2` in TASK-006.

## Open decisions

- Approved by the owner on 2026-12-03: ADR-015 (the Markdown table format) and the extension of ADR-014 to required-level lowering and criterion removal.
- Whether `continue-on-error` is removed in this feature or in a follow-up once AC-008 is green for a week.
