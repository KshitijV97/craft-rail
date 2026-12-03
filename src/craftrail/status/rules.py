"""The status rules of ADR-004 and ADR-009 as one pure function.

Nothing here reads a file, runs a process, or looks at the clock, so every rule can be
checked by a fast unit test and the same inputs always give the same output (NFR-002).
"""

from __future__ import annotations

from collections.abc import Iterable

from craftrail.status.model import (
    Criterion,
    CriterionStatus,
    Level,
    Link,
    Outcome,
    Reason,
    Result,
    Status,
    Waiver,
)

# The one ordered chain of levels, lowest first (ADR-009). Every other level is a
# separate kind that only an exact match satisfies.
LEVEL_CHAIN: tuple[Level, ...] = (
    Level.UNIT,
    Level.COMPONENT,
    Level.INTEGRATION,
    Level.ACCEPTANCE,
)

# When several accepted links leave a criterion pending for different reasons, report the
# first of these. The order runs from a broken link to one that only needs a fresh run.
_PENDING_PRECEDENCE: tuple[Reason, ...] = (
    Reason.CHECK_NOT_FOUND,
    Reason.NO_EVIDENCE,
    Reason.STALE,
    Reason.SKIPPED,
)


def level_satisfies(link_level: Level, required: Level) -> bool:
    """Whether a check at ``link_level`` can verify a criterion requiring ``required``.

    On the chain, a check at or above the required level counts. A separate kind counts
    only for a criterion requiring exactly that kind (BR-005).
    """
    if required in LEVEL_CHAIN:
        return link_level in LEVEL_CHAIN and LEVEL_CHAIN.index(link_level) >= LEVEL_CHAIN.index(
            required
        )
    return link_level == required


def _check_state(check: str, results: tuple[Result, ...], head: str) -> Reason | None:
    """Why ``check`` has no passing evidence at ``head``, or ``None`` if it passed.

    Returns ``Reason.FAILED`` for a failure at ``head``. Evidence counts only at the exact
    commit it ran against, and a skipped, stale, or missing result is not evidence
    (ADR-004).
    """
    own = [r for r in results if r.check == check]
    fresh = [r for r in own if r.commit is not None and r.commit == head]
    if any(r.outcome is Outcome.FAILED for r in fresh):
        return Reason.FAILED  # a check that fails on any run at the commit is failing
    if any(r.outcome is Outcome.PASSED for r in fresh):
        return None
    if fresh:  # every fresh run was skipped
        return Reason.SKIPPED
    if own:  # results exist, but none for this commit
        return Reason.STALE
    return Reason.CHECK_NOT_FOUND if results else Reason.NO_EVIDENCE


def _status_for(
    criterion: Criterion,
    links: tuple[Link, ...],
    waived: bool,
    results: tuple[Result, ...],
    head: str,
) -> CriterionStatus:
    def done(status: Status, reason: Reason | None, checks: Iterable[str]) -> CriterionStatus:
        return CriterionStatus(
            key=criterion.key,
            required_level=criterion.required_level,
            status=status,
            reason=reason,
            checks=tuple(sorted(set(checks))),
        )

    counting = [x for x in links if level_satisfies(x.level, criterion.required_level)]
    below = [x for x in links if not level_satisfies(x.level, criterion.required_level)]

    states = {x.check: _check_state(x.check, results, head) for x in counting}
    failed = [c for c, state in states.items() if state is Reason.FAILED]
    if failed:
        return done(Status.FAILING, Reason.FAILED, failed)  # failing outranks waived

    unmet = {c: state for c, state in states.items() if state is not None}
    if unmet:
        reason = next(r for r in _PENDING_PRECEDENCE if r in unmet.values())
        if waived:
            return done(Status.WAIVED, None, ())
        return done(Status.PENDING, reason, (c for c, s in unmet.items() if s is reason))

    if counting:
        return done(Status.VERIFIED, None, states)  # every counting check passed

    if waived:
        return done(Status.WAIVED, None, ())
    if below:  # links exist, but none is at the required level
        return done(Status.UNLINKED, Reason.BELOW_LEVEL, (x.check for x in below))
    return done(Status.UNLINKED, Reason.NO_LINK, ())


def compute(
    criteria: Iterable[Criterion],
    accepted_links: Iterable[Link],
    waivers: Iterable[Waiver],
    results: Iterable[Result],
    head: str,
) -> tuple[CriterionStatus, ...]:
    """Compute one status per criterion, ordered by feature then criterion ID.

    ``accepted_links`` and ``waivers`` must already be accepted (present on the protected
    base branch); deciding that is the caller's job (ADR-006, ADR-014). ``results`` are
    stamped runs, and only those at ``head`` count as fresh evidence.

    Raises ``ValueError`` when two criteria share a key, or when a link or waiver names a
    criterion that is not in ``criteria``. These are input errors, never guessed around.
    """
    ordered = sorted(criteria)
    keys = [c.key for c in ordered]
    duplicates = sorted({k for k in keys if keys.count(k) > 1})
    if duplicates:
        raise ValueError(f"duplicate criterion: {', '.join(duplicates)}")

    known = set(keys)
    link_list = tuple(accepted_links)
    waiver_list = tuple(waivers)
    for owner in (*(x.criterion for x in link_list), *(w.criterion for w in waiver_list)):
        if owner not in known:
            raise ValueError(f"link or waiver names unknown criterion: {owner}")

    result_tuple = tuple(results)
    waived_keys = {w.criterion for w in waiver_list}
    return tuple(
        _status_for(
            c,
            tuple(x for x in link_list if x.criterion == c.key),
            c.key in waived_keys,
            result_tuple,
            head,
        )
        for c in ordered
    )
