package acceptance

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/KshitijV97/craft-rail/internal/feature"
	"github.com/KshitijV97/craft-rail/internal/featuredir"
	"github.com/KshitijV97/craft-rail/internal/verdict"
)

const (
	checkA = "tests.Recovery::test_sends_link"
	checkB = "tests.Recovery::test_expires"
)

func base() feature.Feature {
	return feature.Feature{
		ID:    "001-account-recovery",
		Title: "Account recovery",
		Criteria: []feature.Criterion{
			{ID: "AC-001", Level: verdict.Unit, Text: "A reset link is sent."},
			{ID: "AC-002", Level: verdict.Integration, Text: "The link expires."},
		},
		Links: []feature.Link{
			{Criterion: "AC-001", Check: checkA, Level: verdict.Unit},
			{Criterion: "AC-002", Check: checkB, Level: verdict.Integration, Dependencies: "real: db"},
		},
		Waivers: []feature.Waiver{
			{Criterion: "AC-002", Approver: "@owner", Reason: "flaky mail server", Scope: "until 2027-01"},
		},
	}
}

// clone deep-copies f, so a test can edit the branch side alone.
func clone(f feature.Feature) feature.Feature {
	f.Criteria = append([]feature.Criterion(nil), f.Criteria...)
	f.Links = append([]feature.Link(nil), f.Links...)
	f.Waivers = append([]feature.Waiver(nil), f.Waivers...)
	return f
}

