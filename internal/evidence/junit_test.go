package evidence

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/KshitijV97/craft-rail/internal/verdict"
)

// Ported from the archived repository's tests/test_status_junit.py, against
// the same fixtures (testdata/junit).

const cli = "tests.test_cli.CliTests"

func fixture(name string) string { return filepath.Join("testdata", "junit", name) }

func parse(t *testing.T, name string) []Observation {
	t.Helper()
	obs, err := ReadReport(fixture(name))
	if err != nil {
		t.Fatal(err)
	}
	return obs
}

func checks(obs []Observation) []string {
	out := make([]string, len(obs))
	for i, o := range obs {
		out[i] = o.Check
	}
	return out
}

// Check IDs are the runner's classname and name joined with "::".
func TestRealPytestReportUsesClassnameAndName(t *testing.T) {
	obs := parse(t, "pytest_real.xml")
	if len(obs) != 5 {
		t.Fatalf("got %d observations, want 5", len(obs))
	}
	if want := (Observation{cli + "::test_no_command_is_a_usage_error", verdict.Passed}); obs[0] != want {
		t.Errorf("first = %#v, want %#v", obs[0], want)
	}
	for _, o := range obs {
		if o.Outcome != verdict.Passed {
			t.Errorf("%s = %s, want passed", o.Check, o.Outcome)
		}
	}
}

func TestMissingClassnameGivesEmptyPrefix(t *testing.T) {
	if got := parse(t, "bare_suite.xml")[1].Check; got != "::no_class" {
		t.Errorf("check = %q, want ::no_class", got)
	}
}

func TestNestedSuitesInDocumentOrder(t *testing.T) {
	if got, want := checks(parse(t, "nested.xml")), []string{"a.B::t1", "a.B::t2", "a.C::t3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("checks = %v, want %v", got, want)
	}
}

func TestBareTestsuiteRoot(t *testing.T) {
	if got, want := checks(parse(t, "bare_suite.xml")), []string{"x.Y::ok", "::no_class"}; !reflect.DeepEqual(got, want) {
		t.Errorf("checks = %v, want %v", got, want)
	}
}

// Every run is kept; deciding between runs is the verdict rules' job.
func TestMultipleFilesKeepGivenOrderAndDuplicateRuns(t *testing.T) {
	reports, err := ReadReports([]string{fixture("second_run.xml"), fixture("pytest_real.xml")})
	if err != nil {
		t.Fatal(err)
	}
	var obs []Observation
	for _, r := range reports {
		obs = append(obs, r.Observations...)
	}
	check := cli + "::test_version_flag_prints_package_version"
	if want := (Observation{check, verdict.Failed}); obs[0] != want {
		t.Errorf("first = %#v, want %#v", obs[0], want)
	}
	n := 0
	for _, o := range obs {
		if o.Check == check {
			n++
		}
	}
	if n != 2 || len(obs) != 6 {
		t.Errorf("runs of %s = %d (want 2), total = %d (want 6)", check, n, len(obs))
	}
}

func TestNoFilesGivesNoObservations(t *testing.T) {
	if reports, err := ReadReports(nil); err != nil || len(reports) != 0 {
		t.Errorf("ReadReports(nil) = %v, %v", reports, err)
	}
}

func TestChildElementsMapToOutcomes(t *testing.T) {
	got := map[string]verdict.Outcome{}
	for _, o := range parse(t, "outcomes.xml") {
		got[o.Check] = o.Outcome
	}
	want := map[string]verdict.Outcome{
		"c::skipped": verdict.Skipped,
		"c::errored": verdict.Failed,
		"c::failed":  verdict.Failed,
		"c::both":    verdict.Failed,
		"c::passed":  verdict.Passed,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("outcomes = %v, want %v", got, want)
	}
}

// A failed run followed by a passing retry still records the failure.
func TestRetryChildrenAddAFailedRun(t *testing.T) {
	want := []Observation{
		{"c::rerun_failure", verdict.Failed},
		{"c::rerun_failure", verdict.Failed},
		{"c::rerun_failure", verdict.Passed},
		{"c::flaky", verdict.Failed},
		{"c::flaky", verdict.Passed},
		{"c::flaky_error", verdict.Failed},
		{"c::flaky_error", verdict.Passed},
		{"c::always_bad", verdict.Failed},
		{"c::always_bad", verdict.Failed},
	}
	if got := parse(t, "reruns.xml"); !reflect.DeepEqual(got, want) {
		t.Errorf("runs = %v, want %v", got, want)
	}
}

