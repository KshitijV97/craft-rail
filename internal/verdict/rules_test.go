package verdict

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Ported from the archived repository's tests/test_status_rules.py; each case
// keeps the acceptance criterion or rule it covered there in its name.

const (
	head  = "cccccccccccccccccccccccccccccccccccccccc"
	old   = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	key   = "002:AC-001"
	check = "tests.test_x.XTests::test_one"
	other = "tests.test_x.XTests::test_two"
	third = "tests.test_x.XTests::test_three"
)

func crit(level Level) Criterion {
	return Criterion{Feature: "002", ID: "AC-001", RequiredLevel: level}
}

func link(c string, level Level) Link { return Link{Criterion: key, Check: c, Level: level} }

func run(c string, o Outcome, commit string) Result {
	return Result{Check: c, Outcome: o, Commit: commit}
}

func waiver(k string) Waiver {
	return Waiver{Criterion: k, Approver: "@owner", Reason: "accepted risk", Scope: "this release"}
}

func one(t *testing.T, required Level, links []Link, results []Result, waivers []Waiver) CriterionStatus {
	t.Helper()
	got, err := Compute([]Criterion{crit(required)}, links, waivers, results, head)
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d statuses, want 1", len(got))
	}
	return got[0]
}

func TestStatusRules(t *testing.T) {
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
		{name: "ac001 no link and no waiver is unlinked", required: Unit,
			status: Unlinked, reason: NoLink},
		{name: "ac001 results without a link do not help", required: Unit,
			results: []Result{run(check, Passed, head)},
			status:  Unlinked, reason: NoLink},
		{name: "passing fresh check is verified", required: Unit,
			links: []Link{link(check, Unit)}, results: []Result{run(check, Passed, head)},
			status: Verified, checks: []string{check}},
		{name: "ac002 link with no reports at all is pending no-evidence", required: Unit,
			links:  []Link{link(check, Unit)},
			status: Pending, reason: NoEvidence, checks: []string{check}},
		{name: "ac002 only skipped runs are pending skipped", required: Unit,
			links: []Link{link(check, Unit)}, results: []Result{run(check, Skipped, head)},
			status: Pending, reason: SkippedOnly, checks: []string{check}},
		{name: "skipped run next to a passing run still verifies", required: Unit,
			links:   []Link{link(check, Unit)},
			results: []Result{run(check, Skipped, head), run(check, Passed, head)},
			status:  Verified, checks: []string{check}},
		{name: "br002 result from an earlier commit is stale", required: Unit,
			links: []Link{link(check, Unit)}, results: []Result{run(check, Passed, old)},
			status: Pending, reason: Stale, checks: []string{check}},
		{name: "result not tied to a commit is stale", required: Unit,
			links: []Link{link(check, Unit)}, results: []Result{run(check, Passed, "")},
			status: Pending, reason: Stale, checks: []string{check}},
		{name: "stale failure is not a current failure", required: Unit,
			links: []Link{link(check, Unit)}, results: []Result{run(check, Failed, old)},
			status: Pending, reason: Stale, checks: []string{check}},
		{name: "fresh pass beats an older stale run", required: Unit,
			links:   []Link{link(check, Unit)},
			results: []Result{run(check, Failed, old), run(check, Passed, head)},
			status:  Verified, checks: []string{check}},
		{name: "ac004 failed check is failing", required: Unit,
			links: []Link{link(check, Unit)}, results: []Result{run(check, Failed, head)},
			status: Failing, reason: FailedCheck, checks: []string{check}},
		{name: "br003 failure on any run beats a retry that passed, reported as flaky", required: Unit,
			links:   []Link{link(check, Unit)},
			results: []Result{run(check, Passed, head), run(check, Failed, head)},
			status:  Failing, reason: Flaky, checks: []string{check}},
		{name: "flaky check still outranks a waiver", required: Unit,
			links:   []Link{link(check, Unit)},
			results: []Result{run(check, Failed, head), run(check, Passed, head)},
			waivers: []Waiver{waiver(key)},
			status:  Failing, reason: Flaky, checks: []string{check}},
		{name: "genuine failure outranks a flaky check", required: Unit,
			links: []Link{link(check, Unit), link(other, Unit)},
			results: []Result{
				run(check, Failed, head),
				run(other, Failed, head), run(other, Passed, head),
			},
			status: Failing, reason: FailedCheck, checks: []string{check}},
		{name: "ac004 br004 failing outranks waived", required: Unit,
			links: []Link{link(check, Unit)}, results: []Result{run(check, Failed, head)},
			waivers: []Waiver{waiver(key)},
			status:  Failing, reason: FailedCheck, checks: []string{check}},
		{name: "failing outranks pending from another link", required: Unit,
			links: []Link{link(check, Unit), link(other, Unit)}, results: []Result{run(check, Failed, head)},
			status: Failing, reason: FailedCheck, checks: []string{check}},
		{name: "ac005 unit link cannot verify an integration criterion", required: Integration,
			links: []Link{link(check, Unit)}, results: []Result{run(check, Passed, head)},
			status: Unlinked, reason: BelowLevel, checks: []string{check}},
		{name: "below-level failure does not count as evidence", required: Integration,
			links: []Link{link(check, Unit)}, results: []Result{run(check, Failed, head)},
			status: Unlinked, reason: BelowLevel, checks: []string{check}},
		{name: "below-level link next to a counting link", required: Integration,
			links:   []Link{link(check, Unit), link(other, Integration)},
			results: []Result{run(check, Passed, head), run(other, Passed, head)},
			status:  Verified, checks: []string{other}},
		{name: "ac006 link to a check absent from the reports", required: Unit,
			links: []Link{link(check, Unit)}, results: []Result{run(other, Passed, head)},
			status: Pending, reason: CheckNotFound, checks: []string{check}},
		{name: "every counting link must pass", required: Unit,
			links: []Link{link(check, Unit), link(other, Unit)}, results: []Result{run(check, Passed, head)},
			status: Pending, reason: CheckNotFound, checks: []string{other}},
		{name: "pending reports the most broken reason with its checks", required: Unit,
			links: []Link{link(check, Unit), link(other, Unit), link(third, Unit)},
			results: []Result{
				run(check, Skipped, head),
				run(other, Passed, old),
				run(third, Passed, old),
				run("tests.test_x.XTests::test_four", Passed, head),
			},
			status: Pending, reason: Stale, checks: []string{third, other}},
		{name: "waiver applies to an unlinked criterion", required: Unit,
			waivers: []Waiver{waiver(key)},
			status:  Waived},
		{name: "waiver applies to a pending criterion", required: Unit,
			links: []Link{link(check, Unit)}, results: []Result{run(check, Passed, old)},
			waivers: []Waiver{waiver(key)},
			status:  Waived},
		{name: "waiver applies to a below-level-only criterion", required: Integration,
			links: []Link{link(check, Unit)}, waivers: []Waiver{waiver(key)},
			status: Waived},
		{name: "waiver does not hide a verified criterion", required: Unit,
			links: []Link{link(check, Unit)}, results: []Result{run(check, Passed, head)},
			waivers: []Waiver{waiver(key)},
			status:  Verified, checks: []string{check}},
		{name: "acceptance check verifies an integration criterion", required: Integration,
			links: []Link{link(check, Acceptance)}, results: []Result{run(check, Passed, head)},
			status: Verified, checks: []string{check}},
		{name: "contract check does not verify an integration criterion", required: Integration,
			links: []Link{link(check, Contract)}, results: []Result{run(check, Passed, head)},
			status: Unlinked, reason: BelowLevel, checks: []string{check}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := one(t, tt.required, tt.links, tt.results, tt.waivers)
			want := tt.checks
			if want == nil {
				want = []string{}
			}
			if got.Status != tt.status || got.Reason != tt.reason || !slices.Equal(got.Checks, want) {
				t.Errorf("got (%s, %q, %v), want (%s, %q, %v)",
					got.Status, got.Reason, got.Checks, tt.status, tt.reason, want)
			}
		})
	}
}

