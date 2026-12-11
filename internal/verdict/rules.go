package verdict

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// ErrInput marks errors caused by inconsistent input, which callers report as
// invalid input (exit code 2) rather than guessing around.
var ErrInput = errors.New("invalid input")

// pendingPrecedence decides which reason a pending criterion reports when its
// links are unmet for different reasons: from a broken link to one that only
// needs a fresh run.
var pendingPrecedence = []Reason{CheckNotFound, NoEvidence, Stale, SkippedOnly}

// LevelSatisfies reports whether a check at linkLevel can verify a criterion
// that requires required. On the chain, a check at or above the required level
// counts; a separate kind counts only for exactly that kind (ADR-009).
func LevelSatisfies(linkLevel, required Level) bool {
	ri := slices.Index(chain, required)
	if ri < 0 {
		return linkLevel == required
	}
	li := slices.Index(chain, linkLevel)
	return li >= ri
}

// checkState says why check has no passing evidence at head, or NoReason if it
// passed. Evidence counts only at the exact commit it ran against, and a
// skipped, stale or missing result is not evidence (ADR-004). A check that
// fails on any run at head is failing; if it also passed there, it is flaky
// (ADR-023).
func checkState(check string, results []Result, head string) Reason {
	var own, passed, failed, skipped int
	for _, r := range results {
		if r.Check != check {
			continue
		}
		own++
		if r.Commit == "" || r.Commit != head {
			continue
		}
		switch r.Outcome {
		case Passed:
			passed++
		case Failed:
			failed++
		default:
			skipped++
		}
	}
	switch {
	case failed > 0 && passed > 0:
		return Flaky
	case failed > 0:
		return FailedCheck
	case passed > 0:
		return NoReason
	case skipped > 0:
		return SkippedOnly
	case own > 0:
		return Stale
	case len(results) > 0:
		return CheckNotFound
	default:
		return NoEvidence
	}
}

func statusFor(c Criterion, links []Link, waived bool, results []Result, head string) CriterionStatus {
	done := func(s Status, r Reason, checks []string) CriterionStatus {
		return CriterionStatus{
			Key:           c.Key(),
			RequiredLevel: c.RequiredLevel,
			Status:        s,
			Reason:        r,
			Checks:        sortedUnique(checks),
		}
	}

	var counting, below, proposed []Link
	for _, l := range links {
		if l.Proposed {
			if LevelSatisfies(l.Level, c.RequiredLevel) {
				proposed = append(proposed, l)
			}
			continue
		}
		if LevelSatisfies(l.Level, c.RequiredLevel) {
			counting = append(counting, l)
		} else {
			below = append(below, l)
		}
	}

	states := make(map[string]Reason, len(counting))
	for _, l := range counting {
		states[l.Check] = checkState(l.Check, results, head)
	}

	// Failing outranks everything, including a waiver (ADR-009). A genuine
	// failure outranks a flaky one.
	for _, reason := range []Reason{FailedCheck, Flaky} {
		if checks := checksWith(states, reason); len(checks) > 0 {
			return done(Failing, reason, checks)
		}
	}

	for _, reason := range pendingPrecedence {
		if checks := checksWith(states, reason); len(checks) > 0 {
			if waived {
				return done(Waived, NoReason, nil)
			}
			return done(Pending, reason, checks)
		}
	}

	if len(counting) > 0 {
		checks := make([]string, 0, len(states))
		for check := range states {
			checks = append(checks, check)
		}
		return done(Verified, NoReason, checks)
	}

	if waived {
		return done(Waived, NoReason, nil)
	}
	// A proposed link that would count tells the agent the next step is
	// acceptance, not another link (ADR-014).
	if len(proposed) > 0 {
		checks := make([]string, 0, len(proposed))
		for _, l := range proposed {
			checks = append(checks, l.Check)
		}
		return done(Pending, LinkUnaccepted, checks)
	}
	if len(below) > 0 {
		checks := make([]string, 0, len(below))
		for _, l := range below {
			checks = append(checks, l.Check)
		}
		return done(Unlinked, BelowLevel, checks)
	}
	return done(Unlinked, NoLink, nil)
}

// Compute returns one status per criterion, ordered by feature then criterion
// ID. Only accepted links and waivers count; deciding which are proposed is
// the caller's job (ADR-006, ADR-014). A criterion with no accepted link that
// counts but a proposed one that would is pending with reason
// link-unaccepted. Only results stamped with head count as fresh evidence.
//
// It returns an error wrapping ErrInput when two criteria share a key, or
// when a link or waiver names a criterion that is not in criteria.
func Compute(criteria []Criterion, links []Link, waivers []Waiver, results []Result, head string) ([]CriterionStatus, error) {
	ordered := slices.Clone(criteria)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Feature != ordered[j].Feature {
			return ordered[i].Feature < ordered[j].Feature
		}
		return ordered[i].ID < ordered[j].ID
	})

	known := make(map[string]bool, len(ordered))
	var duplicates []string
	for _, c := range ordered {
		if known[c.Key()] {
			duplicates = append(duplicates, c.Key())
		}
		known[c.Key()] = true
	}
	if len(duplicates) > 0 {
		return nil, fmt.Errorf("%w: duplicate criterion: %s", ErrInput, strings.Join(sortedUnique(duplicates), ", "))
	}

	linksByKey := make(map[string][]Link)
	for _, l := range links {
		if !known[l.Criterion] {
			return nil, fmt.Errorf("%w: link names unknown criterion: %s", ErrInput, l.Criterion)
		}
		linksByKey[l.Criterion] = append(linksByKey[l.Criterion], l)
	}
	waived := make(map[string]bool)
	for _, w := range waivers {
		if !known[w.Criterion] {
			return nil, fmt.Errorf("%w: waiver names unknown criterion: %s", ErrInput, w.Criterion)
		}
		if !w.Proposed {
			waived[w.Criterion] = true
		}
	}

	out := make([]CriterionStatus, 0, len(ordered))
	for _, c := range ordered {
		out = append(out, statusFor(c, linksByKey[c.Key()], waived[c.Key()], results, head))
	}
	return out, nil
}

func checksWith(states map[string]Reason, reason Reason) []string {
	var checks []string
	for check, r := range states {
		if r == reason {
			checks = append(checks, check)
		}
	}
	return checks
}

func sortedUnique(in []string) []string {
	out := slices.Clone(in)
	slices.Sort(out)
	out = slices.Compact(out)
	if out == nil {
		out = []string{}
	}
	return out
}
