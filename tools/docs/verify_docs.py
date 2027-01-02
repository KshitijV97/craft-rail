"""Check the repository's documentation. Run it through scripts/verify-docs.sh.

Errors (exit 1):
- a path written as code in docs/MANIFEST.md does not exist;
- a relative link in docs/ or README.md does not lead to a file or folder;
- a fenced block is never closed, or a Mermaid block has no valid header.

Reported, but never an error:
- every open [NEEDS HUMAN INPUT: ...] question;
- source files that changed while the document that covers them, according to
  the coverage matrix in docs/MANIFEST.md, did not.

Standard library only, and no network.
"""

from __future__ import annotations

import argparse
import re
import subprocess
import sys
from pathlib import Path
from urllib.parse import unquote

MANIFEST = "docs/MANIFEST.md"
EXTRA_PAGES = ("README.md", "AGENTS.md", "CLAUDE.md", "GLOSSARY.md", "CHANGELOG.md")

MERMAID_HEADERS = (
    "flowchart", "graph", "sequenceDiagram", "classDiagram", "stateDiagram",
    "stateDiagram-v2", "erDiagram", "journey", "gantt", "pie", "quadrantChart",
    "requirementDiagram", "gitGraph", "mindmap", "timeline", "C4Context",
    "C4Container", "C4Component", "C4Dynamic", "C4Deployment", "sankey-beta",
    "xychart-beta", "block-beta", "packet-beta", "architecture-beta", "kanban",
)
DIRECTIONS = ("TB", "TD", "BT", "RL", "LR")

_FENCE = re.compile(r"^(?:\s*>)*\s*(`{3,}|~{3,})\s*(.*)$")
_CODE = re.compile(r"(`+)(.+?)\1")
_LINK = re.compile(r"\]\(\s*(<[^>]*>|[^)\s]+)(?:\s+[\"'(][^)]*)?\s*\)")
_REFERENCE = re.compile(r"^\s{0,3}\[[^\]^][^\]]*\]:\s*(<[^>]*>|\S+)")
_EXTERNAL = re.compile(r"^(?:[A-Za-z][A-Za-z0-9+.-]*:|//|#)")
_QUESTION = re.compile(r"\[NEEDS HUMAN INPUT:?\s*([^\]]*)\]")
_ROOT_FILE = re.compile(r"^[A-Za-z0-9_.-]+\.(?:md|go|yml|yaml|toml|txt|json|mod|sum|sh|py)$")
_MATRIX_ROW = re.compile(r"^\|\s*\d+\.\s")


def split_fences(text: str) -> tuple[list[tuple[int, str]], list[tuple[int, str, list[str]]], list[int]]:
    """Return prose lines, fenced blocks (line, language, body) and unclosed fences."""
    prose, blocks, unclosed = [], [], []
    marker, start, info, body = "", 0, "", []
    for number, line in enumerate(text.splitlines(), 1):
        match = _FENCE.match(line)
        if marker:
            closes = match and match[1][0] == marker[0] and len(match[1]) >= len(marker) and not match[2].strip()
            if closes:
                blocks.append((start, info, body))
                marker = ""
            else:
                body.append(line)
        elif match and not (match[1][0] == "`" and "`" in match[2]):
            marker, start, body = match[1], number, []
            info = (match[2].split() or [""])[0].strip("{}.").lower()
        else:
            prose.append((number, line))
    if marker:
        unclosed.append(start)
    return prose, blocks, unclosed


def looks_like_path(span: str) -> bool:
    if not span or re.search(r"[\s*<>{}$|()@:]", span) or span.startswith(("-", "/")):
        return False
    return "/" in span or bool(_ROOT_FILE.match(span))


def manifest_paths(text: str) -> list[tuple[int, str]]:
    prose, _, _ = split_fences(text)
    return [(n, m[2]) for n, line in prose for m in _CODE.finditer(line) if looks_like_path(m[2])]


def coverage(text: str) -> list[tuple[str, list[str]]]:
    """Read the coverage matrix: each document and the sources that govern it."""
    rows = []
    for line in text.splitlines():
        if not _MATRIX_ROW.match(line):
            continue
        cells = [cell.strip() for cell in line.strip().strip("|").split("|")]
        if len(cells) < 3:
            continue
        document = _CODE.search(cells[1])
        sources = [m[2] for m in _CODE.finditer(cells[-1])]
        if document and sources:
            rows.append((document[2], sources))
    return rows


def links(prose: list[tuple[int, str]]) -> list[tuple[int, str]]:
    out = []
    for number, line in prose:
        line = _CODE.sub("", line)
        targets = [m[1] for m in _LINK.finditer(line)]
        reference = _REFERENCE.match(line)
        if reference:
            targets.append(reference[1])
        out += [(number, t.strip("<>")) for t in targets]
    return out


