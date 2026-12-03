"""Tests for the spec-file parser (feature 002, TASK-003).

Each test names the acceptance criterion or requirement of feature 002 it covers.
"""

from __future__ import annotations

import re
import tempfile
import unittest
from pathlib import Path
from unittest import mock

from craftrail.status import specs
from craftrail.status.model import Criterion, Level, Link, Waiver
from craftrail.status.specs import SpecError

REPO = Path(__file__).resolve().parent.parent

SPEC = """# Spec

```text
- `AC-009` (required level: `unit`) inside a fence, ignored
```

- `AC-001` (required level: `unit`) Given a, when b, then c.
- `AC-002` (required level: `integration`) Given d, when e, then f.
"""

LINKS = """# Verification: 009

## Verification links

| Criterion | Check | Level | Dependencies |
|---|---|---|---|
| AC-001 | tests.test_a.A::test_one | unit | |
| AC-001 | tests.test_a.A::test_two | unit | |
| AC-002 | tests.test_b.B::test_one | integration | real: git; simulated: none |

## Waivers

| Criterion | Approver | Reason | Scope |
|---|---|---|---|
| AC-002 | @owner | Not ingested yet | Until feature 003 |
"""


def links_doc(*rows: str, waivers: tuple[str, ...] | None = None) -> str:
    text = (
        "## Verification links\n\n| Criterion | Check | Level | Dependencies |\n|---|---|---|---|\n"
    )
    text += "".join(row + "\n" for row in rows)
    if waivers is not None:
        text += "\n## Waivers\n\n| Criterion | Approver | Reason | Scope |\n|---|---|---|---|\n"
        text += "".join(row + "\n" for row in waivers)
    return text


def parse(verification: str, spec: str = SPEC) -> tuple[tuple[Link, ...], tuple[Waiver, ...]]:
    criteria = specs.parse_criteria(spec, "spec.md", "009")
    return specs.parse_verification(verification, "verification.md", "009", criteria)


class CriteriaTests(unittest.TestCase):
    def test_parses_criteria_in_order_and_skips_fences(self) -> None:
        """FR-001: criteria with required levels are read; fenced code is ignored."""
        criteria = specs.parse_criteria(SPEC, "spec.md", "009")
        self.assertEqual(
            criteria,
            (
                Criterion("009", "AC-001", Level.UNIT),
                Criterion("009", "AC-002", Level.INTEGRATION),
            ),
        )
        self.assertEqual(criteria[1].key, "009:AC-002")

    def test_tilde_fence_and_longer_closing_fence(self) -> None:
        """FR-001: ~~~ fences and a closing fence longer than the opening one are honoured."""
        text = (
            "~~~\n- `AC-001` (required level: `unit`) x\n~~~\n"
            "````\n- `AC-002` (required level: `unit`) x\n```\n"
            "- `AC-003` (required level: `unit`) still inside\n````\n"
            "- `AC-004` (required level: `unit`) outside\n"
        )
        ids = [c.id for c in specs.parse_criteria(text, "s.md", "001")]
        self.assertEqual(ids, ["AC-004"])

    def test_crlf_and_bom_line_numbers(self) -> None:
        """AC-010: line numbers are stable for CRLF files."""
        row = "- `AC-001` (required level: `unit`)"
        text = f"a\r\n{row} x\r\n{row} y\r\n"
        with self.assertRaisesRegex(SpecError, r"^s.md:3: duplicate criterion AC-001"):
            specs.parse_criteria(text, "s.md", "001")

    def test_duplicate_criterion_is_an_error(self) -> None:
        """AC-010, edge case: a criterion ID defined twice is an input error with a line."""
        text = SPEC + "- `AC-001` (required level: `unit`) again\n"
        with self.assertRaisesRegex(SpecError, r"^spec.md:\d+: duplicate criterion AC-001"):
            specs.parse_criteria(text, "spec.md", "009")

    def test_unknown_level_is_an_error(self) -> None:
        """AC-010: an unknown required level is an input error."""
        with self.assertRaisesRegex(SpecError, r"^spec.md:1: unknown level 'smoke'"):
            specs.parse_criteria("- `AC-001` (required level: `smoke`) x\n", "spec.md", "009")

    def test_criterion_without_level_is_an_error(self) -> None:
        """AC-010: a criterion bullet with no required level is an input error."""
        with self.assertRaisesRegex(SpecError, r"^spec.md:2: criterion has no required level"):
            specs.parse_criteria("x\n- `AC-001` Given a.\n", "spec.md", "009")

    def test_non_criterion_bullets_are_ignored(self) -> None:
        """FR-001: prose bullets and mentions of IDs are not criteria."""
        text = "- plain bullet\n- see `AC-001` for more\nAC-001 (required level: `unit`)\n"
        self.assertEqual(specs.parse_criteria(text, "spec.md", "009"), ())

    def test_real_feature_002_spec(self) -> None:
        """FR-001: this repository's own spec.md parses to AC-001 to AC-012 with their levels."""
        path = REPO / "specs" / "002-evidence-gated-status" / "spec.md"
        criteria = specs.parse_criteria(path.read_text(encoding="utf-8"), str(path), "002")
        expected = {
            "AC-001": Level.UNIT,
            "AC-002": Level.UNIT,
            "AC-003": Level.INTEGRATION,
            "AC-004": Level.UNIT,
            "AC-005": Level.UNIT,
            "AC-006": Level.UNIT,
            "AC-007": Level.INTEGRATION,
            "AC-008": Level.ACCEPTANCE,
            "AC-009": Level.UNIT,
            "AC-010": Level.INTEGRATION,
            "AC-011": Level.UNIT,
            "AC-012": Level.ACCEPTANCE,
        }
        self.assertEqual({c.id: c.required_level for c in criteria}, expected)
        self.assertEqual([c.id for c in criteria], sorted(expected))
        self.assertTrue(all(c.feature == "002" for c in criteria))


