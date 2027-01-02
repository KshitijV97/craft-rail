# Technical reference

For people changing CraftRail, or building on its output. The [architecture](architecture.md) page shows how these parts connect, and [how it behaves](functional.md) gives the rules in plain terms.

## Build and dependencies

- Go 1.26 or later (`go.mod`), built with `CGO_ENABLED=0` for releases.
- One dependency: `go.yaml.in/yaml/v3`, pinned at v3.0.6. Ask before adding another (ADR-016).
- `git` must be on `PATH` when CraftRail runs.
- The documentation site needs Python. The binary doesn't.

## Packages

| Package | Responsibility | Main entry points |
|---|---|---|
| `cmd/craftrail` | Flags, help, messages, exit codes. `main` only calls `run` | `run` |
| `internal/status` | Runs `craftrail status` and renders the result | `Run`, `Discover`, `LoadBase`, `Report.JSON`, `Report.Text`, `Report.ExitCode` |
| `internal/verdict` | The status rules, as one pure function | `Compute`, `LevelSatisfies` |
| `internal/acceptance` | Compares a branch's features with the base's | `Compare` |
| `internal/evidence` | Reads JUnit, observes the commit, reads and writes run records | `ReadReports`, `Stamp`, `ObservedCommit`, `Recorded`, `Record` |
| `internal/testrun` | Runs the test command for `craftrail run` | `Run` |
| `internal/feature` | The feature model, its validation, and the Markdown and JSON forms | `ParseMarkdown`, `ParseJSON`, `RenderMarkdown`, `RenderJSON` |
| `internal/feature/yamlform` | The YAML form | `Parse`, `Render` |
| `internal/featuredir` | Finds a folder's form, loads it from disk or memory, writes it | `Detect`, `Load`, `Render`, `Write` |
| `internal/gitrepo` | Runs git read-only | `Run`, `Commit`, `MergeBase`, `Files` |
| `schema` | Embeds the JSON Schema, printed by `craftrail schema` | `Feature` |
| The repository root (`guide.go`) | Embeds `docs/guide.md`, printed by `craftrail guide`. Tests keep it in step with the statuses, reasons, levels and exit codes | `Guide` |
| `tools/gojunit` | Turns `go test -json` into JUnit for CI. Not in the binary | - |

## The JSON output

`craftrail status --format json` prints `craftrail.status/2`. Keys are sorted, and nothing in it depends on the time or the machine.

| Field | Type | Meaning |
|---|---|---|
| `schema` | string | `craftrail.status/2` |
| `commit` | string | `HEAD`, the commit judged |
| `dirty` | boolean | Tracked files differed from `HEAD`, so every result is stale |
| `advisory` | boolean | `false` only with `--ci` |
| `exit_code` | number | The process's exit code: `0`, `1` or `3` |
| `summary` | object | Counts of `failing`, `pending`, `unlinked`, `verified` and `waived` |
| `criteria` | array | One entry per criterion, by feature and then ID |
| `criteria[].key` | string | `<feature>:<criterion>`, also split into `feature` and `criterion` |
| `criteria[].required_level` | string | The level the criterion declares |
| `criteria[].status`, `criteria[].reason` | string | The reason is `null` when verified or waived |
| `criteria[].checks` | array | The checks that explain the status. Never `null` |
| `acceptance.checked` | boolean | Whether `--base` was given |
| `acceptance.base` | object or `null` | `ref` as given, and the merge base's `commit` |
| `acceptance.changes` | array | Each has `kind`, `item`, `key`, `feature`, `criterion`, `check` and `fields` |
| `acceptance.satisfied_if_accepted` | boolean | Whether everything would be satisfied once the branch's links and waivers were accepted |
| `not_adopted` | array | Feature folders without a feature file |
| `warnings` | array | The warnings also printed to standard error |

Exit `2` prints no JSON: the message goes to standard error.

**Versioning.** Adding a field keeps the version. Removing one, changing what one means, or letting one take a new value, such as a new reason code, needs a new version and a changelog entry (ADR-013, ADR-023).

## Feature files

The YAML and JSON forms follow [the schema](https://github.com/KshitijV97/craft-rail/blob/main/schema/feature.schema.json), version `craftrail.feature/1`. A test keeps its fields, patterns and levels in step with the parsers. These rules go beyond the schema:

- An `integration` link must give its dependencies.
- The feature ID must match the folder name.
- Criterion IDs, links and waivers must be unique within the feature, and links and waivers must name a criterion that exists.
- YAML aliases, merge keys, custom tags and unquoted non-strings are rejected.

## Untrusted input

| Input | Protection |
|---|---|
| JUnit reports | 50 MiB cap; DTDs and entities rejected; the commit is never read from the report |
| Feature files | 50 MiB cap; strict parsing with `file:line` errors |
| Base branch files | Read from git objects without a checkout; symbolic links rejected |
| Git configuration | Inherited `GIT_*` variables and global and system configuration are ignored |
| Paths given to `craftrail run` | Tracked files, files inside a git directory and anything that isn't a regular file are never deleted |

Run records are not a security control. An agent can write one by hand; only CI's verdict gates a merge (ADR-028).

## Tests

Tests use the standard `testing` package, mostly as tables, and go through a package's public functions or the CLI's `run`. Those that need git create real temporary repositories. `craftrail run` is tested in `cmd/craftrail/run_test.go`, where the test binary stands in for the test command.

```bash
gofmt -l .
```

```bash
go vet ./...
```

```bash
go test ./...
```

To see CraftRail judge itself, commit first, then run:

```bash
go run ./cmd/craftrail run --junit /tmp/craftrail-junit.xml -- sh -c 'go test -count=1 -json ./... | go run ./tools/gojunit -o /tmp/craftrail-junit.xml'
```

```bash
go run ./cmd/craftrail status --junit /tmp/craftrail-junit.xml --base origin/main
```

`go run` turns every failing exit code into `1`. Build the binary if the exact code matters.

## Keep this page current

It describes `internal/`, `schema/`, `tools/gojunit/` and `go.mod`. Update it when a package, a JSON field, a validation rule or a dependency changes.
