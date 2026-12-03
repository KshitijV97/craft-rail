"""Read acceptance criteria, links, and waivers from a repository's spec files.

Criteria come from ``specs/NNN-name/spec.md``; links and waivers come from two tables in
``specs/NNN-name/verification.md`` (ADR-015). The parse functions take text and a path label
so a caller can feed them text from ``git show``; only :func:`load_specs` and
:func:`read_capped` touch the file system, and neither writes anything (NFR-003).

Every input error raises :class:`SpecError` with a message of the form ``path:line: message``
(FR-007, AC-010).
"""

from __future__ import annotations

import re
from collections.abc import Iterator
from dataclasses import dataclass
from pathlib import Path

from craftrail.status.model import Criterion, Level, Link, Waiver

# Each input file is read up to this many bytes; a larger file is an input error.
MAX_INPUT_BYTES = 50 * 1024 * 1024

LINKS_HEADING = "Verification links"
WAIVERS_HEADING = "Waivers"
LINK_COLUMNS = ("Criterion", "Check", "Level", "Dependencies")
WAIVER_COLUMNS = ("Criterion", "Approver", "Reason", "Scope")

_FEATURE_DIR = re.compile(r"^(\d{3})-")
_EXAMPLE_PREFIX = "000-example"
_CRITERION_ID = re.compile(r"^AC-\d+$")
_CRITERION_BULLET_START = re.compile(r"^\s*[-*+]\s+`(AC-\d+)`")
_CRITERION_BULLET = re.compile(r"^\s*[-*+]\s+`(AC-\d+)`\s*\(required level:\s*`([^`]*)`\)")
_FENCE = re.compile(r"^ {0,3}(`{3,}|~{3,})")
_HEADING = re.compile(r"^ {0,3}(#{1,6})\s+(.*?)\s*#*\s*$")
_SEPARATOR_CELL = re.compile(r"^:?-+:?$")
# Dependencies cells that mean "nothing" for the integration-link check.
_EMPTY_MARKERS = frozenset({"", "-", "—", "n/a", "none"})


class SpecError(Exception):
    """An input error. The message is ``path:line: message``."""

    def __init__(self, path: str, line: int, message: str) -> None:
        super().__init__(f"{path}:{line}: {message}")
        self.path = path
        self.line = line


@dataclass(frozen=True)
class FeatureSpecs:
    """Criteria, links, and waivers of one adopted feature. Link and waiver criteria are keys."""

    feature: str
    criteria: tuple[Criterion, ...]
    links: tuple[Link, ...]
    waivers: tuple[Waiver, ...]


@dataclass(frozen=True)
class RepositorySpecs:
    """Everything read from a repository root, in folder-name order."""

    features: tuple[FeatureSpecs, ...]
    not_adopted: tuple[str, ...]  # folder names of features without the links heading

    @property
    def criteria(self) -> tuple[Criterion, ...]:
        return tuple(c for f in self.features for c in f.criteria)

    @property
    def links(self) -> tuple[Link, ...]:
        return tuple(x for f in self.features for x in f.links)

    @property
    def waivers(self) -> tuple[Waiver, ...]:
        return tuple(x for f in self.features for x in f.waivers)


def read_capped(path: Path, label: str | None = None) -> str:
    """Read a UTF-8 text file of at most ``MAX_INPUT_BYTES``; raise ``SpecError`` otherwise."""
    name = label or str(path)
    try:
        with path.open("rb") as handle:
            data = handle.read(MAX_INPUT_BYTES + 1)
    except OSError as exc:
        raise SpecError(name, 1, f"cannot read file: {exc.strerror or exc}") from exc
    if len(data) > MAX_INPUT_BYTES:
        raise SpecError(name, 1, f"file is larger than {MAX_INPUT_BYTES} bytes")
    try:
        return data.decode("utf-8-sig")
    except UnicodeDecodeError as exc:
        raise SpecError(name, 1, "file is not valid UTF-8") from exc


def _lines(text: str, path: str) -> list[str]:
    if len(text.encode("utf-8")) > MAX_INPUT_BYTES:
        raise SpecError(path, 1, f"file is larger than {MAX_INPUT_BYTES} bytes")
    return text.replace("\r\n", "\n").replace("\r", "\n").split("\n")


def _outside_fences(lines: list[str]) -> Iterator[tuple[int, str]]:
    """Yield ``(line number, line)`` for lines outside fenced code blocks (fences excluded)."""
    fence: str | None = None
    for number, line in enumerate(lines, start=1):
        match = _FENCE.match(line)
        if fence is None:
            if match:
                fence = match.group(1)
            else:
                yield number, line
        elif match and match.group(1)[0] == fence[0] and len(match.group(1)) >= len(fence):
            fence = None


def has_links_heading(verification_text: str) -> bool:
    """Whether the feature has adopted ``craftrail status`` (the links heading is present)."""
    return any(
        _heading_name(line) == LINKS_HEADING
        for _, line in _outside_fences(_lines(verification_text, "<text>"))
    )


