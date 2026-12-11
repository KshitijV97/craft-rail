// Command gojunit converts "go test -json" output into a JUnit XML report,
// so that this repository's own Go tests can be evidence for its own
// acceptance criteria. It uses only the standard library and is a CI tool,
// not part of the craftrail binary.
//
//	go test -json ./... | go run ./tools/gojunit > junit.xml
//
// Each test, subtests included, becomes one <testcase> whose classname is the
// package path relative to the module (internal/status) and whose name is the
// test name (TestTwoRunsAreByteIdentical, TestStatus/help). A CraftRail check
// for it is therefore "internal/status::TestTwoRunsAreByteIdentical".
//
// A test that never reported pass, fail or skip (a panic or a timeout) is a
// failure, and so is a package that failed outside any test, such as a build
// failure, reported as the test case "<package>::[package]". Output is sorted,
// so the same results always give the same report.
package main

import (
	"bufio"
	"encoding/json"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// event is one line of "go test -json" output.
type event struct {
	Action  string
	Package string
	Test    string
	Output  string
}

type testcase struct {
	XMLName   xml.Name `xml:"testcase"`
	Classname string   `xml:"classname,attr"`
	Name      string   `xml:"name,attr"`
	Failure   *message `xml:"failure,omitempty"`
	Skipped   *message `xml:"skipped,omitempty"`
}

type message struct {
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

type testsuite struct {
	XMLName  xml.Name   `xml:"testsuite"`
	Name     string     `xml:"name,attr"`
	Tests    int        `xml:"tests,attr"`
	Failures int        `xml:"failures,attr"`
	Skipped  int        `xml:"skipped,attr"`
	Cases    []testcase `xml:"testcase"`
}

type testsuites struct {
	XMLName xml.Name    `xml:"testsuites"`
	Suites  []testsuite `xml:"testsuite"`
}

// PackageCase is the test case name for a failure outside any test.
const PackageCase = "[package]"

type result struct {
	action string // pass, fail, skip, or "" while running
	output strings.Builder
}

// Convert reads "go test -json" events and returns the JUnit report.
// modulePath is stripped from package paths to form classnames.
func Convert(r io.Reader, modulePath string) ([]byte, error) {
	tests := map[[2]string]*result{}
	packages := map[string]*result{}
	get := func(m map[[2]string]*result, k [2]string) *result {
		if m[k] == nil {
			m[k] = &result{}
		}
		return m[k]
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<20), 64<<20)
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		if text == "" {
			continue
		}
		if !strings.HasPrefix(text, "{") {
			// Build errors and other plain lines reach the stream when a
			// package cannot be compiled; the package's fail event follows.
			continue
		}
		var e event
		if err := json.Unmarshal([]byte(text), &e); err != nil {
			return nil, fmt.Errorf("line %d: not a go test -json event: %v", line, err)
		}
		if e.Package == "" {
			continue
		}
		if e.Test == "" {
			p := packages[e.Package]
			if p == nil {
				p = &result{}
				packages[e.Package] = p
			}
			switch e.Action {
			case "output":
				p.output.WriteString(e.Output)
			case "pass", "fail", "skip":
				p.action = e.Action
			}
			continue
		}
		t := get(tests, [2]string{e.Package, e.Test})
		switch e.Action {
		case "output":
			t.output.WriteString(e.Output)
		case "pass", "fail", "skip":
			t.action = e.Action
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}

	byPackage := map[string][]testcase{}
	for k, t := range tests {
		c := testcase{Classname: classname(k[0], modulePath), Name: k[1]}
		switch t.action {
		case "pass":
		case "skip":
			c.Skipped = &message{Message: "skipped", Text: t.output.String()}
		case "fail":
			c.Failure = &message{Message: "failed", Text: t.output.String()}
		default:
			c.Failure = &message{Message: "did not finish (panic or timeout)", Text: t.output.String()}
		}
		byPackage[k[0]] = append(byPackage[k[0]], c)
	}
	for pkg, p := range packages {
		failedTests := false
		for _, c := range byPackage[pkg] {
			if c.Failure != nil {
				failedTests = true
			}
		}
		// A failing package with no failing test failed outside the tests:
		// a build failure, TestMain, or a test binary that crashed.
		if p.action == "fail" && !failedTests {
			byPackage[pkg] = append(byPackage[pkg], testcase{
				Classname: classname(pkg, modulePath),
				Name:      PackageCase,
				Failure:   &message{Message: "package failed outside any test", Text: p.output.String()},
			})
		}
	}

	var pkgs []string
	for pkg := range byPackage {
		pkgs = append(pkgs, pkg)
	}
	sort.Strings(pkgs)
	doc := testsuites{}
	for _, pkg := range pkgs {
		cases := byPackage[pkg]
		sort.Slice(cases, func(i, j int) bool { return cases[i].Name < cases[j].Name })
		s := testsuite{Name: classname(pkg, modulePath), Tests: len(cases), Cases: cases}
		for _, c := range cases {
			if c.Failure != nil {
				s.Failures++
			}
			if c.Skipped != nil {
				s.Skipped++
			}
		}
		doc.Suites = append(doc.Suites, s)
	}
	out, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), append(out, '\n')...), nil
}

// classname is the package path relative to the module; the module's root
// package is ".".
func classname(pkg, modulePath string) string {
	if pkg == modulePath {
		return "."
	}
	return strings.TrimPrefix(pkg, modulePath+"/")
}

// modulePathFrom reads the module path from a go.mod file.
func modulePathFrom(goMod string) (string, error) {
	data, err := os.ReadFile(goMod)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if fields := strings.Fields(line); len(fields) == 2 && fields[0] == "module" {
			return fields[1], nil
		}
	}
	return "", errors.New(goMod + " has no module line")
}

func main() {
	goMod := flag.String("gomod", "go.mod", "go.mod whose module path is stripped from package paths")
	out := flag.String("o", "", "write the report to this file instead of standard output")
	flag.Parse()
	module, err := modulePathFrom(*goMod)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gojunit:", err)
		os.Exit(2)
	}
	report, err := Convert(os.Stdin, module)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gojunit:", err)
		os.Exit(2)
	}
	if *out == "" {
		os.Stdout.Write(report)
		return
	}
	if err := os.WriteFile(*out, report, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "gojunit:", err)
		os.Exit(2)
	}
}