// CraftRail stamps the commit; the report never supplies one (ADR-008).
func TestReportCommitClaimsAreIgnored(t *testing.T) {
	obs := parse(t, "properties_commit.xml")
	if want := []Observation{{"c::t", verdict.Passed}}; !reflect.DeepEqual(obs, want) {
		t.Fatalf("observations = %v, want %v", obs, want)
	}
	if got, want := Stamp(obs, "abc123"), []verdict.Result{{Check: "c::t", Outcome: verdict.Passed, Commit: "abc123"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("Stamp = %v, want %v", got, want)
	}
}

func TestStampAcceptsNoCommit(t *testing.T) {
	results := Stamp(parse(t, "outcomes.xml"), "")
	if len(results) != 5 {
		t.Fatalf("got %d results, want 5", len(results))
	}
	for _, r := range results {
		if r.Commit != "" {
			t.Errorf("%s commit = %q, want empty", r.Check, r.Commit)
		}
	}
}

func TestStampEmpty(t *testing.T) {
	if got := Stamp(nil, "abc"); len(got) != 0 {
		t.Errorf("Stamp(nil) = %v", got)
	}
}

// Bad input fails with one error naming the file.
func TestRejections(t *testing.T) {
	tests := []struct{ name, fragment string }{
		{"doctype.xml", "DTD or entity"},
		{"entity_bomb.xml", "DTD or entity"},
		{"utf16_doctype.xml", "DTD or entity"},
		{"malformed.xml", "malformed XML"},
		{"empty.xml", "malformed XML"},
		{"missing_name.xml", "no name"},
		{"wrong_root.xml", "<html>"},
		{"does_not_exist.xml", "cannot read report"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ReadReport(fixture(tt.name))
			var re *ReportError
			if !errors.As(err, &re) {
				t.Fatalf("err = %v, want a ReportError", err)
			}
			if !strings.Contains(err.Error(), tt.name) || !strings.Contains(err.Error(), tt.fragment) {
				t.Errorf("err = %q, want it to name %s and contain %q", err, tt.name, tt.fragment)
			}
		})
	}
}

func TestMoreRejections(t *testing.T) {
	tests := []struct{ name, doc, fragment string }{
		{"second root", `<testsuite name="a"/><testsuite name="b"/>`, "a second root element"},
		{"text after root", `<testsuite name="a"/>junk`, "text after the root element"},
		{"undeclared entity", `<testsuite><testcase classname="c" name="&x;"/></testsuite>`, "malformed XML"},
		{"lower-case doctype", `<!doctype testsuite><testsuite/>`, "DTD or entity"},
		{"directive after root", `<testsuite/><!doctype x>`, "DTD or entity"},
		{"text before root", `junk<testsuite/>`, "text before the root element"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseReport([]byte(tt.doc), "r.xml")
			if err == nil || !strings.Contains(err.Error(), tt.fragment) {
				t.Errorf("err = %v, want it to contain %q", err, tt.fragment)
			}
		})
	}
	// Comments and processing instructions may follow the root.
	if _, err := ParseReport([]byte("<testsuite/>\n<!-- end -->\n<?pi x?>\n"), "r.xml"); err != nil {
		t.Errorf("trailing comment rejected: %v", err)
	}
}

func TestDirectoryIsUnreadable(t *testing.T) {
	_, err := ReadReport(filepath.Join("testdata", "junit"))
	if err == nil || !strings.Contains(err.Error(), "cannot read") {
		t.Errorf("err = %v, want a cannot-read error", err)
	}
}

func TestOversizedFileIsRejected(t *testing.T) {
	old := maxReportBytes
	t.Cleanup(func() { maxReportBytes = old })
	maxReportBytes = 100
	big := filepath.Join(t.TempDir(), "big.xml")
	if err := os.WriteFile(big, []byte("<testsuite>"+strings.Repeat(" ", 200)+"</testsuite>"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := ReadReport(big)
	if err == nil || !strings.Contains(err.Error(), "big.xml") || !strings.Contains(err.Error(), "larger than 100") {
		t.Errorf("err = %v", err)
	}
}

func TestFileAtTheCapIsAccepted(t *testing.T) {
	data, err := os.ReadFile(fixture("bare_suite.xml"))
	if err != nil {
		t.Fatal(err)
	}
	old := maxReportBytes
	t.Cleanup(func() { maxReportBytes = old })
	maxReportBytes = int64(len(data))
	if got := parse(t, "bare_suite.xml"); len(got) != 2 {
		t.Errorf("got %d observations, want 2", len(got))
	}
}

func TestOneBadFileFailsTheWholeBatch(t *testing.T) {
	if _, err := ReadReports([]string{fixture("nested.xml"), fixture("malformed.xml")}); err == nil {
		t.Error("batch with a malformed file succeeded")
	}
}
