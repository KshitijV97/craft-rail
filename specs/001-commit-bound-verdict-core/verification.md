# Verification: M1, commit-bound verdict core

Checks are this repository's Go tests. CI runs them with `go test -json`, converts the output to JUnit with `tools/gojunit`, and runs `craftrail status` on the result. A check is named `<package path>::<TestName>`.

Statuses are never written here: `craftrail status` computes them (ADR-003).

## Verification links

| Criterion | Check | Level | Dependencies |
|---|---|---|---|
| `AC-001` | `internal/verdict::TestStatusRules` | `unit` | - |
| `AC-001` | `internal/verdict::TestChainChecksAtOrAboveTheRequiredLevelCount` | `unit` | - |
| `AC-001` | `internal/verdict::TestSeparateKindsMatchExactly` | `unit` | - |
| `AC-002` | `internal/verdict::TestStatusRules/br003_failure_on_any_run_beats_a_retry_that_passed,_reported_as_flaky` | `unit` | - |
| `AC-002` | `internal/verdict::TestStatusRules/genuine_failure_outranks_a_flaky_check` | `unit` | - |
| `AC-003` | `internal/feature::TestMarkdownErrors` | `unit` | - |
| `AC-003` | `internal/feature::TestJSONErrors` | `unit` | - |
| `AC-003` | `internal/feature/yamlform::TestParseErrors` | `unit` | - |
| `AC-004` | `internal/featuredir::TestFormsAreEquivalent` | `unit` | - |
| `AC-005` | `internal/featuredir::TestConvertRoundTrip` | `unit` | - |
| `AC-005` | `internal/featuredir::TestWriteNeverOverwrites` | `unit` | - |
| `AC-006` | `internal/evidence::TestRejections` | `unit` | - |
| `AC-006` | `internal/evidence::TestMoreRejections` | `unit` | - |
| `AC-006` | `internal/evidence::TestOversizedFileIsRejected` | `unit` | - |
| `AC-007` | `internal/evidence::TestResultsFromADirtyTreeAreNeverFresh` | `integration` | Real git and file system in a temporary repository; nothing simulated |
| `AC-007` | `internal/status::TestDirtyTreeResultsAreStale` | `integration` | Real git and file system in a temporary repository; nothing simulated |
| `AC-008` | `internal/status::TestTwoRunsAreByteIdentical` | `integration` | Real git and file system in a temporary repository; nothing simulated |
| `AC-008` | `internal/status::TestTwoRunsWithBaseAreByteIdentical` | `integration` | Real git and file system in a temporary repository; nothing simulated |
| `AC-009` | `internal/status::TestTreeUnchangedAfterARun` | `integration` | Real git and file system in a temporary repository; nothing simulated |
| `AC-009` | `internal/evidence::TestHelpersLeaveTheRepositoryUnchanged` | `integration` | Real git and file system in a temporary repository; nothing simulated |
| `AC-010` | `internal/status::TestFormsGiveIdenticalVerdicts` | `integration` | Real git and file system in three temporary repositories; nothing simulated |
| `AC-011` | `internal/status::TestJSONContract` | `integration` | Real git and file system in a temporary repository; nothing simulated |
| `AC-011` | `cmd/craftrail::TestStatus` | `integration` | Real git and file system; the command runs in process through its run function |
| `AC-012` | `internal/status::TestRepositoryReportsOnItself` | `integration` | Real git and this repository's own checkout; no JUnit report, so evidence is not part of this check |
| `AC-013` | `internal/feature::TestYAMLLibraryIsIsolated` | `architecture` | - |
| `AC-014` | `internal/feature::TestRulesMatchSchema` | `unit` | - |
