package status

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/KshitijV97/craft-rail/internal/acceptance"
	"github.com/KshitijV97/craft-rail/internal/gitrepo"
	"github.com/KshitijV97/craft-rail/internal/verdict"
)

// The JSON contract, craftrail.status/2. Fields are declared in sorted order
// so the output's keys are sorted; nothing time- or machine-dependent is
// included, so identical inputs give byte-identical output.
//
// Version 2 adds the reason link-unaccepted and exit code 3 (ADR-014,
// ADR-023), and the acceptance object.
type jsonReport struct {
	Acceptance jsonAcceptance `json:"acceptance"`
	// Advisory is false only for the CI verdict for a commit, a run with
	// --ci, which the CraftRail GitHub Action makes; only that verdict can
	// satisfy the merge gate (ADR-020).
	Advisory   bool            `json:"advisory"`
	Commit     string          `json:"commit"`
	Criteria   []jsonCriterion `json:"criteria"`
	Dirty      bool            `json:"dirty"`
	ExitCode   int             `json:"exit_code"`
	NotAdopted []string        `json:"not_adopted"`
	Schema     string          `json:"schema"`
	Summary    jsonSummary     `json:"summary"`
	Warnings   []string        `json:"warnings"`
}

// jsonAcceptance says whether links, waivers and criteria were compared with
// a base branch, and what changed.
type jsonAcceptance struct {
	// Base is null when acceptance was not checked.
	Base    *jsonBase    `json:"base"`
	Changes []jsonChange `json:"changes"`
	Checked bool         `json:"checked"`
	// SatisfiedIfAccepted is true when every criterion would be verified
	// or waived once the branch's links and waivers were accepted.
	SatisfiedIfAccepted bool `json:"satisfied_if_accepted"`
}

type jsonBase struct {
	// Commit is the merge base of Ref and HEAD, where the base was read.
	Commit string `json:"commit"`
	Ref    string `json:"ref"`
}

type jsonChange struct {
	// Check is null for a criterion or a waiver.
	Check     *string  `json:"check"`
	Criterion string   `json:"criterion"`
	Feature   string   `json:"feature"`
	Fields    []string `json:"fields"`
	Item      string   `json:"item"`
	Key       string   `json:"key"`
	Kind      string   `json:"kind"`
}

type jsonCriterion struct {
	Checks        []string `json:"checks"`
	Criterion     string   `json:"criterion"`
	Feature       string   `json:"feature"`
	Key           string   `json:"key"`
	Reason        *string  `json:"reason"`
	RequiredLevel string   `json:"required_level"`
	Status        string   `json:"status"`
}

type jsonSummary struct {
	Failing  int `json:"failing"`
	Pending  int `json:"pending"`
	Unlinked int `json:"unlinked"`
	Verified int `json:"verified"`
	Waived   int `json:"waived"`
}

func splitKey(key string) (feature, criterion string) {
	i := strings.LastIndex(key, ":")
	return key[:i], key[i+1:]
}

