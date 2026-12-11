// Package acceptance compares a branch's verification links, waivers and
// criteria with those on the protected base branch (ADR-006, ADR-014,
// ADR-027).
//
// A link or waiver is accepted when the base holds it in exactly the same
// form. Anything else on the branch is proposed and does not count toward a
// status until merged. Every difference to a link or waiver, added, changed
// or removed, is an acceptance change, which a human must review before
// merge. So is a removed criterion, or one whose required level or required
// artifacts changed; a new criterion and a reworded one are not.
//
// The package is pure: callers load both sides; it reads nothing.
package acceptance

import (
	"sort"

	"github.com/KshitijV97/craft-rail/internal/feature"
)

// Kind is what changed.
type Kind string

// The kinds of acceptance change.
const (
	Added   Kind = "added"
	Changed Kind = "changed"
	Removed Kind = "removed"
)

// Item says whether a change is to a criterion, a link or a waiver.
type Item string

// The items a change can be to.
const (
	CriterionItem Item = "criterion"
	LinkItem      Item = "link"
	WaiverItem    Item = "waiver"
)

// Change is one difference between the branch and the base. Check is empty
// for a criterion or a waiver. Fields names what differs for a changed item,
// in a fixed order; it is nil otherwise.
type Change struct {
	Kind      Kind
	Item      Item
	Feature   string
	Criterion string
	Check     string
	Fields    []string
}

// Key is the criterion's key, "feature:criterion".
func (c Change) Key() string { return c.Feature + ":" + c.Criterion }

// Result is the comparison of one branch with its base.
type Result struct {
	// ProposedLinks and ProposedWaivers hold, per feature ID, the indexes
	// into that branch feature's Links and Waivers that are not on the base
	// in the same form.
	ProposedLinks   map[string]map[int]bool
	ProposedWaivers map[string]map[int]bool
	// Changes lists every difference, sorted by feature, criterion, item,
	// check and kind.
	Changes []Change
}

type linkID struct{ feature, criterion, check string }

// Compare compares the branch's features with the base's. A feature folder
// that is on only one side contributes all its links and waivers as added or
// removed. Within each feature, a link is identified by criterion and check
// and a waiver by criterion, which feature validation keeps unique.
func Compare(base, branch []feature.Feature) Result {
	r := Result{
		ProposedLinks:   map[string]map[int]bool{},
		ProposedWaivers: map[string]map[int]bool{},
		Changes:         []Change{},
	}

	r.Changes = append(r.Changes, criterionChanges(base, branch)...)

	baseLinks := map[linkID]feature.Link{}
	baseWaivers := map[linkID]feature.Waiver{}
	for _, f := range base {
		for _, l := range f.Links {
			baseLinks[linkID{f.ID, l.Criterion, l.Check}] = l
		}
		for _, w := range f.Waivers {
			baseWaivers[linkID{f.ID, w.Criterion, ""}] = w
		}
	}

	seenLinks := map[linkID]bool{}
	seenWaivers := map[linkID]bool{}
	for _, f := range branch {
		for i, l := range f.Links {
			id := linkID{f.ID, l.Criterion, l.Check}
			seenLinks[id] = true
			old, ok := baseLinks[id]
			if ok && old == l {
				continue
			}
			mark(r.ProposedLinks, f.ID, i)
			c := Change{Kind: Added, Item: LinkItem, Feature: f.ID, Criterion: l.Criterion, Check: l.Check}
			if ok {
				c.Kind, c.Fields = Changed, linkFields(old, l)
			}
			r.Changes = append(r.Changes, c)
		}
		for i, w := range f.Waivers {
			id := linkID{f.ID, w.Criterion, ""}
			seenWaivers[id] = true
			old, ok := baseWaivers[id]
			if ok && old == w {
				continue
			}
			mark(r.ProposedWaivers, f.ID, i)
			c := Change{Kind: Added, Item: WaiverItem, Feature: f.ID, Criterion: w.Criterion}
			if ok {
				c.Kind, c.Fields = Changed, waiverFields(old, w)
			}
			r.Changes = append(r.Changes, c)
		}
	}
	for id := range baseLinks {
		if !seenLinks[id] {
			r.Changes = append(r.Changes, Change{Kind: Removed, Item: LinkItem, Feature: id.feature, Criterion: id.criterion, Check: id.check})
		}
	}
	for id := range baseWaivers {
		if !seenWaivers[id] {
			r.Changes = append(r.Changes, Change{Kind: Removed, Item: WaiverItem, Feature: id.feature, Criterion: id.criterion})
		}
	}

	sort.Slice(r.Changes, func(i, j int) bool {
		a, b := r.Changes[i], r.Changes[j]
		switch {
		case a.Feature != b.Feature:
			return a.Feature < b.Feature
		case a.Criterion != b.Criterion:
			return a.Criterion < b.Criterion
		case a.Item != b.Item:
			return a.Item < b.Item
		case a.Check != b.Check:
			return a.Check < b.Check
		default:
			return a.Kind < b.Kind
		}
	})
	return r
}

// criterionChanges lists the criteria removed on the branch and those whose
// required level or required artifacts changed (ADR-027). New criteria and
// changed text are not acceptance changes.
func criterionChanges(base, branch []feature.Feature) []Change {
	onBranch := map[linkID]feature.Criterion{}
	for _, f := range branch {
		for _, c := range f.Criteria {
			onBranch[linkID{f.ID, c.ID, ""}] = c
		}
	}
	var out []Change
	for _, f := range base {
		for _, old := range f.Criteria {
			now, ok := onBranch[linkID{f.ID, old.ID, ""}]
			if !ok {
				out = append(out, Change{Kind: Removed, Item: CriterionItem, Feature: f.ID, Criterion: old.ID})
				continue
			}
			var fields []string
			if old.Level != now.Level {
				fields = append(fields, "level")
			}
			if !sameSet(old.RequiredArtifacts, now.RequiredArtifacts) {
				fields = append(fields, "required_artifacts")
			}
			if fields != nil {
				out = append(out, Change{Kind: Changed, Item: CriterionItem, Feature: f.ID, Criterion: old.ID, Fields: fields})
			}
		}
	}
	return out
}

// sameSet reports whether a and b hold the same strings, ignoring order and
// repeats.
func sameSet(a, b []string) bool {
	in := func(xs []string) map[string]bool {
		m := map[string]bool{}
		for _, x := range xs {
			m[x] = true
		}
		return m
	}
	ma, mb := in(a), in(b)
	if len(ma) != len(mb) {
		return false
	}
	for x := range ma {
		if !mb[x] {
			return false
		}
	}
	return true
}

func mark(m map[string]map[int]bool, featureID string, i int) {
	if m[featureID] == nil {
		m[featureID] = map[int]bool{}
	}
	m[featureID][i] = true
}

func linkFields(a, b feature.Link) []string {
	var out []string
	if a.Level != b.Level {
		out = append(out, "level")
	}
	if a.Dependencies != b.Dependencies {
		out = append(out, "dependencies")
	}
	return out
}

func waiverFields(a, b feature.Waiver) []string {
	var out []string
	if a.Approver != b.Approver {
		out = append(out, "approver")
	}
	if a.Reason != b.Reason {
		out = append(out, "reason")
	}
	if a.Scope != b.Scope {
		out = append(out, "scope")
	}
	return out
}