func TestWaiverForOneCriterionLeavesAnotherAlone(t *testing.T) {
	first := Criterion{Feature: "002", ID: "AC-001", RequiredLevel: Unit}
	second := Criterion{Feature: "002", ID: "AC-002", RequiredLevel: Unit}
	got, err := Compute([]Criterion{first, second}, nil, []Waiver{waiver("002:AC-002")}, nil, head)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Status != Unlinked || got[1].Status != Waived {
		t.Errorf("statuses = %s, %s; want unlinked, waived", got[0].Status, got[1].Status)
	}
}

func TestChainChecksAtOrAboveTheRequiredLevelCount(t *testing.T) {
	for i, required := range chain {
		for j, linkLevel := range chain {
			if got := LevelSatisfies(linkLevel, required); got != (j >= i) {
				t.Errorf("LevelSatisfies(%s, %s) = %v, want %v", linkLevel, required, got, j >= i)
			}
		}
	}
}

func TestSeparateKindsMatchExactly(t *testing.T) {
	for _, kind := range []Level{Contract, Architecture, NonFunctional} {
		for _, other := range Levels {
			if got := LevelSatisfies(other, kind); got != (other == kind) {
				t.Errorf("LevelSatisfies(%s, %s) = %v, want %v", other, kind, got, other == kind)
			}
		}
		for _, required := range chain {
			if LevelSatisfies(kind, required) {
				t.Errorf("separate kind %s should never satisfy chain level %s", kind, required)
			}
		}
	}
}