func (r Report) summary() jsonSummary {
	var s jsonSummary
	for _, c := range r.Criteria {
		switch c.Status {
		case verdict.Failing:
			s.Failing++
		case verdict.Pending:
			s.Pending++
		case verdict.Unlinked:
			s.Unlinked++
		case verdict.Verified:
			s.Verified++
		case verdict.Waived:
			s.Waived++
		}
	}
	return s
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// JSON renders the report as the craftrail.status/2 contract, with a final
// newline.
func (r Report) JSON() []byte {
	out := jsonReport{
		Acceptance: jsonAcceptance{
			Changes:             []jsonChange{},
			Checked:             r.Base != nil,
			SatisfiedIfAccepted: r.SatisfiedIfAccepted(),
		},
		Advisory:   !r.CI,
		Commit:     r.Commit,
		Criteria:   []jsonCriterion{},
		Dirty:      r.Dirty,
		ExitCode:   r.ExitCode(),
		NotAdopted: orEmpty(r.NotAdopted),
		Schema:     Schema,
		Summary:    r.summary(),
		Warnings:   orEmpty(r.Warnings),
	}
	if r.Base != nil {
		out.Acceptance.Base = &jsonBase{Commit: r.Base.Commit, Ref: r.Base.Ref}
	}
	for _, c := range r.Changes {
		jc := jsonChange{Criterion: c.Criterion, Feature: c.Feature, Fields: orEmpty(c.Fields), Item: string(c.Item), Key: c.Key(), Kind: string(c.Kind)}
		if c.Check != "" {
			check := c.Check
			jc.Check = &check
		}
		out.Acceptance.Changes = append(out.Acceptance.Changes, jc)
	}
	for _, c := range r.Criteria {
		f, id := splitKey(c.Key)
		jc := jsonCriterion{
			Checks:        orEmpty(c.Checks),
			Criterion:     id,
			Feature:       f,
			Key:           c.Key,
			RequiredLevel: string(c.RequiredLevel),
			Status:        string(c.Status),
		}
		if c.Reason != verdict.NoReason {
			reason := string(c.Reason)
			jc.Reason = &reason
		}
		out.Criteria = append(out.Criteria, jc)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		panic(err) // only strings, ints and bools
	}
	return buf.Bytes()
}

// Text renders the report for people: one line per criterion, then the
// summary and what the exit code means. Warnings are not included; the
// caller prints them to standard error.
func (r Report) Text() []byte {
	var b strings.Builder
	short := r.Commit
	if len(short) > 12 {
		short = short[:12]
	}
	if r.CI {
		fmt.Fprintf(&b, "craftrail status at %s (CI verdict for this commit)\n", short)
	} else {
		fmt.Fprintf(&b, "craftrail status at %s (advisory: local runs never satisfy the merge gate)\n", short)
	}
	if r.Dirty {
		b.WriteString("Tracked files differ from HEAD: results from this run count as stale.\n")
	}
	if r.Base != nil {
		fmt.Fprintf(&b, "Acceptance checked against %s (merge base %s): only links and waivers on the base count.\n", r.Base.Ref, gitrepo.Short(r.Base.Commit))
	} else {
		b.WriteString("Acceptance not checked: every link and waiver counts. Give --base to compare with the base branch.\n")
	}
	b.WriteString("\n")
	if len(r.Criteria) == 0 {
		fmt.Fprintf(&b, "No acceptance criteria found under %s/.\n", SpecsDir)
	} else {
		width := len("CRITERION")
		for _, c := range r.Criteria {
			width = max(width, len(c.Key))
		}
		row := func(key, status, level, reason, checks string) {
			line := fmt.Sprintf("%-*s  %-9s  %-14s  %-15s  %s", width, key, status, level, reason, checks)
			b.WriteString(strings.TrimRight(line, " ") + "\n")
		}
		row("CRITERION", "STATUS", "REQUIRED LEVEL", "REASON", "CHECKS")
		for _, c := range r.Criteria {
			reason := string(c.Reason)
			if reason == "" {
				reason = "-"
			}
			row(c.Key, string(c.Status), string(c.RequiredLevel), reason, strings.Join(c.Checks, ", "))
		}
	}
	s := r.summary()
	fmt.Fprintf(&b, "\n%s in %s: %d verified, %d waived, %d pending, %d failing, %d unlinked.\n",
		plural(len(r.Criteria), "criterion", "criteria"), plural(r.Features, "feature", "features"),
		s.Verified, s.Waived, s.Pending, s.Failing, s.Unlinked)
	if len(r.NotAdopted) > 0 {
		fmt.Fprintf(&b, "Not adopted, so not judged: %s.\n", strings.Join(r.NotAdopted, ", "))
	}
	if r.Base != nil {
		writeChanges(&b, r.Changes)
	}
	switch r.ExitCode() {
	case ExitSatisfied:
		b.WriteString("Exit 0: every criterion is verified or waived.\n")
	case ExitAcceptanceChanges:
		b.WriteString("Exit 3: every criterion would be verified or waived once the acceptance changes above are accepted; a human must review them before merge.\n")
	default:
		b.WriteString("Exit 1: at least one criterion is not verified or waived, even counting the links and waivers on this branch.\n")
	}
	return []byte(b.String())
}

// writeChanges lists the acceptance changes, one per line, in their sorted
// order.
func writeChanges(b *strings.Builder, changes []acceptance.Change) {
	if len(changes) == 0 {
		b.WriteString("No acceptance changes against the base.\n")
		return
	}
	fmt.Fprintf(b, "\nAcceptance changes for human review (%d):\n", len(changes))
	width := 0
	for _, c := range changes {
		width = max(width, len(c.Key()))
	}
	for _, c := range changes {
		detail := c.Check
		if len(c.Fields) > 0 {
			detail = strings.TrimSpace(detail + " (" + strings.Join(c.Fields, ", ") + ")")
		}
		line := fmt.Sprintf("  %-7s  %-9s  %-*s  %s", c.Kind, c.Item, width, c.Key(), detail)
		b.WriteString(strings.TrimRight(line, " ") + "\n")
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
