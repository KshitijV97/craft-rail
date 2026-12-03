"""Tests for the ``craftrail`` package skeleton (feature 002, TASK-001)."""

from __future__ import annotations

import contextlib
import io
import os
import pkgutil
import subprocess
import sys
import unittest
from pathlib import Path

import craftrail
from craftrail import cli

ROOT = Path(__file__).resolve().parents[1]
SRC = ROOT / "src"

# Optional adapters may import third-party packages; the core may not (ADR-005, NFR-001).
OPTIONAL_ADAPTERS = {"craftrail.mcp_server"}


def run_module(*args: str) -> subprocess.CompletedProcess[str]:
    env = {**os.environ, "PYTHONPATH": str(SRC)}
    return subprocess.run(
        [sys.executable, "-m", "craftrail", *args],
        capture_output=True,
        text=True,
        env=env,
        check=False,
    )


class CliTests(unittest.TestCase):
    def test_version_flag_prints_package_version(self) -> None:
        out = io.StringIO()
        with contextlib.redirect_stdout(out), self.assertRaises(SystemExit) as exit_info:
            cli.main(["--version"])
        self.assertEqual(exit_info.exception.code, 0)
        self.assertEqual(out.getvalue().strip(), f"craftrail {craftrail.__version__}")

    def test_no_command_is_a_usage_error(self) -> None:
        err = io.StringIO()
        with contextlib.redirect_stderr(err):
            code = cli.main([])
        self.assertEqual(code, cli.EXIT_INVALID_INPUT)
        self.assertIn("usage: craftrail", err.getvalue())

    def test_unknown_command_is_a_usage_error(self) -> None:
        err = io.StringIO()
        with contextlib.redirect_stderr(err), self.assertRaises(SystemExit) as exit_info:
            cli.main(["status"])
        self.assertEqual(exit_info.exception.code, cli.EXIT_INVALID_INPUT)

    def test_python_dash_m_entry_point(self) -> None:
        result = run_module("--version")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout.strip(), f"craftrail {craftrail.__version__}")


class StandardLibraryOnlyTests(unittest.TestCase):
    """AC-011: the core needs no third-party package."""

    def test_core_modules_import_with_only_the_standard_library(self) -> None:
        modules = sorted(
            info.name
            for info in pkgutil.walk_packages(craftrail.__path__, prefix="craftrail.")
            if info.name not in OPTIONAL_ADAPTERS and not info.name.endswith(".__main__")
        )
        self.assertIn("craftrail.cli", modules)
        # -I ignores PYTHONPATH and user site; -S skips site-packages entirely, so any
        # third-party import fails. The sys.modules check also reports any non-standard
        # module that loads without failing, such as one found on an unexpected path.
        code = (
            "import importlib, sys\n"
            f"sys.path.insert(0, {str(SRC)!r})\n"
            f"for name in {modules!r}:\n"
            "    importlib.import_module(name)\n"
            "allowed = set(sys.stdlib_module_names) | {'craftrail', '__main__'}\n"
            "extra = sorted({m.split('.')[0] for m in sys.modules} - allowed)\n"
            "print(','.join(extra))\n"
        )
        result = subprocess.run(
            [sys.executable, "-I", "-S", "-c", code],
            capture_output=True,
            text=True,
            check=False,
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout.strip(), "", "non-standard-library modules loaded")


if __name__ == "__main__":
    unittest.main()