func TestCompare(t *testing.T) {
	const id = "001-account-recovery"
	tests := []struct {
		name            string
		edit            func(f *feature.Feature)
		changes         []Change
		proposedLinks   []int
		proposedWaivers []int
	}{
		{name: "identical sides have no changes and nothing proposed",
			edit:    func(*feature.Feature) {},
			changes: []Change{}},
		{name: "criterion text and title edits are not acceptance changes",
			edit: func(f *feature.Feature) {
				f.Title = "Recover an account"
				f.Criteria[0].Text = "A reset link is emailed."
			},
			changes: []Change{}},
		{name: "a new link is added and proposed",
			edit: func(f *feature.Feature) {
				f.Links = append(f.Links, feature.Link{Criterion: "AC-001", Check: checkB, Level: verdict.Unit})
			},
			changes:       []Change{{Kind: Added, Item: LinkItem, Feature: id, Criterion: "AC-001", Check: checkB}},
			proposedLinks: []int{2}},
		{name: "a link whose level changes is changed and proposed",
			edit:          func(f *feature.Feature) { f.Links[0].Level = verdict.Integration },
			changes:       []Change{{Kind: Changed, Item: LinkItem, Feature: id, Criterion: "AC-001", Check: checkA, Fields: []string{"level"}}},
			proposedLinks: []int{0}},
		{name: "a link whose dependencies change is changed and proposed",
			edit:          func(f *feature.Feature) { f.Links[1].Dependencies = "simulated: db" },
			changes:       []Change{{Kind: Changed, Item: LinkItem, Feature: id, Criterion: "AC-002", Check: checkB, Fields: []string{"dependencies"}}},
			proposedLinks: []int{1}},
		{name: "a removed link is a change with nothing proposed",
			edit:    func(f *feature.Feature) { f.Links = f.Links[1:] },
			changes: []Change{{Kind: Removed, Item: LinkItem, Feature: id, Criterion: "AC-001", Check: checkA}}},
		{name: "moving a link to another criterion removes one and adds another",
			edit: func(f *feature.Feature) { f.Links[0].Criterion = "AC-002" },
			changes: []Change{
				{Kind: Removed, Item: LinkItem, Feature: id, Criterion: "AC-001", Check: checkA},
				{Kind: Added, Item: LinkItem, Feature: id, Criterion: "AC-002", Check: checkA},
			},
			proposedLinks: []int{0}},
		{name: "a new waiver is added and proposed",
			edit: func(f *feature.Feature) {
				f.Waivers = append(f.Waivers, feature.Waiver{Criterion: "AC-001", Approver: "@owner", Reason: "r", Scope: "s"})
			},
			changes:         []Change{{Kind: Added, Item: WaiverItem, Feature: id, Criterion: "AC-001"}},
			proposedWaivers: []int{1}},
		{name: "a waiver whose approver and scope change lists both fields",
			edit: func(f *feature.Feature) {
				f.Waivers[0].Approver = "@agent"
				f.Waivers[0].Scope = "forever"
			},
			changes:         []Change{{Kind: Changed, Item: WaiverItem, Feature: id, Criterion: "AC-002", Fields: []string{"approver", "scope"}}},
			proposedWaivers: []int{0}},
		{name: "a waiver whose reason changes is changed",
			edit:            func(f *feature.Feature) { f.Waivers[0].Reason = "other" },
			changes:         []Change{{Kind: Changed, Item: WaiverItem, Feature: id, Criterion: "AC-002", Fields: []string{"reason"}}},
			proposedWaivers: []int{0}},
		{name: "a removed waiver is a change",
			edit:    func(f *feature.Feature) { f.Waivers = nil },
			changes: []Change{{Kind: Removed, Item: WaiverItem, Feature: id, Criterion: "AC-002"}}},

		// ADR-027: criterion changes that can loosen a verdict.
		{name: "lowering a criterion's required level is a change",
			edit:    func(f *feature.Feature) { f.Criteria[1].Level = verdict.Unit },
			changes: []Change{{Kind: Changed, Item: CriterionItem, Feature: id, Criterion: "AC-002", Fields: []string{"level"}}}},
		{name: "raising a criterion's required level is a change too",
			edit:    func(f *feature.Feature) { f.Criteria[0].Level = verdict.Acceptance },
			changes: []Change{{Kind: Changed, Item: CriterionItem, Feature: id, Criterion: "AC-001", Fields: []string{"level"}}}},
		{name: "changing a separate kind is a change",
			edit:    func(f *feature.Feature) { f.Criteria[0].Level = verdict.Contract },
			changes: []Change{{Kind: Changed, Item: CriterionItem, Feature: id, Criterion: "AC-001", Fields: []string{"level"}}}},
		{name: "adding a required artifact is a change",
			edit:    func(f *feature.Feature) { f.Criteria[0].RequiredArtifacts = []string{"screenshot"} },
			changes: []Change{{Kind: Changed, Item: CriterionItem, Feature: id, Criterion: "AC-001", Fields: []string{"required_artifacts"}}}},
		{name: "level and artifacts changing together lists both",
			edit: func(f *feature.Feature) {
				f.Criteria[0].Level = verdict.Acceptance
				f.Criteria[0].RequiredArtifacts = []string{"trace"}
			},
			changes: []Change{{Kind: Changed, Item: CriterionItem, Feature: id, Criterion: "AC-001", Fields: []string{"level", "required_artifacts"}}}},
		{name: "deleting a criterion with its link and waiver flags all three",
			edit: func(f *feature.Feature) {
				f.Criteria = f.Criteria[:1]
				f.Links = f.Links[:1]
				f.Waivers = nil
			},
			changes: []Change{
				{Kind: Removed, Item: CriterionItem, Feature: id, Criterion: "AC-002"},
				{Kind: Removed, Item: LinkItem, Feature: id, Criterion: "AC-002", Check: checkB},
				{Kind: Removed, Item: WaiverItem, Feature: id, Criterion: "AC-002"},
			}},
		{name: "renaming a criterion ID removes the old one",
			edit: func(f *feature.Feature) {
				f.Criteria[0].ID = "AC-010"
				f.Links[0].Criterion = "AC-010"
			},
			changes: []Change{
				{Kind: Removed, Item: CriterionItem, Feature: id, Criterion: "AC-001"},
				{Kind: Removed, Item: LinkItem, Feature: id, Criterion: "AC-001", Check: checkA},
				{Kind: Added, Item: LinkItem, Feature: id, Criterion: "AC-010", Check: checkA},
			},
			proposedLinks: []int{0}},
		{name: "a new criterion is not an acceptance change",
			edit: func(f *feature.Feature) {
				f.Criteria = append(f.Criteria, feature.Criterion{ID: "AC-003", Level: verdict.Unit, Text: "New."})
			},
			changes: []Change{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			branch := clone(base())
			tt.edit(&branch)
			got := Compare([]feature.Feature{base()}, []feature.Feature{branch})
			if !reflect.DeepEqual(got.Changes, tt.changes) {
				t.Errorf("changes:\n got %+v\nwant %+v", got.Changes, tt.changes)
			}
			if links := indexes(got.ProposedLinks[id]); !reflect.DeepEqual(links, tt.proposedLinks) {
				t.Errorf("proposed links = %v, want %v", links, tt.proposedLinks)
			}
			if waivers := indexes(got.ProposedWaivers[id]); !reflect.DeepEqual(waivers, tt.proposedWaivers) {
				t.Errorf("proposed waivers = %v, want %v", waivers, tt.proposedWaivers)
			}
		})
	}
}

func TestNewFeatureProposesEverything(t *testing.T) {
	got := Compare(nil, []feature.Feature{base()})
	if len(got.Changes) != 3 {
		t.Fatalf("got %d changes, want 3: %+v", len(got.Changes), got.Changes)
	}
	for _, c := range got.Changes {
		if c.Kind != Added {
			t.Errorf("change %+v: want added", c)
		}
	}
	if n := len(got.ProposedLinks[base().ID]); n != 2 {
		t.Errorf("%d proposed links, want 2", n)
	}
	if n := len(got.ProposedWaivers[base().ID]); n != 1 {
		t.Errorf("%d proposed waivers, want 1", n)
	}
}

