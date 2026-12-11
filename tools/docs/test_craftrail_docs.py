import unittest

import craftrail_docs as ext

TITLES = {"002": "Evidence is the core", "016": "One static binary", "025": "Fresh repository"}


def rw(text: str) -> str:
    return "\n".join(ext.rewrite(text.split("\n"), TITLES))


class RewriteTest(unittest.TestCase):
    def test_heading_drops_number(self):
        self.assertEqual(rw("# ADR-016: One static binary"), "# One static binary")

    def test_link_keeps_target_and_shows_title(self):
        self.assertEqual(
            rw("See [ADR-016](ADR-016-one-static-binary.md)."),
            "See [One static binary](ADR-016-one-static-binary.md).",
        )

    def test_bare_reference_becomes_italic_title(self):
        self.assertEqual(rw("Amended by ADR-016's rule (ADR-002)."), "Amended by *One static binary*'s rule (*Evidence is the core*).")

    def test_range(self):
        self.assertEqual(rw("Kept: ADR-002 to ADR-025 carried over"), "Kept: the decisions from *Evidence is the core* to *Fresh repository* carried over")

    def test_unknown_number(self):
        self.assertEqual(rw("Also ADR-001 is retired"), "Also an earlier decision is retired")

    def test_sentence_start_is_capitalised(self):
        self.assertEqual(rw("ADR-002 to ADR-025 moved. ADR-001 is retired."), "The decisions from *Evidence is the core* to *Fresh repository* moved. An earlier decision is retired.")

    def test_file_names_untouched(self):
        line = "[x](https://example.com/ADR-016-one-static-binary.md)"
        self.assertEqual(rw(line), line)

    def test_code_untouched(self):
        self.assertEqual(rw("Run `ADR-016` now"), "Run `ADR-016` now")
        fenced = "```text\nADR-016\n```"
        self.assertEqual(rw(fenced), fenced)

    def test_index_table_loses_number_column(self):
        table = (
            "| ADR | Decision | Status |\n"
            "|---|---|---|\n"
            "| [ADR-016](ADR-016-x.md) | One static binary | accepted; amended by ADR-025 |"
        )
        self.assertEqual(
            rw(table),
            "| Decision | Status |\n"
            "|---|---|\n"
            "| [One static binary](ADR-016-x.md) | accepted; amended by *Fresh repository* |",
        )

    def test_real_titles_load(self):
        titles = ext.load_titles()
        self.assertGreaterEqual(len(titles), 25)
        self.assertTrue(all(not t.startswith("ADR-") for t in titles.values()))


if __name__ == "__main__":
    unittest.main()
