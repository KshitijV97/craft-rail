// Package evidence reads check results and ties them to the commit CraftRail
// observed (ADR-004, ADR-008).
//
// A JUnit XML report says which checks ran and how each run ended. It says
// nothing CraftRail trusts about commits or environments: <properties> and
// every attribute other than a testcase's classname and name are ignored, and
// Stamp attaches the commit CraftRail read from git itself. A result from a
// working tree that differs from HEAD gets no commit, so it is never fresh.
// Outside CI, neither does one whose report has no run record at HEAD (see
// record.go).
//
// Reports are untrusted input. A file that is too large, or that declares a
// DTD or an entity, is rejected before any XML parsing; the parser expands no
// entities and fetches nothing.
package evidence

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/KshitijV97/craft-rail/internal/verdict"
)

// maxReportBytes caps the size of each report. A variable so a test can
// lower it.
var maxReportBytes int64 = 50 << 20

// forbiddenMarkers would let a report declare entities. XML parsers read
// UTF-16 too, where ASCII bytes are interleaved with NUL, so each marker is
// checked in UTF-8 and both UTF-16 byte orders.
var forbiddenMarkers = func() [][]byte {
	var out [][]byte
	for _, m := range []string{"<!DOCTYPE", "<!ENTITY"} {
		le, be := make([]byte, 0, 2*len(m)), make([]byte, 0, 2*len(m))
		for i := 0; i < len(m); i++ {
			le = append(le, m[i], 0)
			be = append(be, 0, m[i])
		}
		out = append(out, []byte(m), le, be)
	}
	return out
}()

// extraFailedRuns are runs a retrying runner recorded before its final result
// (Maven Surefire). Each is a failed run of the check: a check that fails on
// any run at the commit is failing, or flaky if it also passed (ADR-023).
var extraFailedRuns = map[string]bool{"rerunFailure": true, "rerunError": true, "flakyFailure": true, "flakyError": true}

// Observation is one run of one check as a report describes it, before
// CraftRail stamps a commit.
type Observation struct {
	Check   string
	Outcome verdict.Outcome
}

// ReportError is a report that could not be read as JUnit XML. Its message
// names the file. Callers report it as invalid input (exit code 2).
type ReportError struct {
	Source string
	Msg    string
}

func (e *ReportError) Error() string { return e.Source + ": " + e.Msg }

// Report is one report file: its observations and the hash of the bytes they
// were parsed from, which is what a run record names (ADR-028).
type Report struct {
	Path         string
	Hash         string
	Observations []Observation
}

// ReadReports parses every report in the order given. Runs are never merged:
// deciding between several runs of one check is the verdict rules' job.
func ReadReports(paths []string) ([]Report, error) {
	var all []Report
	for _, path := range paths {
		data, err := ReadFile(path)
		if err != nil {
			return nil, err
		}
		obs, err := ParseReport(data, path)
		if err != nil {
			return nil, err
		}
		all = append(all, Report{Path: path, Hash: Hash(data), Observations: obs})
	}
	return all, nil
}

// ReadReport parses one report file into observations in document order.
func ReadReport(path string) ([]Observation, error) {
	reports, err := ReadReports([]string{path})
	if err != nil {
		return nil, err
	}
	return reports[0].Observations, nil
}

// ReadFile reads a report's bytes, refusing one larger than the size cap.
func ReadFile(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, &ReportError{path, "cannot read report: " + reason(err)}
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxReportBytes+1))
	if err != nil {
		return nil, &ReportError{path, "cannot read report: " + reason(err)}
	}
	if int64(len(data)) > maxReportBytes {
		return nil, &ReportError{path, fmt.Sprintf("report is larger than %d bytes", maxReportBytes)}
	}
	return data, nil
}

func reason(err error) string {
	var pe *os.PathError
	if errors.As(err, &pe) {
		return pe.Err.Error()
	}
	return err.Error()
}

// element is a generic XML element: its name, attributes and child elements.
type element struct {
	XMLName  xml.Name
	Attrs    []xml.Attr `xml:",any,attr"`
	Children []element  `xml:",any"`
}