func TestLevelValid(t *testing.T) {
	for _, l := range Levels {
		if !l.Valid() {
			t.Errorf("%s should be valid", l)
		}
	}
	for _, bad := range []Level{"", "e2e", "Unit"} {
		if bad.Valid() {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func TestStatusesAreOrderedByFeatureThenCriterion(t *testing.T) {
	criteria := []Criterion{
		{Feature: "002", ID: "AC-010", RequiredLevel: Unit},
		{Feature: "010", ID: "AC-002", RequiredLevel: Unit},
		{Feature: "002", ID: "AC-009", RequiredLevel: Unit},
		{Feature: "001", ID: "AC-001", RequiredLevel: Unit},
	}
	got, err := Compute(criteria, nil, nil, nil, head)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, s := range got {
		keys = append(keys, s.Key)
	}
	want := []string{"001:AC-001", "002:AC-009", "002:AC-010", "010:AC-002"}
	if !slices.Equal(keys, want) {
		t.Errorf("keys = %v, want %v", keys, want)
	}
}

func TestSameInputsGiveEqualOutputWhateverTheInputOrder(t *testing.T) {
	criteria := []Criterion{
		{Feature: "002", ID: "AC-001", RequiredLevel: Unit},
		{Feature: "002", ID: "AC-002", RequiredLevel: Unit},
	}
	links := []Link{
		{Criterion: "002:AC-001", Check: check, Level: Unit},
		{Criterion: "002:AC-002", Check: other, Level: Unit},
	}
	results := []Result{run(check, Passed, head), run(other, Failed, head)}

	forward, err := Compute(criteria, links, nil, results, head)
	if err != nil {
		t.Fatal(err)
	}
	backward, err := Compute(reversed(criteria), reversed(links), nil, reversed(results), head)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(forward, backward) {
		t.Errorf("order changed the output:\nforward  %+v\nbackward %+v", forward, backward)
	}
}

func TestComputeDoesNotReorderTheCallersSlice(t *testing.T) {
	criteria := []Criterion{
		{Feature: "002", ID: "AC-002", RequiredLevel: Unit},
		{Feature: "002", ID: "AC-001", RequiredLevel: Unit},
	}
	before := slices.Clone(criteria)
	if _, err := Compute(criteria, nil, nil, nil, head); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(criteria, before) {
		t.Errorf("Compute reordered its input: %v", criteria)
	}
}

func TestNoCriteriaGivesAnEmptyResult(t *testing.T) {
	got, err := Compute(nil, nil, nil, nil, head)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want empty", got)
	}
}

func TestStatusCarriesTheRequiredLevel(t *testing.T) {
	if got := one(t, Contract, nil, nil, nil).RequiredLevel; got != Contract {
		t.Errorf("RequiredLevel = %s, want contract", got)
	}
}

func TestCriterionKeyJoinsFeatureAndID(t *testing.T) {
	if got := (Criterion{Feature: "003", ID: "AC-007"}).Key(); got != "003:AC-007" {
		t.Errorf("Key() = %q", got)
	}
}

func TestInputErrors(t *testing.T) {
	tests := []struct {
		name     string
		criteria []Criterion
		links    []Link
		waivers  []Waiver
		want     string
	}{
		{"duplicate criterion", []Criterion{crit(Unit), crit(Integration)}, nil, nil,
			"duplicate criterion: 002:AC-001"},
		{"link to an unknown criterion", []Criterion{crit(Unit)},
			[]Link{{Criterion: "002:AC-099", Check: check, Level: Unit}}, nil,
			"unknown criterion: 002:AC-099"},
		{"waiver for an unknown criterion", []Criterion{crit(Unit)}, nil,
			[]Waiver{waiver("002:AC-099")},
			"unknown criterion: 002:AC-099"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Compute(tt.criteria, tt.links, tt.waivers, nil, head)
			if err == nil {
				t.Fatal("want an error, got nil")
			}
			if !errors.Is(err, ErrInput) {
				t.Errorf("error %v does not wrap ErrInput", err)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not contain %q", err, tt.want)
			}
		})
	}
}

func reversed[T any](in []T) []T {
	out := slices.Clone(in)
	slices.Reverse(out)
	return out
}