func TestRemovedFeatureRemovesEverything(t *testing.T) {
	got := Compare([]feature.Feature{base()}, nil)
	want := []Change{
		{Kind: Removed, Item: CriterionItem, Feature: base().ID, Criterion: "AC-001"},
		{Kind: Removed, Item: LinkItem, Feature: base().ID, Criterion: "AC-001", Check: checkA},
		{Kind: Removed, Item: CriterionItem, Feature: base().ID, Criterion: "AC-002"},
		{Kind: Removed, Item: LinkItem, Feature: base().ID, Criterion: "AC-002", Check: checkB},
		{Kind: Removed, Item: WaiverItem, Feature: base().ID, Criterion: "AC-002"},
	}
	if !reflect.DeepEqual(got.Changes, want) {
		t.Errorf("changes:\n got %+v\nwant %+v", got.Changes, want)
	}
}

func TestSameLinkInAnotherFeatureIsNotAccepted(t *testing.T) {
	other := clone(base())
	other.ID = "002-account-recovery"
	got := Compare([]feature.Feature{base()}, []feature.Feature{base(), other})
	if n := len(got.ProposedLinks[other.ID]); n != 2 {
		t.Errorf("%d proposed links in the new feature, want 2", n)
	}
	if n := len(got.ProposedLinks[base().ID]); n != 0 {
		t.Errorf("%d proposed links in the unchanged feature, want 0", n)
	}
}

// Changes come out in one order whatever order the features and their links
// are given in, so output built on them is byte-identical between runs.
func TestChangesAreSorted(t *testing.T) {
	a := base()
	b := clone(base())
	b.ID = "000-first"
	b.Links[0], b.Links[1] = b.Links[1], b.Links[0]
	first := Compare(nil, []feature.Feature{a, b}).Changes
	second := Compare(nil, []feature.Feature{b, a}).Changes
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("order depends on input order:\n%+v\n%+v", first, second)
	}
	if first[0].Feature != "000-first" || first[0].Criterion != "AC-001" {
		t.Errorf("first change = %+v, want 000-first AC-001", first[0])
	}
}

func TestRequiredArtifactOrderIsNotAChange(t *testing.T) {
	b := base()
	b.Criteria[0].RequiredArtifacts = []string{"screenshot", "trace"}
	branch := clone(b)
	branch.Criteria[0].RequiredArtifacts = []string{"trace", "screenshot", "trace"}
	if got := Compare([]feature.Feature{b}, []feature.Feature{branch}).Changes; len(got) != 0 {
		t.Errorf("unexpected changes %+v", got)
	}
}

func TestReplacingOneRequiredArtifactWithAnotherIsAChange(t *testing.T) {
	b := base()
	b.Criteria[0].RequiredArtifacts = []string{"screenshot"}
	branch := clone(b)
	branch.Criteria[0].RequiredArtifacts = []string{"trace"}
	got := Compare([]feature.Feature{b}, []feature.Feature{branch}).Changes
	if len(got) != 1 || got[0].Item != CriterionItem || got[0].Kind != Changed {
		t.Errorf("changes = %+v, want one changed criterion", got)
	}
}

// Converting a feature to another form must not look like an acceptance
// change, or every craftrail convert would need a human review.
func TestFormChangeAloneIsNotAnAcceptanceChange(t *testing.T) {
	root := filepath.Join("..", "featuredir", "testdata", "equivalent")
	var loaded []feature.Feature
	for _, form := range []string{"markdown", "yaml", "json"} {
		f, _, err := featuredir.Load(filepath.Join(root, form, "002-guest-checkout"))
		if err != nil {
			t.Fatalf("load %s: %v", form, err)
		}
		loaded = append(loaded, f)
	}
	for i := range loaded {
		for j := range loaded {
			got := Compare([]feature.Feature{loaded[i]}, []feature.Feature{loaded[j]})
			if len(got.Changes) != 0 {
				t.Errorf("forms %d -> %d: unexpected changes %+v", i, j, got.Changes)
			}
		}
	}
}

func TestChangeKey(t *testing.T) {
	c := Change{Feature: "001-x", Criterion: "AC-003"}
	if c.Key() != "001-x:AC-003" {
		t.Errorf("Key() = %q", c.Key())
	}
}

func indexes(m map[int]bool) []int {
	var out []int
	for i := 0; i < 64; i++ {
		if m[i] {
			out = append(out, i)
		}
	}
	return out
}