func (e element) attr(name string) string {
	for _, a := range e.Attrs {
		if a.Name.Space == "" && a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

// ParseReport parses report bytes. source names the file in error messages.
// Both root shapes, <testsuites> and a bare <testsuite>, are accepted, and
// test cases are found at any depth.
func ParseReport(data []byte, source string) ([]Observation, error) {
	for _, m := range forbiddenMarkers {
		if bytes.Contains(data, m) {
			return nil, &ReportError{source, "report declares a DTD or entity, which is not allowed"}
		}
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	start, err := rootStart(dec)
	if err != nil {
		if errors.Is(err, errDirective) {
			return nil, &ReportError{source, "report declares a DTD or entity, which is not allowed"}
		}
		return nil, &ReportError{source, "malformed XML: " + err.Error()}
	}
	var root element
	if err := dec.DecodeElement(&root, &start); err != nil {
		return nil, &ReportError{source, "malformed XML: " + err.Error()}
	}
	if err := onlyMiscAfterRoot(dec); err != nil {
		if errors.Is(err, errDirective) {
			return nil, &ReportError{source, "report declares a DTD or entity, which is not allowed"}
		}
		return nil, &ReportError{source, "malformed XML: " + err.Error()}
	}
	if name := root.XMLName.Local; name != "testsuites" && name != "testsuite" {
		return nil, &ReportError{source, fmt.Sprintf("root element is <%s>, expected <testsuites> or <testsuite>", name)}
	}
	var out []Observation
	var walk func(e element) error
	walk = func(e element) error {
		if e.XMLName.Local != "testcase" {
			for _, c := range e.Children {
				if err := walk(c); err != nil {
					return err
				}
			}
			return nil
		}
		name := e.attr("name")
		if name == "" {
			return &ReportError{source, "a <testcase> has no name attribute"}
		}
		check := e.attr("classname") + "::" + name
		failed, skipped := false, false
		for _, c := range e.Children {
			switch tag := c.XMLName.Local; {
			case extraFailedRuns[tag]:
				out = append(out, Observation{check, verdict.Failed})
			case tag == "failure" || tag == "error":
				failed = true
			case tag == "skipped":
				skipped = true
			}
		}
		outcome := verdict.Passed
		switch {
		case failed:
			outcome = verdict.Failed
		case skipped:
			outcome = verdict.Skipped
		}
		out = append(out, Observation{check, outcome})
		return nil
	}
	if err := walk(root); err != nil {
		return nil, err
	}
	return out, nil
}

// errDirective marks a <!...> declaration, such as a DOCTYPE in any letter
// case. encoding/xml would skip it without expanding anything; CraftRail
// rejects it so that no report declares a DTD.
var errDirective = errors.New("XML directive")

// rootStart reads up to the root element's start tag, rejecting directives.
func rootStart(dec *xml.Decoder) (xml.StartElement, error) {
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return xml.StartElement{}, errors.New("no root element")
		}
		if err != nil {
			return xml.StartElement{}, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			return t, nil
		case xml.Directive:
			return xml.StartElement{}, errDirective
		case xml.CharData:
			if len(bytes.TrimSpace(t)) > 0 {
				return xml.StartElement{}, errors.New("text before the root element")
			}
		}
	}
}

// onlyMiscAfterRoot rejects a second root element or text after the root;
// comments, processing instructions and white space may follow it.
func onlyMiscAfterRoot(dec *xml.Decoder) error {
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.Directive:
			return errDirective
		case xml.StartElement:
			return fmt.Errorf("a second root element <%s>", t.Name.Local)
		case xml.CharData:
			if len(bytes.TrimSpace(t)) > 0 {
				return errors.New("text after the root element")
			}
		}
	}
}

// Stamp turns observations into results stamped with commit, the commit
// CraftRail observed. An empty commit means the runs cannot be tied to a
// commit, and such results are never fresh evidence (ADR-004).
func Stamp(observations []Observation, commit string) []verdict.Result {
	results := make([]verdict.Result, len(observations))
	for i, o := range observations {
		results[i] = verdict.Result{Check: o.Check, Outcome: o.Outcome, Commit: commit}
	}
	return results
}
