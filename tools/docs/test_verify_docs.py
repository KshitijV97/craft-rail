import contextlib
import io
import subprocess
import tempfile
import unittest
from pathlib import Path

import verify_docs as v

MATRIX = "| Domain | Document | State | Sources |\n|---|---|---|---|\n| 1. Rules | `docs/rules.md` | exists | `src/`, `go.mod` |\n"


class UnitTest(unittest.TestCase):
    def test_looks_like_path(self):
        for span in ("docs/a.md", "internal/", "go.mod", "README.md", ".github/workflows/ci.yml"):
            self.assertTrue(v.looks_like_path(span), span)
        for span in ("@AGENTS.md", "craftrail status", "--base", "AC-001", "specs/<feature>/", "https://x.y/z", "/abs"):
            self.assertFalse(v.looks_like_path(span), span)

    def test_mermaid(self):
        good = (["flowchart LR", "A-->B"], ["%% note", "", "sequenceDiagram", "A->>B: hi"],
                ["---", "title: x", "---", "graph TD", "A-->B"])
        for body in good:
            self.assertIsNone(v.mermaid_problem(body), body)
        bad = ([], ["flowchrt LR", "A-->B"], ["flowchart XX", "A-->B"], ["flowchart LR"], ["---", "title: x"])
        for body in bad:
            self.assertIsNotNone(v.mermaid_problem(body), body)

    def test_fences(self):
        text = "a\n````md\n```mermaid\n```\n````\nb\n```\nnever closed"
        prose, blocks, unclosed = v.split_fences(text)
        self.assertEqual([line for _, line in prose], ["a", "b"])
        self.assertEqual([(n, lang) for n, lang, _ in blocks], [(2, "md")])
        self.assertEqual(unclosed, [7])

    def test_links_skip_code_and_read_references(self):
        prose = [(1, "[a](x.md) `[b](y.md)` [c](z.md \"title\")"), (2, "[ref]: w.md")]
        self.assertEqual([t for _, t in v.links(prose)], ["x.md", "z.md", "w.md"])

    def test_left_behind(self):
        rows = v.coverage(MATRIX)
        self.assertEqual(rows, [("docs/rules.md", ["src/", "go.mod"])])
        self.assertEqual(v.left_behind(rows, {"src/a.go"}), [("docs/rules.md", ["src/a.go"])])
        for changed in ({"src/a.go", "docs/rules.md"}, {"src/a_test.go"}, {"src/testdata/x"}, {"other.go"}, {"go.model"}):
            self.assertEqual(v.left_behind(rows, changed), [], changed)


class RunTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.write("src/a.go", "package a\n")
        self.write("go.mod", "module a\n")
        self.write("docs/rules.md", "# Rules\n\n[manifest](MANIFEST.md#top) [web](https://example.com)\n")
        self.write("docs/MANIFEST.md", MATRIX)
        self.write("README.md", "[docs](docs/rules.md)\n")
        self.git("init", "-q", "-b", "main")
        self.commit()

    def write(self, name, text):
        path = self.root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8")

    def git(self, *args):
        subprocess.run(["git", "-C", str(self.root), "-c", "user.name=T", "-c", "user.email=t@example.com",
                        "-c", "commit.gpgsign=false", *args], check=True, capture_output=True)

    def commit(self):
        self.git("add", "-A")
        self.git("commit", "-q", "-m", "x")

    def run_main(self, base="main"):
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            code = v.main(["--root", str(self.root), "--base", base])
        return code, out.getvalue()

    def test_clean(self):
        code, out = self.run_main()
        self.assertEqual(code, 0, out)
        self.assertIn("Open questions for a human: 0", out)
        self.assertNotIn("warning", out)

    def test_errors(self):
        cases = {
            "missing manifest path": ("docs/MANIFEST.md", MATRIX + "\n`docs/gone.md`\n", "no such file or folder: docs/gone.md"),
            "no matrix": ("docs/MANIFEST.md", "# Empty\n", "coverage matrix has no rows"),
            "broken link": ("docs/rules.md", "[x](gone.md)\n", "docs/rules.md:1: broken link: gone.md"),
            "broken README link": ("README.md", "[x](docs/gone.md)\n", "README.md:1: broken link"),
            "bad diagram": ("docs/rules.md", "```mermaid\nnope\n```\n", "unknown diagram type"),
            "open fence": ("docs/rules.md", "```mermaid\nflowchart LR\n", "never closed"),
        }
        for name, (path, text, message) in cases.items():
            with self.subTest(name):
                before = (self.root / path).read_text(encoding="utf-8")
                self.write(path, text)
                code, out = self.run_main()
                self.write(path, before)
                self.assertEqual(code, 1, out)
                self.assertIn(message, out)

    def test_questions_are_listed_but_pass(self):
        self.write("docs/rules.md", "[NEEDS HUMAN INPUT: who?] and `[NEEDS HUMAN INPUT: example]`\n")
        code, out = self.run_main()
        self.assertEqual(code, 0, out)
        self.assertIn("Open questions for a human: 1\n  docs/rules.md:1: who?", out)

    def test_source_change_warns_until_the_document_changes(self):
        self.git("checkout", "-q", "-b", "work")
        self.write("src/a.go", "package b\n")
        self.assertIn("warning: docs/rules.md did not change", self.run_main()[1])  # uncommitted
        self.commit()
        code, out = self.run_main()
        self.assertEqual(code, 0)
        self.assertIn("src/a.go", out)
        self.write("docs/rules.md", "# New rules\n")
        self.assertNotIn("warning", self.run_main()[1])

    def test_missing_base_is_said(self):
        self.assertIn("cannot compare with origin/none", self.run_main("origin/none")[1])


if __name__ == "__main__":
    unittest.main()
