"""Markdown extension for the documentation site: show decisions by title, not ADR number.

The Markdown in docs/ stays as written; accepted ADRs are historical records
and are never edited for presentation. This rewrites the text only as the site
renders it:

- an ADR's heading "# ADR-016: Title" becomes "# Title";
- the decision index table loses its number column;
- a link whose text is "ADR-016" keeps its target and shows the title;
- "ADR-002 to ADR-015" becomes "the decisions from <title> to <title>";
- any other "ADR-016" becomes the title in italics.

Code spans and fenced code are left alone. Page URLs keep their numbered file
names, so existing links and the archived site's redirects keep working.

Load it by putting this folder on PYTHONPATH and listing `craftrail_docs`
under [project.markdown_extensions] in zensical.toml.
"""

from __future__ import annotations

import re
from pathlib import Path

from markdown.extensions import Extension
from markdown.preprocessors import Preprocessor

ADR_DIR = Path(__file__).resolve().parents[2] / "docs" / "adr"
UNKNOWN = "an earlier decision"

_HEADING = re.compile(r"^# ADR-(\d{3}):\s*(.+?)\s*$")
_TABLE_HEADER = re.compile(r"^\|\s*ADR\s*\|\s*Decision\s*\|\s*Status\s*\|\s*$")
_TABLE_RULE = re.compile(r"^\|\s*-+\s*\|\s*-+\s*\|\s*-+\s*\|\s*$")
_TABLE_ROW = re.compile(r"^\|\s*\[ADR-\d{3}\]\(([^)]+)\)\s*\|\s*(.+?)\s*\|\s*(.+?)\s*\|\s*$")
_LINK = re.compile(r"\[ADR-(\d{3})\]\(")
_RANGE = re.compile(r"\bADR-(\d{3}) to ADR-(\d{3})(?![-\d])")
_BARE = re.compile(r"\bADR-(\d{3})(?![-\d])")
_FENCE = re.compile(r"^\s*(```|~~~)")


def load_titles(adr_dir: Path = ADR_DIR) -> dict[str, str]:
    """Map each ADR number ("016") to its title, read from the record's heading."""
    titles: dict[str, str] = {}
    for path in sorted(adr_dir.glob("ADR-[0-9][0-9][0-9]-*.md")):
        with path.open(encoding="utf-8") as handle:
            for line in handle:
                match = _HEADING.match(line)
                if match:
                    titles[match.group(1)] = match.group(2)
                    break
    return titles


def _rewrite_text(text: str, titles: dict[str, str]) -> str:
    """Rewrite ADR references in prose that contains no code spans."""

    def title(number: str) -> str:
        return titles.get(number, UNKNOWN)

    def italic(number: str) -> str:
        return f"*{titles[number]}*" if number in titles else UNKNOWN

    def at_sentence_start(match: re.Match) -> bool:
        before = match.string[: match.start()].rstrip()
        return not before or before[-1] in ".!?|"

    def sentence(match: re.Match, replacement: str) -> str:
        if at_sentence_start(match) and replacement[:1].islower():
            return replacement[0].upper() + replacement[1:]
        return replacement

    text = _LINK.sub(lambda m: f"[{title(m.group(1))}](", text)
    text = _RANGE.sub(
        lambda m: sentence(m, f"the decisions from {italic(m.group(1))} to {italic(m.group(2))}"),
        text,
    )
    return _BARE.sub(lambda m: sentence(m, italic(m.group(1))), text)


def rewrite_line(line: str, titles: dict[str, str]) -> str:
    """Rewrite one line of Markdown that is not inside fenced code."""
    match = _HEADING.match(line)
    if match:
        return f"# {match.group(2)}"
    if _TABLE_HEADER.match(line):
        return "| Decision | Status |"
    match = _TABLE_ROW.match(line)
    if match:
        target, decision, status = match.groups()
        line = f"| [{decision}]({target}) | {status} |"
    # Odd-numbered pieces are inline code spans.
    pieces = line.split("`")
    for index in range(0, len(pieces), 2):
        pieces[index] = _rewrite_text(pieces[index], titles)
    return "`".join(pieces)


def rewrite(lines: list[str], titles: dict[str, str]) -> list[str]:
    out: list[str] = []
    in_fence = False
    after_header = False
    for line in lines:
        if _FENCE.match(line):
            in_fence = not in_fence
            out.append(line)
            continue
        if in_fence:
            out.append(line)
            continue
        if after_header and _TABLE_RULE.match(line):
            out.append("|---|---|")
            after_header = False
            continue
        after_header = bool(_TABLE_HEADER.match(line))
        out.append(rewrite_line(line, titles))
    return out


class _DecisionTitles(Preprocessor):
    def __init__(self, md, titles: dict[str, str]):
        super().__init__(md)
        self.titles = titles

    def run(self, lines: list[str]) -> list[str]:
        return rewrite(lines, self.titles)


class CraftRailDocsExtension(Extension):
    def extendMarkdown(self, md):
        # Priority 40 runs after normalisation and before fenced-code
        # extraction, so fences are still visible as text here.
        md.preprocessors.register(_DecisionTitles(md, load_titles()), "craftrail_decision_titles", 40)


def makeExtension(**kwargs):
    return CraftRailDocsExtension(**kwargs)
