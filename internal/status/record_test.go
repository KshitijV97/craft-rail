package status

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const guestAC1 = "002-guest-checkout:AC-001"

// A report left over from an earlier commit is stale outside CI (ADR-028,
// issue 26); in CI the workflow answers for producing it at the commit.
func TestReportWithoutARecordAtHeadIsStale(t *testing.T) {
	repo, report := newRepo(t, "yaml")
	if got := statuses(run(t, Options{Repo: repo, JUnit: []string{report}}))[guestAC1]; got != "verified/" {
		t.Fatalf("recorded report: %s", got)
	}
	gitT(t, repo, "commit", "-q", "--allow-empty", "-m", "next")

	r := run(t, Options{Repo: repo, JUnit: []string{report, report}})
	if got := statuses(r)[guestAC1]; got != "pending/stale" || r.Dirty {
		t.Errorf("leftover report: %s, dirty %v", got, r.Dirty)
	}
	if len(r.Warnings) != 1 || !strings.HasPrefix(r.Warnings[0], report+": no record") || !strings.Contains(r.Warnings[0], "craftrail run") {
		t.Errorf("warnings = %q", r.Warnings)
	}

	ci := run(t, Options{Repo: repo, JUnit: []string{report}, CI: true})
	if got := statuses(ci)[guestAC1]; got != "verified/" || len(ci.Warnings) != 0 {
		t.Errorf("CI: %s, warnings %q", got, ci.Warnings)
	}
}

// Each report stands alone, and a record is for its exact bytes.
func TestOnlyRecordedReportsCount(t *testing.T) {
	repo, report := newRepo(t, "yaml")
	other := filepath.Join(filepath.Dir(report), "other.xml")
	write(t, other, `<testsuite><testcase classname="tests.checkout.GuestTests" name="test_card_payment_creates_order"><failure/></testcase></testsuite>`)
	r := run(t, Options{Repo: repo, JUnit: []string{other, report}})
	if got := statuses(r)[guestAC1]; got != "verified/" || len(r.Warnings) != 1 || !strings.HasPrefix(r.Warnings[0], other) {
		t.Errorf("unrecorded second report: %s, warnings %q", got, r.Warnings)
	}
	data, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	write(t, report, string(data)+"\n")
	if got := statuses(run(t, Options{Repo: repo, JUnit: []string{report}}))[guestAC1]; got != "pending/stale" {
		t.Errorf("edited report: %s", got)
	}
}