class VerificationTests(unittest.TestCase):
    def test_parses_links_and_waivers(self) -> None:
        """FR-002: links and waivers become Link and Waiver objects keyed feature:criterion."""
        links, waivers = parse(LINKS)
        self.assertEqual(
            links,
            (
                Link("009:AC-001", "tests.test_a.A::test_one", Level.UNIT),
                Link("009:AC-001", "tests.test_a.A::test_two", Level.UNIT),
                Link("009:AC-002", "tests.test_b.B::test_one", Level.INTEGRATION),
            ),
        )
        self.assertEqual(
            waivers, (Waiver("009:AC-002", "@owner", "Not ingested yet", "Until feature 003"),)
        )

    def test_waivers_section_is_optional_and_other_headings_ignored(self) -> None:
        """FR-002: no waivers heading means no waivers; unrelated sections do not interfere."""
        text = "# T\n\n### Verification links\n\n" + links_doc("| AC-001 | c.C::t | unit | |")
        text += "\n## Notes\n\n| a | b |\n|---|---|\n| 1 | 2 |\n"
        links, waivers = parse(text)
        self.assertEqual(len(links), 1)
        self.assertEqual(waivers, ())

    def test_backticks_pipes_and_empty_marker_cells(self) -> None:
        """FR-002: backticked cells and escaped pipes work; a dash counts as an empty cell."""
        text = links_doc(
            "| `AC-001` | `a.B::t[x\\|y]` | `unit` | - |",
            "| AC-002 | c.C::t | integration | real: db |",
        )
        links, _ = parse(text)
        self.assertEqual(links[0], Link("009:AC-001", "a.B::t[x|y]", Level.UNIT))
        with self.assertRaisesRegex(SpecError, r":5: an integration link needs a Dependencies"):
            parse(links_doc("| AC-002 | c.C::t | integration | — |"))

    def test_rows_without_outer_pipes(self) -> None:
        """FR-002: a table row without a trailing pipe still parses (a leading pipe is required)."""
        text = (
            "## Verification links\n\n| Criterion | Check | Level | Dependencies\n"
            "|---|---|---|---|\n| AC-001 | c.C::t | unit | dep\n"
        )
        self.assertEqual(len(parse(text)[0]), 1)

    def test_unknown_criterion_in_link_and_waiver(self) -> None:
        """AC-010, edge case: a link or waiver for an undefined criterion is an input error."""
        with self.assertRaisesRegex(
            SpecError, r":5: criterion AC-077 is not defined in feature 009"
        ):
            parse(links_doc("| AC-077 | c.C::t | unit | |"))
        waiver = "| AC-077 | @o | r | s |"
        with self.assertRaisesRegex(SpecError, r":11: criterion AC-077 is not defined"):
            parse(links_doc("| AC-001 | c.C::t | unit | |", waivers=(waiver,)))

    def test_criterion_cell_not_an_id(self) -> None:
        """AC-010: a criterion cell that is not an AC ID is an input error."""
        with self.assertRaisesRegex(SpecError, r"is not an ID like AC-001"):
            parse(links_doc("| FR-001 | c.C::t | unit | |"))

    def test_waiver_missing_fields(self) -> None:
        """AC-010, edge case: a waiver without approver, reason, or scope is an input error."""
        for row, label in (
            ("| AC-001 | | r | s |", "approver"),
            ("| AC-001 | @o | | s |", "reason"),
            ("| AC-001 | @o | r | |", "scope"),
        ):
            with self.subTest(label=label):
                text = links_doc("| AC-001 | c.C::t | unit | |", waivers=(row,))
                with self.assertRaisesRegex(SpecError, rf":11: .*empty {label} cell"):
                    parse(text)

    def test_unknown_level_in_link(self) -> None:
        """AC-010: an unknown level in a link row is an input error."""
        with self.assertRaisesRegex(SpecError, r":5: unknown level 'smoke'"):
            parse(links_doc("| AC-001 | c.C::t | smoke | |"))

    def test_integration_link_needs_dependencies(self) -> None:
        """AC-010: an integration link with an empty Dependencies cell is an input error."""
        with self.assertRaisesRegex(SpecError, r":5: an integration link needs a Dependencies"):
            parse(links_doc("| AC-002 | c.C::t | integration | |"))

    def test_empty_check_cell(self) -> None:
        """AC-010: a link with no check is an input error."""
        with self.assertRaisesRegex(SpecError, r":5: link has an empty Check cell"):
            parse(links_doc("| AC-001 | | unit | |"))

    def test_malformed_rows(self) -> None:
        """AC-010: a row with the wrong number of cells is an input error."""
        with self.assertRaisesRegex(SpecError, r":5: malformed table row: expected 4 cells, got 3"):
            parse(links_doc("| AC-001 | c.C::t | unit |"))
        with self.assertRaisesRegex(SpecError, r":5: malformed table row: expected 4 cells, got 5"):
            parse(links_doc("| AC-001 | c.C::t | unit | | extra |"))

    def test_duplicate_link_and_waiver_rows(self) -> None:
        """AC-010 (conservative choice): a repeated criterion/check pair or waiver is an error."""
        row = "| AC-001 | c.C::t | unit | |"
        with self.assertRaisesRegex(SpecError, r":6: duplicate link for 009:AC-001"):
            parse(links_doc(row, row))
        with self.assertRaisesRegex(SpecError, r":6: duplicate link"):
            parse(links_doc(row, "| AC-001 | c.C::t | component | |"))
        waiver = "| AC-001 | @o | r | s |"
        with self.assertRaisesRegex(SpecError, r":12: duplicate waiver for 009:AC-001"):
            parse(links_doc(row, waivers=(waiver, waiver)))

    def test_heading_and_table_structure_errors(self) -> None:
        """AC-010: a missing heading, table, header, separator, or a repeat is an input error."""
        cases = {
            "verification.md:1: missing '## Verification links' heading": "# Nothing\n",
            ":1: no table under the '## Verification links'": "## Verification links\n\nprose\n",
            ":3: table header must be": "## Verification links\n\n| A | B |\n|---|---|\n",
            ":3: table header is not followed by a separator": (
                "## Verification links\n\n| Criterion | Check | Level | Dependencies |\n"
            ),
            ":4: malformed table separator row": (
                "## Verification links\n\n| Criterion | Check | Level | Dependencies |\n|---|---|\n"
            ),
            ":4: malformed table separator row ": (
                "## Verification links\n\n| Criterion | Check | Level | Dependencies |\n"
                "|---|---|---|abc|\n"
            ),
            ":7: duplicate '## Verification links' heading (first on line 1)": (
                links_doc("| AC-001 | c.C::t | unit | |").replace("\n\n|", "\n\n|", 1)
                + "\n## Verification links\n"
            ),
            ":8: a second table under the same heading": (
                links_doc("| AC-001 | c.C::t | unit | |") + "\ntext\n| a | b |\n"
            ),
        }
        for message, text in cases.items():
            with (
                self.subTest(message=message),
                self.assertRaisesRegex(SpecError, re.escape(message.strip())),
            ):
                parse(text)

    def test_waivers_heading_without_table(self) -> None:
        """AC-010: a '## Waivers' heading with no table is an input error."""
        text = links_doc("| AC-001 | c.C::t | unit | |") + "\n## Waivers\n\nNone.\n"
        with self.assertRaisesRegex(SpecError, r"no table under the '## Waivers' heading"):
            parse(text)

    def test_fenced_headings_and_tables_are_ignored(self) -> None:
        """FR-002: a heading or table inside a fenced code block is not read."""
        text = "```\n## Verification links\n```\n\n" + links_doc("| AC-001 | c.C::t | unit | |")
        self.assertEqual(len(parse(text)[0]), 1)
        self.assertFalse(specs.has_links_heading("```\n## Verification links\n```\n"))


