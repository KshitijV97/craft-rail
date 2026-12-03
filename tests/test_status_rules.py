"""Unit tests for the status rules (feature 002, TASK-002).

Each test names the acceptance criterion or business rule of feature 002 it covers.
"""

from __future__ import annotations

import unittest
from itertools import product

from craftrail.status.model import (
    Criterion,
    CriterionStatus,
    Level,
    Link,
    Outcome,
    Reason,
    Result,
    Status,
    Waiver,
)
from craftrail.status.rules import LEVEL_CHAIN, compute, level_satisfies

HEAD = "c" * 40
OLD = "a" * 40
KEY = "002:AC-001"
CHECK = "tests.test_x.XTests::test_one"
OTHER = "tests.test_x.XTests::test_two"


def criterion(level: Level = Level.UNIT, id: str = "AC-001", feature: str = "002") -> Criterion:
    return Criterion(feature, id, level)


def link(check: str = CHECK, level: Level = Level.UNIT, key: str = KEY) -> Link:
    return Link(key, check, level)


def run(check: str, outcome: Outcome, commit: str | None = HEAD) -> Result:
    return Result(check, outcome, commit)


def waiver(key: str = KEY) -> Waiver:
    return Waiver(key, "@owner", "accepted risk", "this release")


def one(
    required: Level = Level.UNIT,
    links: list[Link] | None = None,
    results: list[Result] | None = None,
    waivers: list[Waiver] | None = None,
) -> CriterionStatus:
    (status,) = compute([criterion(required)], links or [], waivers or [], results or [], HEAD)
    return status


