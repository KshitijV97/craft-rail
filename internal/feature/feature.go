// Package feature holds one feature's acceptance criteria, verification links
// and waivers in the model shared by the Markdown, YAML and JSON forms
// (ADR-015, ADR-017), and parses and writes the Markdown and JSON forms.
//
// The YAML form lives in the yamlform subpackage, so the pinned YAML library
// stays out of this package and out of the verdict core (ADR-016).
//
// Every input error is an *Error whose message reads "file:line: message";
// callers report it as invalid input (exit code 2). Parsing never guesses
// around malformed input.
package feature

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/KshitijV97/craft-rail/internal/verdict"
)

// SchemaVersion is the version of the YAML and JSON file format.
const SchemaVersion = "craftrail.feature/1"

// MaxInputBytes caps the size of each input file.
const MaxInputBytes = 50 << 20

// Feature is one feature's criteria, links and waivers. Order is significant:
// criteria, links and waivers keep the order they were written in.
type Feature struct {
	ID       string
	Title    string
	Criteria []Criterion
	Links    []Link
	Waivers  []Waiver
}

// Criterion is one acceptance criterion and the level it requires (ADR-007).
type Criterion struct {
	ID    string
	Level verdict.Level
	Text  string
	// RequiredArtifacts lists kinds of attachment a passing check must
	// provide, such as screenshot or trace (ADR-022). Nil when none.
	RequiredArtifacts []string
}

// Link names a check that counts as evidence for a criterion of this feature.
// Dependencies says which dependencies an integration-level check uses for
// real and which are simulated; it is empty when none is given.
type Link struct {
	Criterion    string
	Check        string
	Level        verdict.Level
	Dependencies string
}

// Waiver records that a named human accepts a criterion going unverified.
type Waiver struct {
	Criterion string
	Approver  string
	Reason    string
	Scope     string
}

// Error is an input error at a place in a file.
type Error struct {
	File string
	Line int
	Msg  string
}

func (e *Error) Error() string { return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Msg) }

func errorf(p Pos, format string, args ...any) *Error {
	line := p.Line
	if line < 1 {
		line = 1
	}
	return &Error{File: p.File, Line: line, Msg: fmt.Sprintf(format, args...)}
}

// Pos is where a value was written.
type Pos struct {
	File string
	Line int
}

// positions records where each part of a parsed feature was written, so that
// validation can point at the offending line in any form.
type positions struct {
	ID, Title Pos
	Criteria  []Pos
	Links     []Pos
	Waivers   []Pos
}

// Patterns shared with schema/feature.schema.json; a test keeps them in step.
var (
	featureIDPattern   = regexp.MustCompile(`^[0-9]{3,}-[a-z0-9]+(-[a-z0-9]+)*$`)
	criterionIDPattern = regexp.MustCompile(`^AC-[0-9]{3,}$`)
	checkIDPattern     = regexp.MustCompile(`^[^:\s][^\n]*::[^\n]+$`)
	artifactPattern    = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
)

// emptyDependencies are Dependencies values that mean "none given".
var emptyDependencies = map[string]bool{"": true, "-": true, "—": true, "n/a": true, "none": true}

// normalize trims surrounding white space from every text value and maps the
// "none given" spellings of Dependencies to the empty string, so that the
// three forms of one feature give an identical model.
func normalize(f *Feature) {
	f.ID = strings.TrimSpace(f.ID)
	f.Title = strings.TrimSpace(f.Title)
	for i := range f.Criteria {
		c := &f.Criteria[i]
		c.ID = strings.TrimSpace(c.ID)
		c.Level = verdict.Level(strings.TrimSpace(string(c.Level)))
		c.Text = strings.TrimSpace(c.Text)
		for j := range c.RequiredArtifacts {
			c.RequiredArtifacts[j] = strings.TrimSpace(c.RequiredArtifacts[j])
		}
		if len(c.RequiredArtifacts) == 0 {
			c.RequiredArtifacts = nil
		}
	}
	for i := range f.Links {
		l := &f.Links[i]
		l.Criterion = strings.TrimSpace(l.Criterion)
		l.Check = strings.TrimSpace(l.Check)
		l.Level = verdict.Level(strings.TrimSpace(string(l.Level)))
		l.Dependencies = strings.TrimSpace(l.Dependencies)
		if emptyDependencies[strings.ToLower(l.Dependencies)] {
			l.Dependencies = ""
		}
	}
	for i := range f.Waivers {
		w := &f.Waivers[i]
		w.Criterion = strings.TrimSpace(w.Criterion)
		w.Approver = strings.TrimSpace(w.Approver)
		w.Reason = strings.TrimSpace(w.Reason)
		w.Scope = strings.TrimSpace(w.Scope)
	}
}