class AdoptionAndLoadingTests(unittest.TestCase):
    def setUp(self) -> None:
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)

    def feature(self, name: str, spec: str | None, verification: str | None) -> Path:
        folder = self.root / "specs" / name
        folder.mkdir(parents=True)
        if spec is not None:
            (folder / "spec.md").write_text(spec, encoding="utf-8")
        if verification is not None:
            (folder / "verification.md").write_text(verification, encoding="utf-8")
        return folder

    def test_adoption_by_links_heading(self) -> None:
        """FR-002: only a feature with the links heading takes part; others are not adopted."""
        self.assertTrue(specs.has_links_heading(LINKS))
        self.assertFalse(specs.has_links_heading("| Requirement | AC |\n|---|---|\n"))
        self.assertIsNone(specs.parse_feature("009", SPEC, "s", "old table\n", "v"))
        parsed = specs.parse_feature("009", SPEC, "s", LINKS, "v")
        assert parsed is not None
        self.assertEqual((len(parsed.criteria), len(parsed.links), len(parsed.waivers)), (2, 3, 1))

    def test_load_specs_reads_adopted_and_skips_others(self) -> None:
        """FR-001, FR-002: load_specs returns adopted features, lists the not adopted, and
        never judges 000-example folders."""
        self.feature("009-new", SPEC, LINKS)
        self.feature("010-old", "no criteria\n", "| old | table |\n|---|---|\n")
        self.feature("011-no-verification", SPEC, None)
        self.feature("000-example-feature", "- `AC-001` bad bullet\n", "## Verification links\n")
        self.feature("000-example-other", None, None)
        self.feature("drafts", SPEC, LINKS)
        (self.root / "specs" / "README.md").write_text("x", encoding="utf-8")
        loaded = specs.load_specs(self.root)
        self.assertEqual([f.feature for f in loaded.features], ["009"])
        self.assertEqual(loaded.not_adopted, ("010-old", "011-no-verification"))
        self.assertEqual(len(loaded.criteria), 2)
        self.assertEqual(len(loaded.links), 3)
        self.assertEqual(len(loaded.waivers), 1)

    def test_load_specs_without_specs_folder(self) -> None:
        """Edge case: no specs folder gives an empty result, not an error."""
        loaded = specs.load_specs(self.root)
        self.assertEqual((loaded.features, loaded.not_adopted), ((), ()))

    def test_load_specs_error_names_repo_relative_file(self) -> None:
        """AC-010: an input error names the file and line, relative to the root."""
        self.feature("009-bad", SPEC, links_doc("| AC-077 | c.C::t | unit | |"))
        with self.assertRaisesRegex(
            SpecError, r"^specs/009-bad/verification\.md:5: criterion AC-077"
        ) as ctx:
            specs.load_specs(self.root)
        self.assertEqual(ctx.exception.line, 5)
        self.assertEqual(ctx.exception.path, "specs/009-bad/verification.md")

    def test_adopted_feature_without_spec(self) -> None:
        """AC-010: an adopted feature with no spec.md is an input error."""
        self.feature("009-x", None, LINKS)
        with self.assertRaisesRegex(SpecError, r"^specs/009-x/spec\.md:1: spec\.md is missing"):
            specs.load_specs(self.root)

    def test_duplicate_feature_number(self) -> None:
        """AC-010 (conservative choice): two folders with one number are an input error."""
        self.feature("009-a", SPEC, LINKS)
        self.feature("009-b", SPEC, LINKS)
        with self.assertRaisesRegex(SpecError, r"feature number 009 is also used by specs/009-a"):
            specs.load_specs(self.root)

    def test_unreadable_and_non_utf8_files(self) -> None:
        """AC-010: an unreadable or non-UTF-8 file is an input error naming the file."""
        with self.assertRaisesRegex(SpecError, r"missing\.md:1: cannot read file"):
            specs.read_capped(self.root / "missing.md", "missing.md")
        bad = self.root / "bad.md"
        bad.write_bytes(b"\xff\xfe\x00bad")
        with self.assertRaisesRegex(SpecError, r"bad\.md:1: file is not valid UTF-8"):
            specs.read_capped(bad, "bad.md")
        with self.assertRaisesRegex(SpecError, r"^\S*bad\.md:1: file is not valid UTF-8"):
            specs.read_capped(bad)

    def test_size_cap(self) -> None:
        """AC-010: a file or text over the cap is an input error (cap lowered for the test)."""
        big = self.root / "big.md"
        big.write_text("x" * 20, encoding="utf-8")
        with mock.patch.object(specs, "MAX_INPUT_BYTES", 10):
            with self.assertRaisesRegex(SpecError, r"big\.md:1: file is larger than 10 bytes"):
                specs.read_capped(big, "big.md")
            with self.assertRaisesRegex(SpecError, r"s\.md:1: file is larger than 10 bytes"):
                specs.parse_criteria("x" * 20, "s.md", "001")
        self.assertEqual(specs.read_capped(big, "big.md"), "x" * 20)

    def test_bom_is_stripped(self) -> None:
        """FR-001: a UTF-8 byte-order mark does not hide the first line."""
        path = self.root / "s.md"
        path.write_bytes(b"\xef\xbb\xbf- `AC-001` (required level: `unit`) x\n")
        text = specs.read_capped(path)
        self.assertEqual(len(specs.parse_criteria(text, "s.md", "001")), 1)


if __name__ == "__main__":
    unittest.main()
