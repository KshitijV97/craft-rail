package status

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/KshitijV97/craft-rail/internal/verdict"
)

// The JSON contract, craftrail.status/1. Fields are declared in sorted order
// so the output's keys are sorted; nothing time- or machine-dependent is
// included, so identical inputs give byte-identical output.
type jsonReport struct {
	// Advisory is true for every local run: only the CI verdict for a commit
	// can satisfy the merge gate (ADR-020). It becomes false for CI runs in M2.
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

// JSON renders the report as the craftrail.status/1 contract, with a final
// newline.
func (r Report) JSON() []byte {
	out := jsonReport{
		Advisory:   true,
		Commit:     r.Commit,
		Criteria:   []jsonCriterion{},
		Dirty:      r.Dirty,
		ExitCode:   r.ExitCode(),
		NotAdopted: orEmpty(r.NotAdopted),
		Schema:     Schema,
		Summary:    r.summary(),
		Warnings:   orEmpty(r.Warnings),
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
	fmt.Fprintf(&b, "craftrail status at %s (advisory: local runs never satisfy the merge gate)\n", short)
	if r.Dirty {
		b.WriteString("Tracked files differ from HEAD: results from this run count as stale.\n")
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
	if r.ExitCode() == ExitSatisfied {
		b.WriteString("Exit 0: every criterion is verified or waived.\n")
	} else {
		b.WriteString("Exit 1: at least one criterion is not verified or waived.\n")
	}
	return []byte(b.String())
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
