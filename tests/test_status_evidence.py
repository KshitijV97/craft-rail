"""Tests for evidence files (feature 002, TASK-005).

Covers FR-003 (CraftRail-stamped results, never trusted beyond the schema) and the
determinism needed by NFR-002 / AC-009.
"""

from __future__ import annotations

import json
import tempfile
import unittest
from pathlib import Path
from unittest import mock

from craftrail.status import evidence
from craftrail.status.evidence import EvidenceError, read_evidence, write_evidence
from craftrail.status.model import Outcome, Result

SHA = "a" * 40
ENTRY: dict[str, object] = {"check": "t::a", "outcome": "passed", "commit": SHA}
GOOD: dict[str, object] = {
    "schema": "craftrail.evidence/1",
    "environment": "ci",
    "results": [ENTRY],
}


class EvidenceTests(unittest.TestCase):
    def setUp(self) -> None:
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.dir = Path(tmp.name)
        self.path = self.dir / "evidence.json"

    def put(self, data: object) -> Path:
        self.path.write_text(json.dumps(data), encoding="utf-8")
        return self.path

    def reject(self, data: object, pattern: str) -> None:
        with self.assertRaisesRegex(EvidenceError, pattern) as ctx:
            read_evidence(self.put(data))
        self.assertIn(str(self.path), str(ctx.exception))

    def mutated(self, **changes: object) -> dict[str, object]:
        return {**GOOD, **changes}

    def test_round_trip(self) -> None:
        """FR-003: written results read back unchanged, including a null commit."""
        results = [
            Result("t::b", Outcome.FAILED, None),
            Result("t::a", Outcome.SKIPPED, SHA),
        ]
        write_evidence(self.path, results, "ci")
        loaded = read_evidence(self.path)
        self.assertEqual(loaded.environment, "ci")
        self.assertEqual(set(loaded.results), set(results))

    def test_output_is_deterministic_and_sorted(self) -> None:
        """AC-009: input order does not change the bytes; keys and results are sorted."""
        a = [
            Result("t::b", Outcome.PASSED, SHA),
            Result("t::a", Outcome.PASSED, None),
            Result("t::a", Outcome.FAILED, SHA),
            Result("t::a", Outcome.PASSED, "b" * 40),
        ]
        first, second = self.dir / "1.json", self.dir / "2.json"
        write_evidence(first, a, "ci")
        write_evidence(second, list(reversed(a)), "ci")
        self.assertEqual(first.read_bytes(), second.read_bytes())
        self.assertTrue(first.read_bytes().endswith(b"}\n"))
        order = [(r.check, r.outcome, r.commit) for r in read_evidence(first).results]
        self.assertEqual(
            order,
            [
                ("t::a", Outcome.FAILED, SHA),
                ("t::a", Outcome.PASSED, None),
                ("t::a", Outcome.PASSED, "b" * 40),
                ("t::b", Outcome.PASSED, SHA),
            ],
        )
        text = first.read_text(encoding="utf-8")
        self.assertLess(text.index('"check"'), text.index('"commit"'))
        self.assertLess(text.index('"environment"'), text.index('"results"'))

    def test_empty_results_round_trip(self) -> None:
        """FR-003: a run with no results is a valid file."""
        write_evidence(self.path, [], "local")
        self.assertEqual(read_evidence(self.path).results, ())

    def test_write_failure_names_the_file(self) -> None:
        """FR-003: an unwritable path is an EvidenceError."""
        with self.assertRaisesRegex(EvidenceError, str(self.dir)):
            write_evidence(self.dir, [], "ci")

    def test_missing_file(self) -> None:
        """FR-003: a missing file is an EvidenceError naming it."""
        with self.assertRaisesRegex(EvidenceError, "missing.json"):
            read_evidence(self.dir / "missing.json")

    def test_rejects_malformed_json(self) -> None:
        """FR-003: malformed JSON is rejected."""
        self.path.write_text("{not json", encoding="utf-8")
        with self.assertRaisesRegex(EvidenceError, "not valid JSON"):
            read_evidence(self.path)

    def test_rejects_invalid_utf8(self) -> None:
        """FR-003: undecodable bytes are rejected."""
        self.path.write_bytes(b"\xff\xfe")
        with self.assertRaisesRegex(EvidenceError, "not valid JSON"):
            read_evidence(self.path)

    def test_rejects_duplicate_keys(self) -> None:
        """FR-003: a duplicated key cannot hide a value."""
        self.path.write_text('{"schema": "x", "schema": "craftrail.evidence/1"}', encoding="utf-8")
        with self.assertRaisesRegex(EvidenceError, "duplicate key"):
            read_evidence(self.path)

    def test_rejects_oversized_file(self) -> None:
        """FR-003: the 50 MB cap applies."""
        self.put(GOOD)
        with (
            mock.patch.object(evidence, "MAX_BYTES", 10),
            self.assertRaisesRegex(EvidenceError, "larger than"),
        ):
            read_evidence(self.path)
        self.assertEqual(evidence.MAX_BYTES, 50 * 1024 * 1024)

    def test_rejects_unknown_schema(self) -> None:
        """FR-003: only craftrail.evidence/1 is understood."""
        self.reject(self.mutated(schema="craftrail.evidence/2"), "unknown schema")
        self.reject({k: v for k, v in GOOD.items() if k != "schema"}, "unknown schema")

    def test_rejects_non_object_top_level(self) -> None:
        """FR-003: the top level must be an object."""
        self.reject([GOOD], "JSON object")

    def test_rejects_unknown_top_level_key(self) -> None:
        """FR-003: nothing the schema does not define is accepted."""
        self.reject({**GOOD, "extra": 1}, "exactly the keys")
        self.reject({k: v for k, v in GOOD.items() if k != "environment"}, "exactly the keys")

    def test_rejects_wrong_types(self) -> None:
        """FR-003: wrong types are rejected at every level."""
        self.reject(self.mutated(environment=3), "environment must be a string")
        self.reject(self.mutated(results={}), "results must be a list")
        self.reject(self.mutated(results=["x"]), r"results\[0\] must be an object")
        entry = ENTRY
        self.reject(self.mutated(results=[{**entry, "check": 1}]), "check must be")
        self.reject(self.mutated(results=[{**entry, "check": ""}]), "check must be")
        self.reject(self.mutated(results=[{**entry, "outcome": 1}]), "outcome")
        self.reject(self.mutated(results=[{**entry, "commit": 5}]), "commit must be")

    def test_rejects_unknown_outcome(self) -> None:
        """FR-003: an outcome outside passed/failed/skipped is rejected."""
        entry = ENTRY
        for value in ("error", "PASSED", "xfail"):
            self.reject(self.mutated(results=[{**entry, "outcome": value}]), "not one of")

    def test_rejects_unknown_or_missing_entry_keys(self) -> None:
        """FR-003: entries carry exactly check, outcome and commit."""
        entry = ENTRY
        self.reject(self.mutated(results=[{**entry, "trusted": True}]), "exactly check")
        self.reject(self.mutated(results=[{"check": "t", "outcome": "passed"}]), "exactly check")


if __name__ == "__main__":
    unittest.main()