def broken_link(page: Path, target: str) -> bool:
    if _EXTERNAL.match(target):
        return False
    path = unquote(re.split(r"[?#]", target)[0])
    return path.startswith("/") or not (page.parent / path).exists()


def mermaid_problem(body: list[str]) -> str | None:
    lines = [line.strip() for line in body]
    if lines and lines[0] == "---":  # front matter
        if "---" not in lines[1:]:
            return "front matter is never closed"
        lines = lines[lines.index("---", 1) + 1:]
    lines = [line for line in lines if line and not line.startswith("%%")]
    if not lines:
        return "the diagram is empty"
    words = lines[0].rstrip(";").split()
    if words[0] not in MERMAID_HEADERS:
        return f"unknown diagram type {words[0]!r}"
    if words[0] in ("flowchart", "graph") and len(words) > 1 and words[1] not in DIRECTIONS:
        return f"unknown direction {words[1]!r}"
    if len(lines) == 1:
        return "the diagram has a header but no content"
    return None


def covers(source: str, path: str) -> bool:
    if path.endswith("_test.go") or "/testdata/" in path:
        return False
    return path.startswith(source) if source.endswith("/") else path == source


def left_behind(rows: list[tuple[str, list[str]]], changed: set[str]) -> list[tuple[str, list[str]]]:
    """Documents that did not change although a source that governs them did."""
    out = []
    for document, sources in rows:
        if document in changed:
            continue
        hits = sorted(p for p in changed if any(covers(s, p) for s in sources))
        if hits:
            out.append((document, hits))
    return out


def git(root: Path, *args: str) -> str | None:
    try:
        done = subprocess.run(["git", "-C", str(root), *args], capture_output=True, text=True, encoding="utf-8")
    except OSError:
        return None
    return done.stdout if done.returncode == 0 else None


def changed_files(root: Path, base: str) -> tuple[set[str], bool]:
    """Files changed since the merge base with base, committed or not.

    The second value is False when base could not be compared, so only
    uncommitted changes are included.
    """
    fork = (git(root, "merge-base", base, "HEAD") or "").strip()
    outputs = [
        git(root, "diff", "--name-only", "--no-renames", "-z", fork or "HEAD"),
        git(root, "ls-files", "--others", "--exclude-standard", "-z"),
    ]
    return {p for out in outputs if out for p in out.split("\0") if p}, bool(fork)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(prog="verify-docs", description="Check the documentation.")
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parents[2], help=argparse.SUPPRESS)
    parser.add_argument("--base", default="origin/main", help="branch to compare source changes with (default: %(default)s)")
    args = parser.parse_args(argv)
    root = args.root

    manifest = root / MANIFEST
    if not manifest.is_file():
        print(f"error: {MANIFEST} is missing")
        return 1
    manifest_text = manifest.read_text(encoding="utf-8")
    errors, questions, diagrams, link_count = [], [], 0, 0

    paths = manifest_paths(manifest_text)
    errors += [f"{MANIFEST}:{n}: no such file or folder: {p}" for n, p in paths if not (root / p).exists()]
    rows = coverage(manifest_text)
    if not rows:
        errors.append(f"{MANIFEST}: the coverage matrix has no rows")

    pages = sorted((root / "docs").rglob("*.md")) + [root / p for p in EXTRA_PAGES if (root / p).is_file()]
    for page in pages:
        name = page.relative_to(root).as_posix()
        prose, blocks, unclosed = split_fences(page.read_text(encoding="utf-8"))
        errors += [f"{name}:{n}: this fenced block is never closed" for n in unclosed]
        for number, language, body in blocks:
            if language == "mermaid":
                diagrams += 1
                problem = mermaid_problem(body)
                if problem:
                    errors.append(f"{name}:{number}: Mermaid: {problem}")
        for number, target in links(prose):
            link_count += 1
            if broken_link(page, target):
                errors.append(f"{name}:{number}: broken link: {target}")
        for number, line in prose:
            questions += [(name, number, q.strip()) for q in _QUESTION.findall(_CODE.sub("", line))]

    print(f"Checked {len(pages)} pages, {len(paths)} manifest paths, {link_count} links and {diagrams} diagrams.")

    print(f"\nOpen questions for a human: {len(questions)}")
    for name, number, question in questions:
        print(f"  {name}:{number}: {question}")

    changed, compared = changed_files(root, args.base)
    behind = left_behind(rows, changed)
    if not compared:
        print(f"\nNote: cannot compare with {args.base}, so only uncommitted changes were considered.")
    for document, hits in behind:
        shown = ", ".join(hits[:5]) + (f" and {len(hits) - 5} more" if len(hits) > 5 else "")
        print(f"\nwarning: {document} did not change, but its sources did: {shown}")
    if behind:
        print("Update each document, or say in the pull request why it is still accurate.")

    if errors:
        print(f"\n{len(errors)} errors:" if len(errors) > 1 else "\n1 error:")
        for error in errors:
            print(f"  {error}")
        return 1
    print("\nNo errors.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