// validate applies the rules every form shares and returns the first
// violation, in file order.
func validate(f Feature, pos positions) error {
	if !featureIDPattern.MatchString(f.ID) {
		return errorf(pos.ID, "feature ID %q must be the folder name, like 001-account-recovery", f.ID)
	}
	if f.Title == "" {
		return errorf(pos.Title, "feature has an empty title")
	}
	if len(f.Criteria) == 0 {
		return errorf(pos.Title, "feature has no acceptance criteria")
	}
	defined := map[string]int{}
	for i, c := range f.Criteria {
		p := pos.Criteria[i]
		if !criterionIDPattern.MatchString(c.ID) {
			return errorf(p, "criterion ID %q must be AC- followed by at least three digits, like AC-001", c.ID)
		}
		if first, dup := defined[c.ID]; dup {
			return errorf(p, "duplicate criterion %s (first defined on line %d)", c.ID, pos.Criteria[first].Line)
		}
		defined[c.ID] = i
		if err := checkLevel(c.Level, p); err != nil {
			return err
		}
		if c.Text == "" {
			return errorf(p, "criterion %s has no text", c.ID)
		}
		seen := map[string]bool{}
		for _, a := range c.RequiredArtifacts {
			if !artifactPattern.MatchString(a) {
				return errorf(p, "criterion %s: artifact kind %q must be lower-case letters, digits and hyphens", c.ID, a)
			}
			if seen[a] {
				return errorf(p, "criterion %s lists artifact kind %q twice", c.ID, a)
			}
			seen[a] = true
		}
	}
	links := map[[2]string]int{}
	for i, l := range f.Links {
		p := pos.Links[i]
		if err := checkCriterionRef(l.Criterion, defined, p); err != nil {
			return err
		}
		if !checkIDPattern.MatchString(l.Check) {
			if l.Check == "" {
				return errorf(p, "link for %s has an empty check", l.Criterion)
			}
			return errorf(p, "check %q must be <JUnit classname>::<JUnit name>", l.Check)
		}
		if err := checkLevel(l.Level, p); err != nil {
			return err
		}
		if l.Level == verdict.Integration && l.Dependencies == "" {
			return errorf(p, "an integration link needs dependencies: say which are real and which are simulated")
		}
		k := [2]string{l.Criterion, l.Check}
		if first, dup := links[k]; dup {
			return errorf(p, "duplicate link for %s and check %q (first on line %d)", l.Criterion, l.Check, pos.Links[first].Line)
		}
		links[k] = i
	}
	waivers := map[string]int{}
	for i, w := range f.Waivers {
		p := pos.Waivers[i]
		if err := checkCriterionRef(w.Criterion, defined, p); err != nil {
			return err
		}
		for _, field := range []struct{ name, value string }{{"approver", w.Approver}, {"reason", w.Reason}, {"scope", w.Scope}} {
			if field.value == "" {
				return errorf(p, "waiver for %s has an empty %s", w.Criterion, field.name)
			}
		}
		if first, dup := waivers[w.Criterion]; dup {
			return errorf(p, "duplicate waiver for %s (first on line %d)", w.Criterion, pos.Waivers[first].Line)
		}
		waivers[w.Criterion] = i
	}
	return nil
}

func checkLevel(l verdict.Level, p Pos) error {
	if l.Valid() {
		return nil
	}
	known := make([]string, len(verdict.Levels))
	for i, k := range verdict.Levels {
		known[i] = string(k)
	}
	return errorf(p, "unknown level %q; expected one of %s", l, strings.Join(known, ", "))
}

func checkCriterionRef(id string, defined map[string]int, p Pos) error {
	if !criterionIDPattern.MatchString(id) {
		return errorf(p, "criterion %q is not an ID like AC-001", id)
	}
	if _, ok := defined[id]; !ok {
		return errorf(p, "criterion %s is not defined in this feature", id)
	}
	return nil
}

// decodeText checks an input file's size and encoding and returns its text
// without a byte-order mark.
func decodeText(data []byte, path string) (string, error) {
	if len(data) > MaxInputBytes {
		return "", errorf(Pos{File: path}, "file is larger than %d bytes", MaxInputBytes)
	}
	if !utf8.Valid(data) {
		return "", errorf(Pos{File: path}, "file is not valid UTF-8")
	}
	return strings.TrimPrefix(string(data), "\ufeff"), nil
}