class StatusRuleTests(unittest.TestCase):
    def assertStatus(
        self,
        got: CriterionStatus,
        status: Status,
        reason: Reason | None,
        checks: tuple[str, ...] = (),
    ) -> None:
        self.assertEqual((got.status, got.reason, got.checks), (status, reason, checks))

    def test_ac001_no_link_and_no_waiver_is_unlinked(self) -> None:
        self.assertStatus(one(), Status.UNLINKED, Reason.NO_LINK)

    def test_ac001_results_without_a_link_do_not_help(self) -> None:
        got = one(results=[run(CHECK, Outcome.PASSED)])
        self.assertStatus(got, Status.UNLINKED, Reason.NO_LINK)

    def test_passing_fresh_check_is_verified(self) -> None:
        got = one(links=[link()], results=[run(CHECK, Outcome.PASSED)])
        self.assertStatus(got, Status.VERIFIED, None, (CHECK,))

    def test_ac002_link_with_no_reports_at_all_is_pending_no_evidence(self) -> None:
        self.assertStatus(one(links=[link()]), Status.PENDING, Reason.NO_EVIDENCE, (CHECK,))

    def test_ac002_only_skipped_runs_are_pending_skipped(self) -> None:
        got = one(links=[link()], results=[run(CHECK, Outcome.SKIPPED)])
        self.assertStatus(got, Status.PENDING, Reason.SKIPPED, (CHECK,))

    def test_skipped_run_next_to_a_passing_run_still_verifies(self) -> None:
        got = one(
            links=[link()],
            results=[run(CHECK, Outcome.SKIPPED), run(CHECK, Outcome.PASSED)],
        )
        self.assertStatus(got, Status.VERIFIED, None, (CHECK,))

    def test_br002_result_from_an_earlier_commit_is_stale(self) -> None:
        got = one(links=[link()], results=[run(CHECK, Outcome.PASSED, OLD)])
        self.assertStatus(got, Status.PENDING, Reason.STALE, (CHECK,))

    def test_result_not_tied_to_a_commit_is_stale(self) -> None:
        got = one(links=[link()], results=[run(CHECK, Outcome.PASSED, None)])
        self.assertStatus(got, Status.PENDING, Reason.STALE, (CHECK,))

    def test_stale_failure_is_not_a_current_failure(self) -> None:
        got = one(links=[link()], results=[run(CHECK, Outcome.FAILED, OLD)])
        self.assertStatus(got, Status.PENDING, Reason.STALE, (CHECK,))

    def test_fresh_pass_beats_an_older_stale_run(self) -> None:
        got = one(
            links=[link()],
            results=[run(CHECK, Outcome.FAILED, OLD), run(CHECK, Outcome.PASSED)],
        )
        self.assertStatus(got, Status.VERIFIED, None, (CHECK,))

    def test_ac004_failed_check_is_failing(self) -> None:
        got = one(links=[link()], results=[run(CHECK, Outcome.FAILED)])
        self.assertStatus(got, Status.FAILING, Reason.FAILED, (CHECK,))

    def test_br003_failure_on_any_run_wins_over_a_retry_that_passed(self) -> None:
        got = one(
            links=[link()],
            results=[run(CHECK, Outcome.PASSED), run(CHECK, Outcome.FAILED)],
        )
        self.assertStatus(got, Status.FAILING, Reason.FAILED, (CHECK,))

    def test_ac004_br004_failing_outranks_waived(self) -> None:
        got = one(
            links=[link()],
            results=[run(CHECK, Outcome.FAILED)],
            waivers=[waiver()],
        )
        self.assertStatus(got, Status.FAILING, Reason.FAILED, (CHECK,))

    def test_failing_outranks_pending_from_another_link(self) -> None:
        got = one(
            links=[link(CHECK), link(OTHER)],
            results=[run(CHECK, Outcome.FAILED)],
        )
        self.assertStatus(got, Status.FAILING, Reason.FAILED, (CHECK,))

    def test_ac005_unit_link_cannot_verify_an_integration_criterion(self) -> None:
        got = one(
            Level.INTEGRATION,
            links=[link(level=Level.UNIT)],
            results=[run(CHECK, Outcome.PASSED)],
        )
        self.assertStatus(got, Status.UNLINKED, Reason.BELOW_LEVEL, (CHECK,))

    def test_below_level_failure_does_not_count_as_evidence(self) -> None:
        got = one(
            Level.INTEGRATION,
            links=[link(level=Level.UNIT)],
            results=[run(CHECK, Outcome.FAILED)],
        )
        self.assertStatus(got, Status.UNLINKED, Reason.BELOW_LEVEL, (CHECK,))

    def test_below_level_link_next_to_a_counting_link(self) -> None:
        got = one(
            Level.INTEGRATION,
            links=[link(CHECK, Level.UNIT), link(OTHER, Level.INTEGRATION)],
            results=[run(CHECK, Outcome.PASSED), run(OTHER, Outcome.PASSED)],
        )
        self.assertStatus(got, Status.VERIFIED, None, (OTHER,))

    def test_ac006_link_to_a_check_absent_from_the_reports(self) -> None:
        got = one(links=[link()], results=[run(OTHER, Outcome.PASSED)])
        self.assertStatus(got, Status.PENDING, Reason.CHECK_NOT_FOUND, (CHECK,))

    def test_every_counting_link_must_pass(self) -> None:
        got = one(
            links=[link(CHECK), link(OTHER)],
            results=[run(CHECK, Outcome.PASSED)],
        )
        self.assertStatus(got, Status.PENDING, Reason.CHECK_NOT_FOUND, (OTHER,))

    def test_pending_reports_the_most_broken_reason_with_its_checks(self) -> None:
        third = "tests.test_x.XTests::test_three"
        got = one(
            links=[link(CHECK), link(OTHER), link(third)],
            results=[
                run(CHECK, Outcome.SKIPPED),
                run(OTHER, Outcome.PASSED, OLD),
                run(third, Outcome.PASSED, OLD),
                run("tests.test_x.XTests::test_four", Outcome.PASSED),
            ],
        )
        self.assertStatus(got, Status.PENDING, Reason.STALE, tuple(sorted((OTHER, third))))

    def test_waiver_applies_to_an_unlinked_criterion(self) -> None:
        self.assertStatus(one(waivers=[waiver()]), Status.WAIVED, None)

    def test_waiver_applies_to_a_pending_criterion(self) -> None:
        got = one(links=[link()], results=[run(CHECK, Outcome.PASSED, OLD)], waivers=[waiver()])
        self.assertStatus(got, Status.WAIVED, None)

    def test_waiver_applies_to_a_below_level_only_criterion(self) -> None:
        got = one(Level.INTEGRATION, links=[link(level=Level.UNIT)], waivers=[waiver()])
        self.assertStatus(got, Status.WAIVED, None)

    def test_waiver_does_not_hide_a_verified_criterion(self) -> None:
        got = one(links=[link()], results=[run(CHECK, Outcome.PASSED)], waivers=[waiver()])
        self.assertStatus(got, Status.VERIFIED, None, (CHECK,))

    def test_waiver_for_one_criterion_leaves_another_alone(self) -> None:
        first, second = criterion(id="AC-001"), criterion(id="AC-002")
        got = compute([first, second], [], [waiver("002:AC-002")], [], HEAD)
        self.assertEqual([s.status for s in got], [Status.UNLINKED, Status.WAIVED])


