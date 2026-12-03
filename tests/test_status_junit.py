"""Tests for the JUnit reader (FR-003; AC-002, AC-004, AC-006 depend on its output)."""

from __future__ import annotations

import tempfile
import unittest
from pathlib import Path
from unittest import mock

from craftrail.status import junit
from craftrail.status.junit import JUnitError, Observation
from craftrail.status.model import Outcome, Result

FIXTURES = Path(__file__).parent / "fixtures" / "junit"
CLI = "tests.test_cli.CliTests"


def parse(name: str) -> tuple[Observation, ...]:
    return junit.parse_file(FIXTURES / name)


def outcomes(name: str) -> dict[str, Outcome]:
    return {o.check: o.outcome for o in parse(name)}


class CheckIdTests(unittest.TestCase):
    """FR-003, FR-002: check IDs are the runner's classname and name."""

    def test_real_pytest_report_uses_classname_and_name(self) -> None:
        """FR-003: IDs from real pytest output join classname and name with ``::``."""
        observations = parse("pytest_real.xml")
        self.assertEqual(len(observations), 5)
        self.assertEqual(
            observations[0],
            Observation(f"{CLI}::test_no_command_is_a_usage_error", Outcome.PASSED),
        )
        self.assertTrue(all(o.outcome is Outcome.PASSED for o in observations))

    def test_missing_classname_gives_empty_prefix(self) -> None:
        """FR-003: a testcase without classname has an empty classname part."""
        self.assertEqual(parse("bare_suite.xml")[1].check, "::no_class")


class ShapeTests(unittest.TestCase):
    """FR-003: both root shapes and nested suites are accepted, in document order."""

    def test_nested_suites_in_document_order(self) -> None:
        checks = [o.check for o in parse("nested.xml")]
        self.assertEqual(checks, ["a.B::t1", "a.B::t2", "a.C::t3"])

    def test_bare_testsuite_root(self) -> None:
        self.assertEqual([o.check for o in parse("bare_suite.xml")], ["x.Y::ok", "::no_class"])

    def test_multiple_files_keep_given_order_and_duplicate_runs(self) -> None:
        """AC-004: every run is kept; deciding between runs is the rules' job."""
        paths = [FIXTURES / "second_run.xml", FIXTURES / "pytest_real.xml"]
        observations = junit.parse_files(paths)
        check = f"{CLI}::test_version_flag_prints_package_version"
        self.assertEqual(observations[0], Observation(check, Outcome.FAILED))
        self.assertEqual([o.check for o in observations].count(check), 2)
        self.assertEqual(len(observations), 6)

    def test_no_files_gives_no_observations(self) -> None:
        self.assertEqual(junit.parse_files([]), ())


class OutcomeTests(unittest.TestCase):
    """AC-002, AC-004: outcome mapping."""

    def test_child_elements_map_to_outcomes(self) -> None:
        """AC-002, AC-004: skipped, error, failure, and plain testcases."""
        self.assertEqual(
            outcomes("outcomes.xml"),
            {
                "c::skipped": Outcome.SKIPPED,
                "c::errored": Outcome.FAILED,
                "c::failed": Outcome.FAILED,
                "c::both": Outcome.FAILED,
                "c::passed": Outcome.PASSED,
            },
        )

    def test_retry_children_add_a_failed_run(self) -> None:
        """AC-004: a failed run followed by a passing retry still records the failure."""
        runs = [(o.check, o.outcome) for o in parse("reruns.xml")]
        self.assertEqual(
            runs,
            [
                ("c::rerun_failure", Outcome.FAILED),
                ("c::rerun_failure", Outcome.FAILED),
                ("c::rerun_failure", Outcome.PASSED),
                ("c::flaky", Outcome.FAILED),
                ("c::flaky", Outcome.PASSED),
                ("c::flaky_error", Outcome.FAILED),
                ("c::flaky_error", Outcome.PASSED),
                ("c::always_bad", Outcome.FAILED),
                ("c::always_bad", Outcome.FAILED),
            ],
        )


class StampTests(unittest.TestCase):
    """FR-003: CraftRail stamps the commit; the report never supplies one."""

    def test_report_commit_claims_are_ignored(self) -> None:
        observations = parse("properties_commit.xml")
        self.assertEqual(observations, (Observation("c::t", Outcome.PASSED),))
        self.assertFalse(hasattr(observations[0], "commit"))
        results = junit.stamp(observations, "abc123")
        self.assertEqual(results, (Result("c::t", Outcome.PASSED, "abc123"),))

    def test_stamp_accepts_no_commit(self) -> None:
        results = junit.stamp(parse("outcomes.xml"), None)
        self.assertEqual(len(results), 5)
        self.assertTrue(all(r.commit is None for r in results))

    def test_stamp_empty(self) -> None:
        self.assertEqual(junit.stamp([], "abc"), ())


class RejectionTests(unittest.TestCase):
    """FR-003 and the security rules: bad input raises one error naming the file."""

    def assert_rejected(self, name: str, fragment: str) -> None:
        with self.assertRaises(JUnitError) as caught:
            parse(name)
        self.assertIn(name, str(caught.exception))
        self.assertIn(fragment, str(caught.exception))

    def test_doctype_is_rejected(self) -> None:
        self.assert_rejected("doctype.xml", "DTD or entity")

    def test_entity_bomb_is_rejected_before_parsing(self) -> None:
        self.assert_rejected("entity_bomb.xml", "DTD or entity")

    def test_utf16_doctype_is_rejected(self) -> None:
        self.assert_rejected("utf16_doctype.xml", "DTD or entity")

    def test_malformed_xml(self) -> None:
        self.assert_rejected("malformed.xml", "malformed XML")

    def test_empty_file(self) -> None:
        self.assert_rejected("empty.xml", "malformed XML")

    def test_testcase_without_name(self) -> None:
        self.assert_rejected("missing_name.xml", "no name")

    def test_wrong_root(self) -> None:
        self.assert_rejected("wrong_root.xml", "<html>")

    def test_missing_file_names_the_file(self) -> None:
        with self.assertRaises(JUnitError) as caught:
            parse("does_not_exist.xml")
        self.assertIn("does_not_exist.xml", str(caught.exception))

    def test_directory_is_unreadable(self) -> None:
        with self.assertRaises(JUnitError) as caught:
            junit.parse_file(FIXTURES)
        self.assertIn("cannot read", str(caught.exception))

    def test_oversized_file_is_rejected(self) -> None:
        with (
            mock.patch.object(junit, "MAX_REPORT_BYTES", 100),
            tempfile.TemporaryDirectory() as tmp,
        ):
            big = Path(tmp) / "big.xml"
            big.write_text("<testsuite>" + " " * 200 + "</testsuite>")
            with self.assertRaises(JUnitError) as caught:
                junit.parse_file(big)
            self.assertIn("big.xml", str(caught.exception))
            self.assertIn("larger than 100", str(caught.exception))

    def test_file_at_the_cap_is_accepted(self) -> None:
        data = (FIXTURES / "bare_suite.xml").read_bytes()
        with mock.patch.object(junit, "MAX_REPORT_BYTES", len(data)):
            self.assertEqual(len(parse("bare_suite.xml")), 2)

    def test_one_bad_file_fails_the_whole_batch(self) -> None:
        with self.assertRaises(JUnitError):
            junit.parse_files([FIXTURES / "nested.xml", FIXTURES / "malformed.xml"])


if __name__ == "__main__":
    unittest.main()
