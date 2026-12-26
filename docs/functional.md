# How it behaves

The exact rules CraftRail follows, without the code. What to do about each reason code is in the [guide for coding agents](guide.md#reason-codes). The terms are defined in the [glossary](https://github.com/KshitijV97/craft-rail/blob/main/GLOSSARY.md).

## What it does today

| Command | What it does | Changes anything? |
|---|---|---|
| `craftrail status` | Computes every criterion's status at `HEAD` | No |
| `craftrail run` | Runs your test command and records the commit it tested. Newer than v0.3.0 | Deletes and re-creates the named reports; writes records in the git directory |
| `craftrail convert` | Writes a feature in another form | Only with `--out`, and never over an existing feature file |
| `craftrail guide`, `craftrail schema` | Print the agent guide and the feature-file schema for the installed version. Newer than v0.3.0 | No |
| `craftrail version`, `craftrail help` | Print information | No |

Quality rules, the independent reviewer, artifact checks and importers are planned; see the [roadmap](roadmap.md).

## When a result counts

A test result is evidence only if all of these hold:

1. It belongs to the commit being judged.
2. No tracked file differs from that commit.
3. Outside CI, `craftrail run` recorded the report at that commit.
4. The test wasn't skipped.

Otherwise the result is `stale` or `skipped` and proves nothing.

## When a link counts

A link counts if it is accepted and its level satisfies the criterion's required level:

- `unit`, `component`, `integration`, `acceptance` form a chain, lowest first. The required level or a higher one satisfies it.
- `contract`, `architecture` and `non-functional` need an exact match.

With `--base`, a link or waiver is accepted only if the base branch holds it with every field the same. Without `--base`, all of them count.

## How a status is decided

The first match wins:

```mermaid
flowchart TD
    Start([Criterion]) --> F{Did a counting link's<br/>check fail?}
    F -->|yes| Failing[failing<br/>failed or flaky]
    F -->|no| P{Does a counting link<br/>lack a passing result?}
    P -->|yes| W1{Accepted waiver?}
    W1 -->|yes| Waived[waived]
    W1 -->|no| Pending[pending<br/>check-not-found, no-evidence,<br/>stale or skipped]
    P -->|no| L{Any counting link?}
    L -->|yes| Verified[verified]
    L -->|no| W2{Accepted waiver?}
    W2 -->|yes| Waived
    W2 -->|no| Prop{Proposed link that<br/>would count?}
    Prop -->|yes| Unaccepted[pending<br/>link-unaccepted]
    Prop -->|no| Below{Accepted link below<br/>the required level?}
    Below -->|yes| UnlinkedBelow[unlinked<br/>below-level]
    Below -->|no| Unlinked[unlinked<br/>no-link]
```

Each criterion reports one reason. If several apply, `failed` comes before `flaky`, and pending reasons are reported in the order shown: `check-not-found`, `no-evidence`, `stale`, `skipped`.

- A check that passes and fails at the same commit is `flaky`, and the criterion is `failing`.
- A waiver never hides a failure.
- A failing check on a link that doesn't count changes nothing.

## Acceptance changes

With `--base`, these need a human's review:

| Item | Flagged when |
|---|---|
| Link | Added, removed, or its level or dependencies changed |
| Waiver | Added, removed, or its approver, reason or scope changed |
| Criterion | Removed or renamed, or its required level or required artifacts changed |

These are not flagged: a new criterion, new wording, a new title, a change of form, and a change to a linked test's code.

The base is the point where the branch left it, not its latest commit. Later changes on the base branch don't show up as yours.

## Exit codes

`craftrail status` returns the first that applies:

| Code | When |
|---|---|
| `2` | The input or configuration is invalid; nothing was judged |
| `1` | A criterion would still be unproven even if every proposed link and waiver were accepted |
| `3` | There are acceptance changes, and nothing else is left |
| `0` | Every criterion is verified or waived |

A repository without criteria exits `0` and says that none were found, unless `--base` shows that some were removed.

`craftrail run` returns the test command's own code, or 128 plus the signal number if a signal ended it. It returns `2` if the command can't start, or if it succeeds but a report is missing or can't be recorded.

## Guarantees

The [M1 feature file](https://github.com/KshitijV97/craft-rail/blob/main/specs/001-commit-bound-verdict-core/spec.md) states these as acceptance criteria, and this repository's gate checks them:

- The same inputs give byte-identical output (`AC-008`).
- `craftrail status` changes nothing in the repository (`AC-009`).
- The Markdown, YAML and JSON forms give the same verdict (`AC-010`).

## Keep this page current

It describes `internal/verdict/`, `internal/acceptance/`, `internal/status/` and `specs/`. Update it when a status, reason, exit code or kind of acceptance change is added or changed.
