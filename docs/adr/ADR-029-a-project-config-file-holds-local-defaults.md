# ADR-029: A project config file holds local defaults, and CI ignores it

- **Status:** proposed
- **Date:** 2026-12-26
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-016](ADR-016-craftrail-ships-as-a-single-static-go-binary.md), [ADR-017](ADR-017-criteria-may-be-written-in-markdown-yaml-or-json.md), [ADR-020](ADR-020-ci-computes-the-authoritative-verdict.md), [ADR-024](ADR-024-the-agent-loop-runs-through-thin-optional-adapters.md), [ADR-026](ADR-026-craftrail-is-set-up-by-agents-from-an-agent-first-setup-file.md), [ADR-028](ADR-028-local-evidence-counts-only-with-a-record-of-its-run.md)

## Context and forces

Every local caller has to know where the project's JUnit reports are and which branch to compare with. That is people, agents, the Stop hook (ADR-024) and the MCP server (ADR-026). Today each one repeats `--junit` and `--base`. If a caller leaves out `--base`, every link and waiver counts, accepted or not. The Stop hook also needs its block limit from somewhere.

A file in the repository can hold these once. But the agent being judged can edit that file. Pointing the base at its own branch would hide its acceptance changes, and leaving out a report would hide the results in it. So the file may make local runs easier, but it must not be able to change the verdict that gates a merge.

## Decision

### The file

- An optional `craftrail.yaml` at the repository root:

    ```yaml
    schemaVersion: craftrail.config/1
    junit:
      - reports/junit.xml
    base: origin/main
    stopHook:
      maxBlocks: 3
    ```

- `schemaVersion` is required. Everything else is optional:
  - `junit`: where the reports are, relative to the repository root.
  - `base`: the ref to compare links, waivers and criteria with.
  - `stopHook.maxBlocks`: how many times in a row the Stop hook blocks before it hands off to a human, from 1 to 10. The default is 3. No value turns the hook off.
- It is read as strictly as a feature file. An unknown field, a wrong type or a second document is invalid input: exit `2`, with file and line. A `craftrail.yml` is refused with a message giving the right name.
- The YAML library stays in its one package (ADR-016). The command line turns the file into options before it calls the verdict code, which never reads the file.

### Who uses it

- `craftrail status` without `--ci`, `craftrail run`, `craftrail doctor`, the Stop hook and the MCP server use it.
- **`craftrail status --ci` does not read it at all.** The CI verdict takes its reports and base only from the workflow, so a pull request cannot change its own gate by editing this file.
- Flags win, one setting at a time. Any `--junit` replaces the whole `junit` list. `--base ""` means no base.
- Without the file, every command works as it does today.

### Report patterns

- A `junit` entry uses `/` as its separator and ends in `.xml`. It may not be absolute or contain `..`.
- `*`, `?` and `[...]` match within one folder name or file name. `**` on its own matches any number of folders. Matching skips `.git` and does not follow symbolic links. Matches are sorted, and each file is read once.
- In `status`, an entry that matches nothing gives a warning, not an error, because the tests may not have run yet. A missing report named with `--junit` is still an error.
- In `run`, every entry must match a report after the command, or the run fails as in ADR-028. To run one suite of several, name its report with `--junit`.
- `run` deletes old reports before it starts, and a pattern can match more than its author meant. So for files found through `craftrail.yaml`, `run` also refuses to start if one is not a JUnit report, judged by its root element. The refusals of ADR-028 still apply, and nothing is deleted unless every file passes.

### What is left out

- **The test command.** It stays in the project's agent instructions, and callers pass it to `craftrail run` after `--`. A repository file does not decide what CraftRail executes.
- **Anything that changes the rules**, such as ignoring a feature, relaxing a level or accepting stale evidence.

## Alternatives considered

- **Flags only.** Rejected: every adapter and agent has to repeat them, and forgetting `--base` quietly counts unaccepted links.
- **Let CI read the file from the pull request.** Rejected: the change under review could then alter its own gate.
- **Let CI read the file from the base branch.** Rejected for now: it is safe, but the action's inputs already hold these values, and one source for CI is easier to audit.
- **Environment variables.** Rejected: they differ between machines and sessions, and nobody reviews them.
- **Put the settings in `AGENTS.md`.** Rejected: that is prose for agents, not something to parse.
- **JSON or TOML.** Rejected: JSON has no comments, and TOML needs a second library.
- **Store the test command, so that `craftrail run` needs no arguments.** Rejected for now: it is convenient, but it adds a way to run commands from a file. It can be added later without breaking the format.

## Consequences

- Positive: agents, hooks and people use the same reports and base without repeating them.
- Positive: with `base` set, a local run shows unaccepted links by default, so it is closer to what CI will say.
- Negative / risks: an agent can still edit the file to make a local verdict look better. The output names the base it used, and CI ignores the file, so the gate is not affected.
- Negative / risks: the reports and base are written twice, once here and once in the workflow. `craftrail doctor` should report when they differ, where it can tell.
- Negative / risks: adding `base` can change a local exit code from `0` to `3`. That is the intended warning, and it happens only in projects that add the file.
- Negative / risks: an uncommitted, untracked `craftrail.yaml` still takes effect locally. `craftrail doctor` reports it.

## Supersedes / superseded by

None. If accepted, amends [ADR-028](ADR-028-local-evidence-counts-only-with-a-record-of-its-run.md): the reports `craftrail run` deletes and records may come from `craftrail.yaml`, with the extra check above.
