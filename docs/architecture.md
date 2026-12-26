# Architecture

How CraftRail is put together, and what calls what. For the detail of each package, see the [technical reference](technical.md). For why it is built this way, see the [decisions](adr/README.md).

## The system around it

CraftRail is one command-line program. It has no server, database or account. It reads three things: feature files in the repository, git, and JUnit reports from your own test runner.

```mermaid
flowchart LR
    Agent[Coding agent or developer] -->|edits, commits| Repo[(Git repository<br/>code and specs/)]
    Runner[Your test runner] -->|JUnit XML| CLI[craftrail]
    Repo --> CLI
    CLI -->|verdict and exit code| Agent
    CLI -->|verdict in CI| Gate[Required GitHub check]
    Human[Human reviewer] -->|merges links and waivers| Repo
    Gate --> Merge[Merge to main]
    Human --> Merge
```

The verdict path uses no network. The GitHub Action does, to download a release and fetch the base branch, but only before `craftrail status` starts.

## Packages

An arrow means "imports". The verdict rules import no other CraftRail package.

```mermaid
flowchart TD
    CLI[cmd/craftrail] --> Status[internal/status]
    CLI --> TestRun[internal/testrun]
    CLI --> FeatureDir[internal/featuredir]
    CLI --> GitRepo[internal/gitrepo]
    CLI --> Embedded[embedded documents<br/>guide.go and schema]
    Status --> Acceptance[internal/acceptance]
    Status --> Evidence[internal/evidence]
    Status --> FeatureDir
    Status --> Feature[internal/feature]
    Status --> GitRepo
    Status --> Verdict[internal/verdict]
    TestRun --> Evidence
    TestRun --> GitRepo
    Evidence --> GitRepo
    Evidence --> Verdict
    FeatureDir --> Feature
    FeatureDir --> YAML[internal/feature/yamlform]
    YAML --> Feature
    YAML --> Lib([YAML library])
    Acceptance --> Feature
    Feature --> Verdict
```

Four boundaries hold this together:

- **The rules are pure.** `internal/verdict` and `internal/acceptance` read no files, run no processes and use no clock.
- **YAML is isolated.** Only `internal/feature/yamlform` imports the YAML library. A test fails if the feature model or the verdict core does (ADR-016).
- **Git runs in one place.** `internal/gitrepo` starts every git command, with a cleaned environment.
- **One package starts your command.** Only `internal/testrun`, behind `craftrail run`, does. `craftrail status` starts nothing but git (ADR-028).

## How a verdict is computed

This is `craftrail status --base origin/main`:

```mermaid
sequenceDiagram
    participant C as cmd/craftrail
    participant S as internal/status
    participant E as internal/evidence
    participant F as internal/featuredir
    participant G as internal/gitrepo
    participant A as internal/acceptance
    participant V as internal/verdict
    C->>S: Run(options)
    S->>E: ObservedCommit
    E->>G: read HEAD, compare tracked files
    S->>F: load every feature under specs/
    S->>E: ReadReports
    S->>E: Recorded (outside CI only)
    Note over S,E: A report without a run record at HEAD is stale
    S->>G: read base features at the merge base
    S->>A: Compare(base, branch)
    A-->>S: proposed links and waivers, changes
    S->>V: Compute, only accepted links and waivers count
    S->>V: Compute again, as if all were accepted
    S-->>C: report
    C-->>C: print text or JSON, return the exit code
```

The second computation separates "work is left" (exit `1`) from "only a human's review is left" (exit `3`).

## How a test run is recorded

```mermaid
sequenceDiagram
    participant U as Agent or developer
    participant R as craftrail run
    participant T as Your test command
    participant D as Git directory
    U->>R: run --junit REPORT -- COMMAND
    R->>R: read HEAD, check tracked files
    R->>R: delete the old report
    R->>T: start, without a shell
    T-->>R: exit code, new report
    R->>R: read HEAD and tracked files again
    alt clean, and HEAD unchanged
        R->>D: record the commit and the report's hash
    else changed
        R-->>U: warn that nothing was recorded
    end
    R-->>U: the command's own exit code
```

## The merge gate

```mermaid
flowchart TD
    PR[Pull request] --> Tests[Workflow runs the tests<br/>and writes JUnit XML]
    Tests --> Install[install.sh<br/>download release, check SHA-256]
    Install --> GateSh[gate.sh<br/>fetch base, craftrail status --ci]
    GateSh --> Artifact[Upload verdict, reports and hashes]
    Artifact --> Decide{Exit code}
    Decide -->|0| Pass[Check passes]
    Decide -->|3| Review{fail-on-acceptance-changes?}
    Review -->|false| Warn[Check passes with a warning]
    Review -->|true| Fail[Check fails]
    Decide -->|1 or 2| Fail
```

This repository's own gate runs a **released** version of the action, so a pull request can't change the code that judges it.

## What is stored, and where

| Data | Where | Committed |
|---|---|---|
| Criteria, links, waivers | `specs/<feature>/` | Yes |
| Run records | `craftrail/runs/<commit>/<report hash>` in the git directory | No |
| JUnit reports | Wherever your test runner writes them | No; keep them in an ignored folder |
| CI verdict, reports, hashes | The `craftrail-verdict` workflow artifact | No |

A verdict is never stored in the repository (ADR-003, ADR-020).

## Keep this page current

It describes `cmd/craftrail/main.go`, `internal/status/status.go`, `internal/testrun/testrun.go`, `internal/gitrepo/` and `action.yml`. Update it when a package is added, an import direction changes, or the order of steps changes.