def _heading_name(line: str) -> str | None:
    match = _HEADING.match(line)
    if match and len(match.group(1)) == 2:
        return match.group(2)
    return None


def parse_criteria(text: str, path: str, feature: str) -> tuple[Criterion, ...]:
    """Parse criterion bullets from a ``spec.md`` text, in file order."""
    found: dict[str, int] = {}
    criteria: list[Criterion] = []
    for number, line in _outside_fences(_lines(text, path)):
        if not _CRITERION_BULLET_START.match(line):
            continue
        match = _CRITERION_BULLET.match(line)
        if not match:
            raise SpecError(
                path,
                number,
                "criterion has no required level; expected "
                "'- `AC-001` (required level: `unit`) ...'",
            )
        criterion_id, level_text = match.groups()
        level = _level(level_text, path, number)
        if criterion_id in found:
            raise SpecError(
                path,
                number,
                f"duplicate criterion {criterion_id} (first defined on line {found[criterion_id]})",
            )
        found[criterion_id] = number
        criteria.append(Criterion(feature, criterion_id, level))
    return tuple(criteria)


def _level(text: str, path: str, line: int) -> Level:
    try:
        return Level(text.strip())
    except ValueError:
        known = ", ".join(level.value for level in Level)
        raise SpecError(
            path, line, f"unknown level {text.strip()!r}; expected one of {known}"
        ) from None


def _split_row(line: str) -> list[str]:
    body = line.strip()[1:]  # rows always start with "|" (see _is_row)
    if body.endswith("|") and not body.endswith("\\|"):
        body = body[:-1]
    cells = re.split(r"(?<!\\)\|", body)
    return [cell.strip().replace("\\|", "|") for cell in cells]


def _unquote(cell: str) -> str:
    if len(cell) >= 2 and cell.startswith("`") and cell.endswith("`"):
        return cell[1:-1].strip()
    return cell


def _is_row(line: str) -> bool:
    return line.lstrip().startswith("|")


def _read_table(
    lines: list[tuple[int, str]], heading_line: int, columns: tuple[str, ...], path: str
) -> list[tuple[int, list[str]]]:
    """Read the one table under a heading; return ``(line number, cells)`` for each data row."""
    index = 0
    while index < len(lines) and not _is_row(lines[index][1]):
        index += 1
    if index >= len(lines):
        raise SpecError(path, heading_line, f"no table under the '## {_name_of(columns)}' heading")
    number, header_line = lines[index]
    header = _split_row(header_line)
    if tuple(header) != columns:
        raise SpecError(
            path,
            number,
            f"table header must be | {' | '.join(columns)} |, got {header_line.strip()!r}",
        )
    if index + 1 >= len(lines) or not _is_row(lines[index + 1][1]):
        raise SpecError(path, number, "table header is not followed by a separator row")
    sep_number, sep_line = lines[index + 1]
    separator = _split_row(sep_line)
    if len(separator) != len(columns) or not all(_SEPARATOR_CELL.match(c) for c in separator):
        raise SpecError(path, sep_number, "malformed table separator row")
    rows: list[tuple[int, list[str]]] = []
    index += 2
    while index < len(lines) and _is_row(lines[index][1]):
        number, row_line = lines[index]
        cells = _split_row(row_line)
        if len(cells) != len(columns):
            raise SpecError(
                path,
                number,
                f"malformed table row: expected {len(columns)} cells, got {len(cells)}",
            )
        rows.append((number, cells))
        index += 1
    for number, line in lines[index:]:
        if _is_row(line):
            raise SpecError(path, number, "a second table under the same heading")
    return rows


def _name_of(columns: tuple[str, ...]) -> str:
    return LINKS_HEADING if columns == LINK_COLUMNS else WAIVERS_HEADING


def _sections(lines: list[str], path: str) -> dict[str, tuple[int, list[tuple[int, str]]]]:
    """Map each wanted level-2 heading to ``(heading line, body lines)``; reject repeats."""
    wanted = {LINKS_HEADING, WAIVERS_HEADING}
    sections: dict[str, tuple[int, list[tuple[int, str]]]] = {}
    current: list[tuple[int, str]] | None = None
    for number, line in _outside_fences(lines):
        match = _HEADING.match(line)
        if match:
            current = None
            name = match.group(2) if len(match.group(1)) == 2 else None
            if name in wanted:
                if name in sections:
                    raise SpecError(
                        path,
                        number,
                        f"duplicate '## {name}' heading (first on line {sections[name][0]})",
                    )
                current = []
                sections[name] = (number, current)
        elif current is not None:
            current.append((number, line))
    return sections


def _criterion_key(cell: str, feature: str, known: frozenset[str], path: str, number: int) -> str:
    criterion_id = _unquote(cell)
    if not _CRITERION_ID.match(criterion_id):
        raise SpecError(path, number, f"criterion cell {cell!r} is not an ID like AC-001")
    if criterion_id not in known:
        raise SpecError(
            path, number, f"criterion {criterion_id} is not defined in feature {feature}'s spec.md"
        )
    return f"{feature}:{criterion_id}"


