"""Command-line entry point for ``craftrail``.

Exit codes follow ADR-013: ``2`` means the input or configuration is invalid.
"""

from __future__ import annotations

import argparse
import sys

from craftrail import __version__

EXIT_INVALID_INPUT = 2


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="craftrail",
        description="Compute each acceptance criterion's verification status from evidence.",
    )
    parser.add_argument("--version", action="version", version=f"craftrail {__version__}")
    parser.add_subparsers(dest="command", metavar="COMMAND")
    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    # No subcommands exist yet (`status` arrives in TASK-006), so argparse rejects any
    # command name itself, and a bare `craftrail` is a usage error.
    parser.parse_args(argv)
    parser.print_help(sys.stderr)
    return EXIT_INVALID_INPUT