class LevelRuleTests(unittest.TestCase):
    """BR-005, ADR-009."""

    def test_chain_checks_at_or_above_the_required_level_count(self) -> None:
        for (i, required), (j, got) in product(enumerate(LEVEL_CHAIN), enumerate(LEVEL_CHAIN)):
            with self.subTest(required=required.value, got=got.value):
                self.assertEqual(level_satisfies(got, required), j >= i)

    def test_separate_kinds_match_exactly(self) -> None:
        for kind in (Level.CONTRACT, Level.ARCHITECTURE, Level.NON_FUNCTIONAL):
            for other in Level:
                with self.subTest(required=kind.value, got=other.value):
                    self.assertEqual(level_satisfies(other, kind), other is kind)

    def test_separate_kinds_never_satisfy_a_chain_level(self) -> None:
        for kind in (Level.CONTRACT, Level.ARCHITECTURE, Level.NON_FUNCTIONAL):
            for required in LEVEL_CHAIN:
                with self.subTest(required=required.value, got=kind.value):
                    self.assertFalse(level_satisfies(kind, required))

    def test_acceptance_check_verifies_an_integration_criterion(self) -> None:
        got = one(
            Level.INTEGRATION,
            links=[link(level=Level.ACCEPTANCE)],
            results=[run(CHECK, Outcome.PASSED)],
        )
        self.assertEqual(got.status, Status.VERIFIED)

    def test_contract_check_does_not_verify_an_integration_criterion(self) -> None:
        got = one(
            Level.INTEGRATION,
            links=[link(level=Level.CONTRACT)],
            results=[run(CHECK, Outcome.PASSED)],
        )
        self.assertEqual((got.status, got.reason), (Status.UNLINKED, Reason.BELOW_LEVEL))


class ComputeShapeTests(unittest.TestCase):
    def test_statuses_are_ordered_by_feature_then_criterion(self) -> None:
        criteria = [
            criterion(id="AC-010"),
            criterion(id="AC-002", feature="010"),
            criterion(id="AC-009"),
            criterion(id="AC-001", feature="001"),
        ]
        got = compute(criteria, [], [], [], HEAD)
        self.assertEqual(
            [s.key for s in got],
            ["001:AC-001", "002:AC-009", "002:AC-010", "010:AC-002"],
        )

    def test_same_inputs_give_equal_output_whatever_the_input_order(self) -> None:
        criteria = [criterion(id="AC-001"), criterion(id="AC-002")]
        links = [link(CHECK, key="002:AC-001"), link(OTHER, key="002:AC-002")]
        results = [run(CHECK, Outcome.PASSED), run(OTHER, Outcome.FAILED)]
        forward = compute(criteria, links, [], results, HEAD)
        backward = compute(criteria[::-1], links[::-1], [], results[::-1], HEAD)
        self.assertEqual(forward, backward)

    def test_accepts_one_shot_iterables(self) -> None:
        got = compute(iter([criterion()]), iter([link()]), iter([]), iter([]), HEAD)
        self.assertEqual(got[0].reason, Reason.NO_EVIDENCE)

    def test_no_criteria_gives_an_empty_result(self) -> None:
        self.assertEqual(compute([], [], [], [], HEAD), ())

    def test_status_carries_the_required_level(self) -> None:
        self.assertEqual(one(Level.CONTRACT).required_level, Level.CONTRACT)

    def test_criterion_key_joins_feature_and_id(self) -> None:
        self.assertEqual(criterion(feature="003", id="AC-007").key, "003:AC-007")

    def test_duplicate_criterion_is_an_error(self) -> None:
        with self.assertRaisesRegex(ValueError, "duplicate criterion: 002:AC-001"):
            compute([criterion(), criterion(Level.INTEGRATION)], [], [], [], HEAD)

    def test_link_to_an_unknown_criterion_is_an_error(self) -> None:
        with self.assertRaisesRegex(ValueError, "unknown criterion: 002:AC-099"):
            compute([criterion()], [link(key="002:AC-099")], [], [], HEAD)

    def test_waiver_for_an_unknown_criterion_is_an_error(self) -> None:
        with self.assertRaisesRegex(ValueError, "unknown criterion: 002:AC-099"):
            compute([criterion()], [], [waiver("002:AC-099")], [], HEAD)


if __name__ == "__main__":
    unittest.main()
