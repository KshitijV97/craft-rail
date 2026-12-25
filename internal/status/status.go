// Package status runs "craftrail status": it finds the features of a
// repository, reads JUnit evidence stamped with the commit CraftRail
// observed, computes every acceptance criterion's status with the verdict
// rules, and renders the result as text or as the versioned JSON contract
// (ADR-013). Given a base branch, it also compares links, waivers and
// criteria with the base: only those on the base count, and every change is
// an acceptance change for a human to review (ADR-006, ADR-014, ADR-027).
//
// It reads the repository and the reports and writes nothing anywhere: the
// report is returned for the caller to print.
package status

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/KshitijV97/craft-rail/internal/acceptance"
	"github.com/KshitijV97/craft-rail/internal/evidence"
	"github.com/KshitijV97/craft-rail/internal/feature"
	"github.com/KshitijV97/craft-rail/internal/featuredir"
	"github.com/KshitijV97/craft-rail/internal/gitrepo"
	"github.com/KshitijV97/craft-rail/internal/verdict"
)

// Schema is the version of the JSON contract. It changes when an existing
// field changes meaning or disappears, or when a field can take a value an
// older reader does not know, such as a new reason code (ADR-023); adding a
// field does not change it.
const Schema = "craftrail.status/2"

// SpecsDir is where features live, relative to the repository root.
const SpecsDir = "specs"

// Exit codes (ADR-013, ADR-014). Invalid input (2) outranks unsatisfied (1),
// which outranks acceptance changes (3).
const (
	ExitSatisfied         = 0
	ExitUnsatisfied       = 1
	ExitInvalid           = 2
	ExitAcceptanceChanges = 3
)

// Options are the inputs of one run.
type Options struct {
	// Repo is the repository root; features are read from Repo/specs.
	Repo string
	// JUnit lists the JUnit XML reports to read, in order.
	JUnit []string
	// Base is the base branch to compare with, such as origin/main. Empty
	// means acceptance is not checked: every link and waiver counts.
	Base string
	// CI marks the run as the CI verdict for the commit, which only the
	// CraftRail GitHub Action sets (ADR-020). Every other run is advisory,
	// and counts only reports with a run record at HEAD (ADR-028).
	CI bool
}

// Report is the outcome of one run.
type Report struct {
	// Commit is HEAD, the commit the criteria are judged at.
	Commit string
	// Dirty is true when a tracked file differed from HEAD, so the reports
	// could not be tied to it and count as stale.
	Dirty    bool
	Criteria []verdict.CriterionStatus
	// NotAdopted lists feature folders that hold no feature file yet; they
	// are reported, not judged (ADR-015).
	NotAdopted []string
	Warnings   []string
	// Features is the number of features judged.
	Features int
	// CI is true for the CI verdict for the commit; false means advisory.
	CI bool

	// Base is the base the branch was compared with; nil when acceptance
	// was not checked.
	Base *Base
	// Changes lists the acceptance changes against Base, sorted.
	Changes []acceptance.Change
	// IfAccepted is each criterion's status if every link and waiver on the
	// branch were accepted. It equals Criteria when nothing is proposed.
	IfAccepted []verdict.CriterionStatus
}

func allSatisfied(statuses []verdict.CriterionStatus) bool {
	for _, c := range statuses {
		if c.Status != verdict.Verified && c.Status != verdict.Waived {
			return false
		}
	}
	return true
}

// SatisfiedIfAccepted reports whether every criterion would be verified or
// waived once the branch's links and waivers were accepted.
func (r Report) SatisfiedIfAccepted() bool { return allSatisfied(r.IfAccepted) }

// ExitCode is 0 when every criterion is verified or waived with nothing
// proposed; 1 when a criterion would still not be satisfied even if every
// link and waiver on the branch were accepted, so the agent has work left;
// and 3 when the only thing left is a human's review of acceptance changes
// (ADR-014).
//
// A criterion whose only qualifying link is proposed is pending with reason
// link-unaccepted, yet gives 3 rather than 1 when its proposed link passes:
// no further work by the agent can satisfy it, only acceptance can.
func (r Report) ExitCode() int {
	switch {
	case !r.SatisfiedIfAccepted():
		return ExitUnsatisfied
	case len(r.Changes) > 0:
		return ExitAcceptanceChanges
	case !allSatisfied(r.Criteria):
		// Unreachable while proposals imply changes; kept so a satisfied
		// exit code can never hide an unsatisfied criterion.
		return ExitUnsatisfied
	}
	return ExitSatisfied
}

