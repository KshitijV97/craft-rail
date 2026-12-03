"""Read JUnit XML reports into per-run observations (FR-003).

A report says which checks ran and how each run ended. It says nothing CraftRail trusts
about commits or environments: ``<properties>`` and every other attribute are ignored,
and :func:`stamp` attaches the commit CraftRail observed itself (ADR-008).

Reports are untrusted input. A file that is too large, or that declares a DTD or an
entity, is rejected before any XML parsing happens.
"""

from __future__ import annotations

import xml.etree.ElementTree as ET
from collections.abc import Iterable
from dataclasses import dataclass
from pathlib import Path

from craftrail.status.model import Outcome, Result

# Per-file size cap in bytes. A module constant so a test can lower it.
MAX_REPORT_BYTES = 50 * 1024 * 1024

# Markers that would let a report declare entities. XML parsers read UTF-16 too, where
# the ASCII bytes are interleaved with NUL, so each marker is checked in all three forms.
_FORBIDDEN_MARKERS = (b"<!DOCTYPE", b"<!ENTITY")
_FORBIDDEN_FORMS = tuple(
    form
    for marker in _FORBIDDEN_MARKERS
    for form in (
        marker,
        marker.decode("ascii").encode("utf-16-le"),
        marker.decode("ascii").encode("utf-16-be"),
    )
)

_ROOT_TAGS = frozenset({"testsuites", "testsuite"})
_FAILED_TAGS = frozenset({"failure", "error"})
# Runs a retrying runner recorded before the final result (Maven Surefire). Each one is
# a failed run of the check, because a check that fails on any run is failing (ADR-004).
_EXTRA_FAILED_RUN_TAGS = frozenset({"rerunFailure", "rerunError", "flakyFailure", "flakyError"})


class JUnitError(ValueError):
    """A report could not be read as JUnit XML. The message names the file."""


@dataclass(frozen=True)
class Observation:
    """One run of one check as a report describes it, before CraftRail stamps a commit."""

    check: str
    outcome: Outcome


def parse_files(paths: Iterable[Path]) -> tuple[Observation, ...]:
    """Parse every report in the order given; runs are never deduplicated."""
    observations: list[Observation] = []
    for path in paths:
        observations.extend(parse_file(path))
    return tuple(observations)


def parse_file(path: Path) -> tuple[Observation, ...]:
    """Parse one report file into observations in document order."""
    try:
        with path.open("rb") as handle:
            data = handle.read(MAX_REPORT_BYTES + 1)
    except OSError as error:
        raise JUnitError(f"{path}: cannot read report: {error.strerror or error}") from error
    if len(data) > MAX_REPORT_BYTES:
        raise JUnitError(f"{path}: report is larger than {MAX_REPORT_BYTES} bytes")
    return parse_bytes(data, source=str(path))


def parse_bytes(data: bytes, *, source: str) -> tuple[Observation, ...]:
    """Parse report bytes. ``source`` names the file in error messages."""
    if any(form in data for form in _FORBIDDEN_FORMS):
        raise JUnitError(f"{source}: report declares a DTD or entity, which is not allowed")
    try:
        root = ET.fromstring(data)
    except ET.ParseError as error:
        raise JUnitError(f"{source}: malformed XML: {error}") from error
    if root.tag not in _ROOT_TAGS:
        raise JUnitError(
            f"{source}: root element is <{root.tag}>, expected <testsuites> or <testsuite>"
        )
    observations: list[Observation] = []
    for case in root.iter("testcase"):
        name = case.get("name")
        if not name:
            raise JUnitError(f"{source}: a <testcase> has no name attribute")
        check = f"{case.get('classname', '')}::{name}"
        tags = {child.tag for child in case}
        for child in case:
            if child.tag in _EXTRA_FAILED_RUN_TAGS:
                observations.append(Observation(check, Outcome.FAILED))
        if tags & _FAILED_TAGS:
            outcome = Outcome.FAILED
        elif "skipped" in tags:
            outcome = Outcome.SKIPPED
        else:
            outcome = Outcome.PASSED
        observations.append(Observation(check, outcome))
    return tuple(observations)


def stamp(observations: Iterable[Observation], commit: str | None) -> tuple[Result, ...]:
    """Turn observations into results stamped with ``commit`` (``None`` if unknown)."""
    return tuple(Result(o.check, o.outcome, commit) for o in observations)
