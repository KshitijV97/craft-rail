"""CraftRail evidence files: stamped check results as JSON (feature 002, FR-003, ADR-008).

An evidence file is trusted only as far as the schema defines it: unknown keys, unknown
outcomes and wrong types are rejected. The commit inside is one CraftRail wrote.
"""

from __future__ import annotations

import json
from collections.abc import Iterable
from dataclasses import dataclass
from pathlib import Path
from typing import Any

from craftrail.status.model import Outcome, Result

__all__ = ["MAX_BYTES", "SCHEMA", "Evidence", "EvidenceError", "read_evidence", "write_evidence"]

SCHEMA = "craftrail.evidence/1"
MAX_BYTES = 50 * 1024 * 1024


class EvidenceError(Exception):
    """An evidence file could not be written or is not valid. The message names the file."""


@dataclass(frozen=True)
class Evidence:
    """The contents of one evidence file."""

    environment: str
    results: tuple[Result, ...]


def write_evidence(path: Path, results: Iterable[Result], environment: str) -> None:
    """Write ``results`` to ``path``. Identical inputs give byte-identical files."""
    ordered = sorted(
        results,
        key=lambda r: (r.check, r.outcome.value, r.commit is not None, r.commit or ""),
    )
    document = {
        "schema": SCHEMA,
        "environment": environment,
        "results": [
            {"check": r.check, "outcome": r.outcome.value, "commit": r.commit} for r in ordered
        ],
    }
    text = json.dumps(document, sort_keys=True, indent=2, ensure_ascii=False) + "\n"
    try:
        Path(path).write_bytes(text.encode("utf-8"))
    except OSError as exc:
        raise EvidenceError(f"{path}: cannot write evidence file: {exc.strerror or exc}") from exc


def _pairs(pairs: list[tuple[str, Any]]) -> dict[str, Any]:
    keys = [k for k, _ in pairs]
    if len(set(keys)) != len(keys):
        raise ValueError("duplicate key in an object")
    return dict(pairs)


def read_evidence(path: Path) -> Evidence:
    """Read and strictly validate an evidence file."""
    try:
        with open(path, "rb") as handle:
            raw = handle.read(MAX_BYTES + 1)
    except OSError as exc:
        raise EvidenceError(f"{path}: cannot read evidence file: {exc.strerror or exc}") from exc
    if len(raw) > MAX_BYTES:
        raise EvidenceError(f"{path}: evidence file is larger than {MAX_BYTES} bytes")
    try:
        data = json.loads(raw.decode("utf-8"), object_pairs_hook=_pairs)
    except (UnicodeDecodeError, ValueError) as exc:
        raise EvidenceError(f"{path}: not valid JSON: {exc}") from exc
    return _validate(path, data)


def _validate(path: Path, data: object) -> Evidence:
    def bad(message: str) -> EvidenceError:
        return EvidenceError(f"{path}: {message}")

    if not isinstance(data, dict):
        raise bad("top level must be a JSON object")
    if data.get("schema") != SCHEMA:
        raise bad(f"unknown schema {data.get('schema')!r}, expected {SCHEMA!r}")
    if set(data) != {"schema", "environment", "results"}:
        raise bad("top level must have exactly the keys schema, environment, results")
    environment = data["environment"]
    if not isinstance(environment, str):
        raise bad("environment must be a string")
    entries = data["results"]
    if not isinstance(entries, list):
        raise bad("results must be a list")
    results: list[Result] = []
    for index, entry in enumerate(entries):
        where = f"results[{index}]"
        if not isinstance(entry, dict) or set(entry) != {"check", "outcome", "commit"}:
            raise bad(f"{where} must be an object with exactly check, outcome, commit")
        check, outcome, commit = entry["check"], entry["outcome"], entry["commit"]
        if not isinstance(check, str) or not check:
            raise bad(f"{where}.check must be a non-empty string")
        if not isinstance(outcome, str) or outcome not in {o.value for o in Outcome}:
            raise bad(f"{where}.outcome {outcome!r} is not one of passed, failed, skipped")
        if commit is not None and not isinstance(commit, str):
            raise bad(f"{where}.commit must be a string or null")
        results.append(Result(check=check, outcome=Outcome(outcome), commit=commit))
    return Evidence(environment=environment, results=tuple(results))