def parse_verification(
    text: str, path: str, feature: str, criteria: tuple[Criterion, ...]
) -> tuple[tuple[Link, ...], tuple[Waiver, ...]]:
    """Parse the links and waivers tables of a ``verification.md`` text.

    ``criteria`` are the feature's criteria; a link or waiver naming any other ID is an error.
    The caller decides adoption first (:func:`has_links_heading`); a text without the links
    heading raises here.
    """
    lines = _lines(text, path)
    sections = _sections(lines, path)
    if LINKS_HEADING not in sections:
        raise SpecError(path, 1, f"missing '## {LINKS_HEADING}' heading")
    known = frozenset(c.id for c in criteria if c.feature == feature)

    heading_line, body = sections[LINKS_HEADING]
    links: list[Link] = []
    seen_links: dict[tuple[str, str], int] = {}
    for number, cells in _read_table(body, heading_line, LINK_COLUMNS, path):
        criterion, check, level_cell, dependencies = cells
        key = _criterion_key(criterion, feature, known, path, number)
        check = _unquote(check)
        if not check:
            raise SpecError(path, number, "link has an empty Check cell")
        level = _level(_unquote(level_cell), path, number)
        if level is Level.INTEGRATION and dependencies.strip().lower() in _EMPTY_MARKERS:
            raise SpecError(path, number, "an integration link needs a Dependencies cell")
        if (key, check) in seen_links:
            raise SpecError(
                path,
                number,
                f"duplicate link for {key} and check {check!r} "
                f"(first on line {seen_links[(key, check)]})",
            )
        seen_links[(key, check)] = number
        links.append(Link(key, check, level))

    waivers: list[Waiver] = []
    if WAIVERS_HEADING in sections:
        heading_line, body = sections[WAIVERS_HEADING]
        seen_waivers: dict[str, int] = {}
        for number, cells in _read_table(body, heading_line, WAIVER_COLUMNS, path):
            criterion, approver, reason, scope = cells
            key = _criterion_key(criterion, feature, known, path, number)
            for label, value in (("approver", approver), ("reason", reason), ("scope", scope)):
                if not value:
                    raise SpecError(path, number, f"waiver for {key} has an empty {label} cell")
            if key in seen_waivers:
                raise SpecError(
                    path, number, f"duplicate waiver for {key} (first on line {seen_waivers[key]})"
                )
            seen_waivers[key] = number
            waivers.append(Waiver(key, approver, reason, scope))
    return tuple(links), tuple(waivers)


def parse_feature(
    feature: str, spec_text: str, spec_path: str, verification_text: str, verification_path: str
) -> FeatureSpecs | None:
    """Parse one feature from texts. Return ``None`` if it has not adopted ``craftrail status``."""
    if not any(
        _heading_name(line) == LINKS_HEADING
        for _, line in _outside_fences(_lines(verification_text, verification_path))
    ):
        return None
    criteria = parse_criteria(spec_text, spec_path, feature)
    links, waivers = parse_verification(verification_text, verification_path, feature, criteria)
    return FeatureSpecs(feature, criteria, links, waivers)


def load_specs(root: Path) -> RepositorySpecs:
    """Read every adopted feature under ``root/specs``.

    Folders named ``000-example*`` and folders not named ``NNN-name`` are never judged.
    A feature whose ``verification.md`` is missing or lacks the links heading is reported in
    ``not_adopted`` and skipped. A missing ``specs`` folder gives an empty result.
    """
    specs_dir = root / "specs"
    folders = sorted(p for p in specs_dir.iterdir() if p.is_dir()) if specs_dir.is_dir() else []
    features: list[FeatureSpecs] = []
    not_adopted: list[str] = []
    ids: dict[str, str] = {}
    for folder in folders:
        match = _FEATURE_DIR.match(folder.name)
        if not match or folder.name.startswith(_EXAMPLE_PREFIX):
            continue
        feature = match.group(1)
        if feature in ids:
            raise SpecError(
                f"specs/{folder.name}",
                1,
                f"feature number {feature} is also used by {ids[feature]}",
            )
        ids[feature] = f"specs/{folder.name}"
        verification = folder / "verification.md"
        if not verification.is_file():
            not_adopted.append(folder.name)
            continue
        verification_label = f"specs/{folder.name}/verification.md"
        verification_text = read_capped(verification, verification_label)
        if not has_links_heading(verification_text):
            not_adopted.append(folder.name)
            continue
        spec_label = f"specs/{folder.name}/spec.md"
        spec = folder / "spec.md"
        if not spec.is_file():
            raise SpecError(spec_label, 1, "spec.md is missing")
        parsed = parse_feature(
            feature,
            read_capped(spec, spec_label),
            spec_label,
            verification_text,
            verification_label,
        )
        assert parsed is not None  # adoption was checked above
        features.append(parsed)
    return RepositorySpecs(tuple(features), tuple(not_adopted))
