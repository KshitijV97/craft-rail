# ADR-028: Local evidence counts only with a record of its run

- **Status:** proposed
- **Date:** 2026-12-24
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-004](ADR-004-evidence-is-fresh-only-at-its-commit.md), [ADR-008](ADR-008-links-live-in-spec-files-and-evidence-comes-from-junit.md), [ADR-020](ADR-020-ci-computes-the-authoritative-verdict.md), [ADR-022](ADR-022-runtime-evidence-is-consumed-not-orchestrated.md), [ADR-024](ADR-024-the-agent-loop-runs-through-thin-optional-adapters.md), [issue 26](https://github.com/KshitijV97/craft-rail/issues/26)

## Context and forces

ADR-004 says evidence counts only for the commit it ran against. The CLI does not enforce that. `craftrail status` stamps every result with the commit checked out when `status` runs, not when the tests ran. If tracked files match `HEAD`, a report left over from an earlier commit counts as fresh.

So an agent can break something, commit, skip the tests, and get `verified` with exit `0`. The Stop hook planned in ADR-024 would let that turn end as done.

By the time `status` runs, nothing it may trust says when a report was produced:

- The report cannot say, because the run being judged writes it (ADR-008).
- File times cannot say, because the verdict may not depend on clocks, and copying or restoring a file changes them.

The commit has to be observed while the tests run, so something of CraftRail's has to be there at that moment. In CI, the tests and the gate normally share one job on a fresh checkout, so the gap does not normally arise there.

## Decision

### Recording a run

- A new command, `craftrail run --junit REPORT [--junit REPORT]... -- COMMAND [ARG]...`, runs the project's own test command and records which commit it tested.
- In order, it:
  1. reads `HEAD` and whether any tracked file differs from it;
  2. deletes the named reports, so a command that fails before writing one cannot leave an old report to be recorded. It refuses to delete a tracked file or anything that is not a regular file;
  3. runs the command directly, without a shell, passing its output through;
  4. reads `HEAD` and the tracked files again;
  5. writes one record per report, but only if the tree was clean and `HEAD` was the same both times.
- A record is the pair of a commit and the SHA-256 hash of a report's bytes. It holds no time, path or outcome.
- Records live in the worktree's git directory, under `craftrail/runs/`, so they are never committed and never appear in `git status`. `run` removes records for commits other than `HEAD`.
- `run` exits with the command's own exit code, so it can replace the test command in scripts. If the command succeeds but a named report is missing or a record cannot be written, it exits `2`. If the tree is dirty, it warns that nothing was recorded.

### Using the records

- Without `--ci`, `craftrail status` stamps a report's results with `HEAD` only if a record pairs `HEAD` with that report's hash and tracked files match `HEAD`. Otherwise the results carry no commit and count as stale. A warning names each unrecorded report and says to use `craftrail run`.
- With `--ci`, `status` does not consult records and works as it does today. The workflow must produce the reports in the same run, for the same commit, as ADR-020 requires.
- `status` still writes nothing and runs nothing.
- There is no flag to accept an unrecorded report locally.

### What stays the same

- Records are part of the evidence given to `status`. The same repository, reports and records always give byte-identical output.
- The JSON contract stays `craftrail.status/2`, and the exit codes do not change. The existing `stale` reason already means that evidence is not tied to the commit being judged.
- CraftRail still does not start or drive the application, choose which tests to run, or interpret the command. It starts the one command it is given.

## Alternatives considered

- **Warn when a report looks older than `HEAD`.** Rejected: file times are unreliable, and the exit code would still be `0`, which is what an agent or hook acts on.
- **Have the Stop hook delete old reports and run the tests.** Rejected as the fix: it protects only agents that use that hook. The hook can call `craftrail run` instead.
- **Trust a commit or timestamp inside the report.** Rejected by ADR-008.
- **Delete reports from a git `post-commit` hook.** Rejected: it needs installing in every clone, and checkouts and resets move `HEAD` without triggering it.
- **Require records in CI too.** Rejected for now: the action installs CraftRail after the tests have run, and reports may come from several jobs, so every existing workflow would break to close a gap that a fresh checkout already closes.
- **Keep the behaviour and document it.** Rejected: the adoption guide already tells people to rerun the tests, and an agent that skips them is the case CraftRail exists to catch.

## Consequences

- Positive: a leftover report no longer verifies anything locally, whichever agent or hook is used.
- Positive: the test command is written once, in the `craftrail run` call that people, agents and hooks share.
- Negative / risks: this breaks local use. A report produced without `craftrail run` becomes `stale`, so the change needs a minor version, a changelog entry and an updated adoption guide.
- Negative / risks: it is not tamper-proof. An agent can write a record by hand, or wrap a command that only copies an old report. Records stop mistakes and shortcuts, not forgery; only CI's verdict gates a merge (ADR-020).
- Negative / risks: a CI workflow that restores an old report from a cache or an earlier run is still not caught. The documentation must warn against it.
- Negative / risks: an unrecorded failing report is stale, so it no longer outranks a waiver on the same criterion locally. Leaving the report out already has that effect today, and the warning makes it visible.
- Negative / risks: a test command that is a pipeline needs a script or an explicit shell, such as `sh -c`.
- Negative / risks: as today, untracked files are not checked, and neither is a tracked file that changes and is restored while the tests run.

## Supersedes / superseded by

None. If accepted, amends:

- [ADR-008](ADR-008-links-live-in-spec-files-and-evidence-comes-from-junit.md): locally, the commit is observed when the tests run, not when the report is read.
- [ADR-020](ADR-020-ci-computes-the-authoritative-verdict.md): local runs need a record that CI runs do not, so the two no longer use exactly the same rules.
- [ADR-022](ADR-022-runtime-evidence-is-consumed-not-orchestrated.md): CraftRail may start the project's test command when asked to.
