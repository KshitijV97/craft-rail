# User journeys

What each person or agent does with CraftRail, and what they see. The [adoption guide](adoption.md) has the commands and files in full.

## First verdict

A developer tries CraftRail on one feature.

```mermaid
flowchart LR
    A[Install the binary] --> B[Write criteria in<br/>specs/001-name/]
    B --> C[Link criteria to tests]
    C --> D[Commit]
    D --> E[Run the tests<br/>with JUnit output]
    E --> F[craftrail status]
    F -->|reason codes| C
    F -->|exit 0| G[Add the merge gate]
```

Common first obstacles:

- **`stale`**: the work wasn't committed, or, after v0.3.0, the tests weren't run through `craftrail run`.
- **`check-not-found`**: the check's name doesn't match the report. Copy it from there.
- **Exit `2` on an integration link**: its dependencies are missing.

## An agent finishes a change

The agent asks for a verdict before it says the work is done.

```mermaid
sequenceDiagram
    actor H as Human
    participant A as Coding agent
    participant C as craftrail
    H->>A: Build this feature
    A->>A: write code and tests, commit
    A->>C: run the tests and record the commit
    A->>C: status --base origin/main
    C-->>A: exit 1, AC-002 pending, no-evidence
    A->>A: fix, commit
    A->>C: run the tests, then status again
    C-->>A: exit 3, one new link to review
    A->>H: Done, and this link needs your review
```

The agent stops at exit `3`. It can't accept its own link. The [guide for coding agents](guide.md), which `craftrail guide` prints, gives the full loop. Today the agent follows it because `AGENTS.md` says so; a Stop hook that enforces this loop is planned for M3.

## A reviewer accepts a link

```mermaid
flowchart TD
    A[Pull request with<br/>acceptance changes] --> B[Read the list in<br/>the job summary]
    B --> C{Would the test fail if<br/>the criterion weren't met?}
    C -->|no| D[Ask for a better test]
    D --> A
    C -->|yes| E[Approve and merge]
    E --> F[The link is on the base<br/>branch, so it now counts]
```

For a waiver, the question is whether you accept the risk. For a removed or weakened criterion, it is whether the requirement really changed.

## A pull request reaches the gate

| Exit | What the author sees | What happens next |
|---|---|---|
| `0` | The check passes | Merge as usual |
| `1` | The check fails, and the job summary names each unproven criterion and its reason | Fix it and push |
| `2` | The check fails with an invalid-input message | Fix the feature file, report or base |
| `3` | The check passes with a warning, or fails with `fail-on-acceptance-changes: true` | A human reviews the listed changes |

In this repository exit `3` fails the check. The maintainer accepts the changes by overriding it as an admin.

## Bringing in an existing project

```mermaid
flowchart LR
    A[Get JUnit XML from<br/>existing tests] --> B[Pick one upcoming<br/>change]
    B --> C[Write its criteria<br/>and links]
    C --> D[Run the action<br/>without requiring it]
    D --> E[Make the check<br/>required]
    E --> F[Add criteria as<br/>code changes]
```

The gate judges every criterion on every pull request, so add a criterion together with the work that satisfies it.

## Evidence for these journeys

They follow from the commands, the action and the adoption guide, not from observed users.

[NEEDS HUMAN INPUT: has anyone outside this repository used CraftRail, and where did they get stuck?]

## Keep this page current

It describes what `cmd/craftrail/main.go`, `internal/status/render.go`, `scripts/action/gate.sh` and `action.yml` show people. Update it when a command, a message people act on, or the gate's behaviour changes.
