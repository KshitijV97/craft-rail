"""Value types for verification status. No file, process, or network access."""

from __future__ import annotations

from dataclasses import dataclass
from enum import Enum


class Level(str, Enum):
    """Verification level of a check (ADR-007, ADR-009).

    ``unit`` < ``component`` < ``integration`` < ``acceptance`` is one ordered chain.
    The other three are separate kinds that must match exactly.
    """

    UNIT = "unit"
    COMPONENT = "component"
    INTEGRATION = "integration"
    ACCEPTANCE = "acceptance"
    CONTRACT = "contract"
    ARCHITECTURE = "architecture"
    NON_FUNCTIONAL = "non-functional"


class Outcome(str, Enum):
    """Result of one run of one check. A runner error counts as ``FAILED``."""

    PASSED = "passed"
    FAILED = "failed"
    SKIPPED = "skipped"


class Status(str, Enum):
    """Verification status of an acceptance criterion (ADR-004)."""

    UNLINKED = "unlinked"
    PENDING = "pending"
    FAILING = "failing"
    VERIFIED = "verified"
    WAIVED = "waived"


class Reason(str, Enum):
    """Why a criterion is not verified (FR-004). One code per criterion."""

    NO_LINK = "no-link"
    NO_EVIDENCE = "no-evidence"
    STALE = "stale"
    SKIPPED = "skipped"
    FAILED = "failed"
    BELOW_LEVEL = "below-level"
    CHECK_NOT_FOUND = "check-not-found"


@dataclass(frozen=True, order=True)
class Criterion:
    """An acceptance criterion and the verification level it requires."""

    feature: str
    id: str
    required_level: Level

    @property
    def key(self) -> str:
        """Identity form ``feature:criterion``; criterion IDs repeat across features."""
        return f"{self.feature}:{self.id}"


@dataclass(frozen=True)
class Link:
    """An accepted verification link: ``check`` counts as evidence for ``criterion``.

    ``level`` is the verification level the link declares for the check.
    """

    criterion: str
    check: str
    level: Level


@dataclass(frozen=True)
class Waiver:
    """An accepted waiver: a named human accepts that ``criterion`` goes unverified."""

    criterion: str
    approver: str
    reason: str
    scope: str


@dataclass(frozen=True)
class Result:
    """One run of one check, stamped by CraftRail (never taken from the report).

    ``commit`` is ``None`` when the run cannot be tied to a commit, for example because
    the working tree differed from ``HEAD``. Such a result is never fresh.
    """

    check: str
    outcome: Outcome
    commit: str | None


@dataclass(frozen=True)
class CriterionStatus:
    """The computed status of one criterion.

    ``reason`` is ``None`` for ``verified`` and ``waived``. ``checks`` lists the check IDs
    that explain the status or reason, sorted.
    """

    key: str
    required_level: Level
    status: Status
    reason: Reason | None
    checks: tuple[str, ...]
