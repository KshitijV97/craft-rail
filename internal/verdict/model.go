// Package verdict holds the verification status rules of ADR-004, ADR-009 and
// ADR-023 as one pure function, Compute.
//
// Nothing in this package reads a file, runs a process, or looks at the clock,
// so the same inputs always give the same output.
package verdict

// Level is the verification level of a check or the level a criterion
// requires (ADR-007, ADR-009).
type Level string

// Verification levels. Unit < Component < Integration < Acceptance form one
// ordered chain; Acceptance is the end-to-end level (ADR-022). Contract,
// Architecture and NonFunctional are separate kinds that only an exact match
// satisfies.
const (
	Unit          Level = "unit"
	Component     Level = "component"
	Integration   Level = "integration"
	Acceptance    Level = "acceptance"
	Contract      Level = "contract"
	Architecture  Level = "architecture"
	NonFunctional Level = "non-functional"
)

// Levels lists every level, chain first, in a fixed order.
var Levels = []Level{Unit, Component, Integration, Acceptance, Contract, Architecture, NonFunctional}

// chain is the one ordered chain of levels, lowest first.
var chain = []Level{Unit, Component, Integration, Acceptance}

// Valid reports whether l is a known level.
func (l Level) Valid() bool {
	for _, known := range Levels {
		if l == known {
			return true
		}
	}
	return false
}

// Outcome is the result of one run of one check. A runner error counts as
// Failed.
type Outcome string

// Outcomes of a single check run.
const (
	Passed  Outcome = "passed"
	Failed  Outcome = "failed"
	Skipped Outcome = "skipped"
)

// Status is the computed verification status of an acceptance criterion.
type Status string

// Statuses produced by Compute. Unverifiable (ADR-023) is added with the
// quality rules in M4.
const (
	Unlinked Status = "unlinked"
	Pending  Status = "pending"
	Failing  Status = "failing"
	Verified Status = "verified"
	Waived   Status = "waived"
)

// Reason is the single cause reported for a criterion that is not verified
// (ADR-013, ADR-023). It is empty for verified and waived criteria.
type Reason string

// Reason codes produced by Compute. link-unaccepted, artifact-missing and
// quality-error are added in M2, M6 and M4.
const (
	NoReason      Reason = ""
	NoLink        Reason = "no-link"
	NoEvidence    Reason = "no-evidence"
	Stale         Reason = "stale"
	SkippedOnly   Reason = "skipped"
	FailedCheck   Reason = "failed"
	Flaky         Reason = "flaky"
	BelowLevel    Reason = "below-level"
	CheckNotFound Reason = "check-not-found"
)

// Criterion is an acceptance criterion and the level it requires.
type Criterion struct {
	Feature       string
	ID            string
	RequiredLevel Level
}

// Key is the criterion's identity, "feature:criterion"; criterion IDs repeat
// across features.
func (c Criterion) Key() string { return c.Feature + ":" + c.ID }

// Link is an accepted verification link: Check counts as evidence for the
// criterion whose key is Criterion. Level is the level the link declares for
// the check.
type Link struct {
	Criterion string
	Check     string
	Level     Level
}

// Waiver is an accepted waiver: a named human accepts that the criterion with
// key Criterion goes unverified.
type Waiver struct {
	Criterion string
	Approver  string
	Reason    string
	Scope     string
}

// Result is one run of one check, stamped by CraftRail with the commit it
// observed, never a commit taken from the report (ADR-008). Commit is empty
// when the run cannot be tied to a commit, for example because the working
// tree differed from HEAD; such a result is never fresh.
type Result struct {
	Check   string
	Outcome Outcome
	Commit  string
}

// CriterionStatus is the computed status of one criterion. Checks lists the
// check IDs that explain the status or reason, sorted and without duplicates;
// it is never nil.
type CriterionStatus struct {
	Key           string
	RequiredLevel Level
	Status        Status
	Reason        Reason
	Checks        []string
}