// featureFolder matches a folder name that is a feature ID.
var featureFolder = regexp.MustCompile(`^[0-9]{3,}-[a-z0-9]+(-[a-z0-9]+)*$`)

// numbered matches a folder that looks meant as a feature.
var numbered = regexp.MustCompile(`^[0-9]{3,}-`)

// Discover reads every feature under repo/specs in folder-name order. Folders
// whose names are not feature IDs are skipped, with a warning when they look
// meant as one; folders without a feature file are listed as not adopted.
// Any malformed feature file is an error.
func Discover(repo string) (features []feature.Feature, notAdopted, warnings []string, err error) {
	dir := filepath.Join(repo, SpecsDir)
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil, nil, nil
	}
	if err != nil {
		return nil, nil, nil, &feature.Error{File: dir, Line: 1, Msg: "cannot read folder: " + err.Error()}
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return discover(names, func(name string) featuredir.Folder { return featuredir.OnDisk(filepath.Join(dir, name)) })
}

// discover loads the feature folders named in names, in sorted order, each
// opened with open.
func discover(names []string, open func(name string) featuredir.Folder) (features []feature.Feature, notAdopted, warnings []string, err error) {
	sort.Strings(names)
	for _, name := range names {
		rel := SpecsDir + "/" + name
		if !featureFolder.MatchString(name) {
			if numbered.MatchString(name) {
				warnings = append(warnings, fmt.Sprintf("%s: skipped; a feature folder is named like 001-account-recovery (lower-case letters, digits, hyphens)", rel))
			}
			continue
		}
		folder := open(name)
		if !folder.Adopted() {
			notAdopted = append(notAdopted, name)
			continue
		}
		f, _, lerr := folder.Load()
		if lerr != nil {
			return nil, nil, nil, lerr
		}
		features = append(features, f)
	}
	return features, notAdopted, warnings, nil
}

// Base is the features on the base branch, as they are at the merge base of
// the base ref and HEAD: the point the branch was cut from, or last merged
// with. Comparing with it shows only what the branch itself changes.
type Base struct {
	// Ref is the base as given, such as origin/main.
	Ref string
	// Commit is the merge base the features were read at.
	Commit   string
	Features []feature.Feature
}

// featureFiles are the files a feature folder's form can use.
var featureFiles = map[string]bool{
	featuredir.SpecFile: true, featuredir.VerificationFile: true,
	featuredir.YAMLFile: true, featuredir.JSONFile: true, "feature.yml": true,
}

// LoadBase reads every feature under specs/ at the merge base of ref and
// HEAD, from git's object store: nothing is checked out and nothing is
// written. Messages name base files as SHA:specs/folder/file, with the merge
// base abbreviated. Folders that have not adopted a feature file are skipped.
func LoadBase(repo, ref string) (Base, error) {
	b := Base{Ref: ref}
	base, err := gitrepo.Commit(repo, ref)
	if err != nil {
		return b, err
	}
	head, err := gitrepo.Commit(repo, "HEAD")
	if err != nil {
		return b, err
	}
	if b.Commit, err = gitrepo.MergeBase(repo, base, head); err != nil {
		return b, err
	}
	files, err := gitrepo.Files(repo, b.Commit, SpecsDir, func(name string) bool { return featureFiles[name] }, feature.MaxInputBytes)
	if err != nil {
		return b, err
	}
	byFolder := map[string]map[string][]byte{}
	for path, data := range files {
		parts := strings.Split(path, "/")
		if len(parts) != 3 { // only files directly in specs/<folder>/
			continue
		}
		if byFolder[parts[1]] == nil {
			byFolder[parts[1]] = map[string][]byte{}
		}
		byFolder[parts[1]][parts[2]] = data
	}
	names := make([]string, 0, len(byFolder))
	for name := range byFolder {
		names = append(names, name)
	}
	label := gitrepo.Short(b.Commit) + ":" + SpecsDir + "/"
	b.Features, _, _, err = discover(names, func(name string) featuredir.Folder {
		return featuredir.InMemory(name, label+name, byFolder[name])
	})
	return b, err
}

