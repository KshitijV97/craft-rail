# M1: commit-bound verdict core

CraftRail's first milestone: `craftrail status` computes each acceptance criterion's status for the current commit, from feature files and JUnit results, with a versioned JSON contract and exit codes. The scope, slices and decisions are in the [M1 plan](../../docs/plans/m1.md). This feature holds M1's own acceptance criteria, and CI checks them with CraftRail on every pull request. Until M2 makes CI's verdict authoritative, that check is advisory.

## Acceptance criteria

- `AC-001` (required level: `unit`) Given accepted links, results and waivers, when each criterion's status is computed, then it gets the status and reason the rules of ADR-004, ADR-009 and ADR-023 give, as the archived Python rules did.
- `AC-002` (required level: `unit`) Given a linked check that both passed and failed at the commit, when status is computed, then the criterion is `failing` with reason `flaky`, and a genuine failure of another linked check outranks it with reason `failed`.
- `AC-003` (required level: `unit`) Given a malformed feature file in Markdown, YAML or JSON, when it is read, then it is rejected with the file and line of the first problem.
- `AC-004` (required level: `unit`) Given one feature written by hand in Markdown, YAML and JSON, when each form is read, then all three give an identical model.
- `AC-005` (required level: `unit`) Given a feature in any form, when `craftrail convert` moves it through the other forms and back, then the feature is unchanged, and an existing feature file is never overwritten.
- `AC-006` (required level: `unit`) Given a JUnit report that declares a DTD or an entity, is malformed, or is larger than the size cap, when it is read, then it is rejected with the file named, and nothing in it is expanded.
- `AC-007` (required level: `integration`) Given a passing report and a working tree whose tracked files differ from `HEAD`, when status is computed, then the results are stale and verify no criterion.
- `AC-008` (required level: `integration`) Given the same repository and reports, when `craftrail status` runs twice, then the text output and the JSON output are byte-identical.
- `AC-009` (required level: `integration`) Given a repository, when `craftrail status` runs, whether it succeeds or fails, then the repository's files, `git status` and index are unchanged.
- `AC-010` (required level: `integration`) Given one feature written in Markdown, YAML and JSON in three repositories, when `craftrail status` runs on each with the same report, then all three verdicts are identical.
- `AC-011` (required level: `unit`) Given a run of `craftrail status`, when its result is read, then the JSON follows the current `craftrail.status` contract (`craftrail.status/2` since M2, as ADR-023 requires) and the exit code is `0` when every criterion is verified or waived, `1` when one is not, and `2` for invalid input.
- `AC-012` (required level: `integration`) Given this repository, when `craftrail status` runs on it, then it reports a status for every criterion of this feature at `HEAD`, without an input error.
- `AC-013` (required level: `architecture`) Given the module's packages, when their imports are checked, then only the YAML form package imports the YAML library, and neither the feature model nor the verdict core does.
- `AC-014` (required level: `unit`) Given the feature-file rules and the published JSON Schema, when their fields, required fields, patterns and levels are compared, then they match.
