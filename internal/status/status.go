// Package status runs "craftrail status": it finds the features of a
// repository, reads JUnit evidence stamped with the commit CraftRail
// observed, computes every acceptance criterion's status with the verdict
// rules, and renders the result as text or as the versioned JSON contract
// (ADR-013).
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

	"github.com/KshitijV97/craft-rail/internal/evidence"
	"github.com/KshitijV97/craft-rail/internal/feature"
	"github.com/KshitijV97/craft-rail/internal/featuredir"
	"github.com/KshitijV97/craft-rail/internal/gitrepo"
	"github.com/KshitijV97/craft-rail/internal/verdict"
)

// Schema is the version of the JSON contract. It changes when an existing
// field changes meaning or disappears; adding a field does not change it.
const Schema = "craftrail.status/1"

// SpecsDir is where features live, relative to the repository root.
const SpecsDir = "specs"

// Exit codes (ADR-013). Exit code 3, acceptance changes present, arrives with
// the base-branch comparison in M2.
const (
	ExitSatisfied   = 0
	ExitUnsatisfied = 1
	ExitInvalid     = 2
)

// Options are the inputs of one run.
type Options struct {
	// Repo is the repository root; features are read from Repo/specs.
	Repo string
	// JUnit lists the JUnit XML reports to read, in order.
	JUnit []string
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
}

// ExitCode is 0 when every criterion is verified or waived, and 1 otherwise.
func (r Report) ExitCode() int {
	for _, c := range r.Criteria {
		if c.Status != verdict.Verified && c.Status != verdict.Waived {
			return ExitUnsatisfied
		}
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
	var r Report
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

	observations, err := evidence.ReadReports(opts.JUnit)
	if err != nil {
		return r, err
	}
	if r.Dirty && len(opts.JUnit) > 0 {
		r.Warnings = append(r.Warnings, "tracked files differ from HEAD, so the reports are not tied to a commit and count as stale; commit or stash the changes and rerun the tests")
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
		for _, l := range f.Links {
			links = append(links, verdict.Link{Criterion: f.ID + ":" + l.Criterion, Check: l.Check, Level: l.Level})
		}
		for _, w := range f.Waivers {
			waivers = append(waivers, verdict.Waiver{Criterion: f.ID + ":" + w.Criterion, Approver: w.Approver, Reason: w.Reason, Scope: w.Scope})
		}
	}
	r.Criteria, err = verdict.Compute(criteria, links, waivers, evidence.Stamp(observations, commit), head)
	if err != nil {
		return r, err
	}
	return r, nil
}
