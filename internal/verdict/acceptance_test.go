package verdict

import (
	"slices"
	"testing"
)

// Links and waivers on a pull request branch are proposed: they never count
// toward a status until merged to the protected base (ADR-006, ADR-014). A
// proposed link that would count explains a link-unaccepted reason (ADR-023).

func proposed(l Link) Link { l.Proposed = true; return l }

func proposedWaiver(k string) Waiver { w := waiver(k); w.Proposed = true; return w }

func TestProposedLinksAndWaivers(t *testing.T) {
	pass := []Result{run(check, Passed, head)}
	tests := []struct {
		name     string
		required Level
		links    []Link
		results  []Result
		waivers  []Waiver
		status   Status
		reason   Reason
		checks   []string
	}{
		{name: "a passing proposed link does not verify; it needs accepting",
			required: Unit, links: []Link{proposed(link(check, Unit))}, results: pass,
			status: Pending, reason: LinkUnaccepted, checks: []string{check}},
		{name: "a proposed link with no evidence is still link-unaccepted",
			required: Unit, links: []Link{proposed(link(check, Unit))},
			status: Pending, reason: LinkUnaccepted, checks: []string{check}},
		{name: "a failing proposed link does not make the criterion failing",
			required: Unit, links: []Link{proposed(link(check, Unit))}, results: []Result{run(check, Failed, head)},
			status: Pending, reason: LinkUnaccepted, checks: []string{check}},
		{name: "a proposed link below the required level is not link-unaccepted",
			required: Integration, links: []Link{proposed(link(check, Unit))}, results: pass,
			status: Unlinked, reason: NoLink, checks: []string{}},
		{name: "a proposed link that would count outranks an accepted one below level",
			required: Integration, links: []Link{link(other, Unit), proposed(link(check, Integration))}, results: pass,
			status: Pending, reason: LinkUnaccepted, checks: []string{check}},
		{name: "an accepted link decides the status; a proposed one alongside is ignored",
			required: Unit, links: []Link{link(check, Unit), proposed(link(other, Unit))},
			results: []Result{run(check, Passed, head), run(other, Failed, head)},
			status:  Verified, checks: []string{check}},
		{name: "an accepted pending link keeps its own reason over a proposed one",
			required: Unit, links: []Link{link(check, Unit), proposed(link(other, Unit))},
			results: []Result{run(other, Passed, head)},
			status:  Pending, reason: CheckNotFound, checks: []string{check}},
		{name: "an accepted waiver outranks link-unaccepted",
			required: Unit, links: []Link{proposed(link(check, Unit))}, waivers: []Waiver{waiver(key)},
			status: Waived, checks: []string{}},
		{name: "a proposed waiver is ignored",
			required: Unit, waivers: []Waiver{proposedWaiver(key)},
			status: Unlinked, reason: NoLink, checks: []string{}},
		{name: "a proposed waiver does not cover a pending accepted link",
			required: Unit, links: []Link{link(check, Unit)}, waivers: []Waiver{proposedWaiver(key)},
			status: Pending, reason: NoEvidence, checks: []string{check}},
		{name: "a proposed waiver alongside a proposed link leaves link-unaccepted",
			required: Unit, links: []Link{proposed(link(check, Unit))}, waivers: []Waiver{proposedWaiver(key)},
			status: Pending, reason: LinkUnaccepted, checks: []string{check}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := one(t, tt.required, tt.links, tt.results, tt.waivers)
			if got.Status != tt.status || got.Reason != tt.reason || !slices.Equal(got.Checks, tt.checks) {
				t.Errorf("got %s/%q %v, want %s/%q %v", got.Status, got.Reason, got.Checks, tt.status, tt.reason, tt.checks)
			}
		})
	}
}

func TestProposedWaiverForUnknownCriterionIsStillAnInputError(t *testing.T) {
	_, err := Compute([]Criterion{crit(Unit)}, nil, []Waiver{proposedWaiver("002:AC-999")}, nil, head)
	if err == nil {
		t.Fatal("want an input error")
	}
}