// Run computes the status of every criterion of the repository at HEAD.
func Run(opts Options) (Report, error) {
	r := Report{CI: opts.CI}
	commit, head, err := evidence.ObservedCommit(opts.Repo)
	if err != nil {
		return r, err
	}
	r.Commit, r.Dirty = head, commit == ""

	features, notAdopted, warnings, err := Discover(opts.Repo)
	if err != nil {
		return r, err
	}
	r.NotAdopted, r.Warnings, r.Features = notAdopted, warnings, len(features)
	if len(notAdopted) > 0 {
		r.Warnings = append(r.Warnings, fmt.Sprintf("not adopted, so not judged: %s", strings.Join(notAdopted, ", ")))
	}

	reports, err := evidence.ReadReports(opts.JUnit)
	if err != nil {
		return r, err
	}
	if r.Dirty && len(opts.JUnit) > 0 {
		r.Warnings = append(r.Warnings, "tracked files differ from HEAD, so the reports are not tied to a commit and count as stale; commit or stash the changes and rerun the tests")
	}
	var results []verdict.Result
	fresh, err := freshReports(opts, reports, commit)
	if err != nil {
		return r, err
	}
	warned := map[string]bool{}
	for i, report := range reports {
		if fresh[i] {
			results = append(results, evidence.Stamp(report.Observations, commit)...)
			continue
		}
		results = append(results, evidence.Stamp(report.Observations, "")...)
		if !r.Dirty && !warned[report.Path] {
			warned[report.Path] = true
			r.Warnings = append(r.Warnings, fmt.Sprintf("%s: no record that these tests ran at HEAD, so the results count as stale; rerun them with: craftrail run --junit REPORT -- COMMAND", report.Path))
		}
	}

	var proposedLinks, proposedWaivers map[string]map[int]bool
	if opts.Base != "" {
		base, err := LoadBase(opts.Repo, opts.Base)
		if err != nil {
			return r, err
		}
		cmp := acceptance.Compare(base.Features, features)
		r.Base, r.Changes = &base, cmp.Changes
		proposedLinks, proposedWaivers = cmp.ProposedLinks, cmp.ProposedWaivers
	}

	var criteria []verdict.Criterion
	var links []verdict.Link
	var waivers []verdict.Waiver
	for _, f := range features {
		for _, c := range f.Criteria {
			criteria = append(criteria, verdict.Criterion{Feature: f.ID, ID: c.ID, RequiredLevel: c.Level})
			if len(c.RequiredArtifacts) > 0 {
				r.Warnings = append(r.Warnings, fmt.Sprintf("%s:%s lists required artifacts, which this version does not check yet", f.ID, c.ID))
			}
		}
		for i, l := range f.Links {
			links = append(links, verdict.Link{Criterion: f.ID + ":" + l.Criterion, Check: l.Check, Level: l.Level, Proposed: proposedLinks[f.ID][i]})
		}
		for i, w := range f.Waivers {
			waivers = append(waivers, verdict.Waiver{Criterion: f.ID + ":" + w.Criterion, Approver: w.Approver, Reason: w.Reason, Scope: w.Scope, Proposed: proposedWaivers[f.ID][i]})
		}
	}
	if r.Criteria, err = verdict.Compute(criteria, links, waivers, results, head); err != nil {
		return r, err
	}
	// The same computation with every proposal accepted decides whether
	// anything but a human's review is left (ADR-014).
	for i := range links {
		links[i].Proposed = false
	}
	for i := range waivers {
		waivers[i].Proposed = false
	}
	if r.IfAccepted, err = verdict.Compute(criteria, links, waivers, results, head); err != nil {
		return r, err
	}
	return r, nil
}

// freshReports says which reports may be stamped with commit, the commit
// observed now; an empty one means a dirty tree, where none may. In CI the
// workflow produces the reports for the commit in the same run, so all may.
// Anywhere else a report may be left over from an earlier commit, so it needs
// a run record at this one (ADR-028).
func freshReports(opts Options, reports []evidence.Report, commit string) ([]bool, error) {
	fresh := make([]bool, len(reports))
	if commit == "" {
		return fresh, nil
	}
	if opts.CI {
		for i := range fresh {
			fresh[i] = true
		}
		return fresh, nil
	}
	hashes := make([]string, len(reports))
	for i, report := range reports {
		hashes[i] = report.Hash
	}
	return evidence.Recorded(opts.Repo, commit, hashes)
}
