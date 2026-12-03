# Tasks: 002 Evidence-gated status

[plan.md](plan.md) and ADR-015 were approved on 2026-12-03. Each task is one reviewable pull request.

| ID | Task / expected output | Requirement / AC | Depends on | Verification | Status |
|---|---|---|---|---|---|
| TASK-001 | Package skeleton: `pyproject.toml` packaging metadata, `src/craftrail/{__init__,__main__,cli}.py`, `craftrail --version`; ruff, mypy, and coverage cover the new code | NFR-001, AC-011 | Plan approval | Import test with `-I -S`; pre-commit passes | implemented |
| TASK-002 | `status/model.py` and `status/rules.py`: the pure `compute` function with ADR-004 and ADR-009 rules | FR-004, BR-002 to BR-005; AC-001, AC-002, AC-004, AC-005, AC-006 | TASK-001 | Table-driven unit tests | implemented |
| TASK-003 | `status/specs.py`: parse criteria from `spec.md` and both tables from `verification.md`; input errors with file and line; "not adopted" detection | FR-001, FR-002; AC-010 | TASK-001 | Unit tests on fixtures; malformed-input integration test | implemented |
| TASK-004 | `status/junit.py`: safe parsing (no DTD or entities, 50 MB cap), check IDs, pass/fail/error/skip, multiple runs and files | FR-003; AC-002, AC-004, AC-006 | TASK-001 | Unit tests on real pytest output and hand-written edge cases | implemented |
| TASK-005 | `status/git.py` and `status/evidence.py`: `HEAD`, dirty-tree check, merge base, files at a ref; write and read evidence files | FR-003; AC-003 | TASK-001 | Integration tests in a temporary git repository | implemented |
| TASK-006 | `status/report.py` and `craftrail status`: text and JSON output (`craftrail.status/1`), exit codes `2` > `1` > `3` > `0` | FR-006, FR-007, NFR-002, NFR-003; AC-009, AC-010 | TASK-002 to TASK-005 | Byte-identical double-run test; tree-unchanged test | planned |
| TASK-007 | `--base`: accepted vs proposed links and waivers, acceptance changes including required-level lowering and criterion removal | FR-005; AC-007 | TASK-006 | Integration test: branch adds a link, exit `3` | planned |
| TASK-008 | Stop `scripts/validate_docs.py` from counting rows in the link and waiver tables as ID declarations; migrate `templates/feature/verification.md` and `specs/000-example-feature/verification.md`; add the "Use `craftrail status`" docs page; update `CODING_STANDARDS.md` if new rules emerge | FR-002 | TASK-003 | Validator test with repeated criteria in a link table; validator and strict site build pass | planned |
| TASK-009 | Dogfood: feature 002's `verification.md` in the new format with real links, the AC-012 waiver, the CI step (`--junit`, `--base` on PRs), and CODEOWNERS for `specs/*/spec.md` and `specs/*/verification.md` | FR-006, FR-007, CON-001; AC-008 | TASK-006, TASK-007, TASK-008 | CI run on a pull request; `craftrail status` lists every feature 002 criterion | planned |
| TASK-010 | Agent-neutral skill `skills/craftrail-verify/SKILL.md`: run status, act on reason codes, write criteria into `spec.md`, propose links, never edit accepted links or waivers | FR-008; AC-012 | TASK-006 | Owner review; AC-012 stays waived in the first version | planned |
| TASK-011 | Dogfood measurement: run on CraftRail and record criteria with no evidence, below-level-only evidence, and false "done" claims against the current baseline | Goals | TASK-009 | Report committed under `specs/002-evidence-gated-status/` | planned |
| TASK-012 | Remove `continue-on-error` from the CI step once every feature 002 criterion is verified or waived | AC-008 | TASK-009 to TASK-011 | CI gate fails on exit `1` | planned |
