package status

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/KshitijV97/craft-rail/internal/evidence"
	"github.com/KshitijV97/craft-rail/internal/feature"
	"github.com/KshitijV97/craft-rail/internal/featuredir"
	"github.com/KshitijV97/craft-rail/internal/verdict"
)

// equivalent is the hand-written feature that exists in all three forms.
var equivalent = filepath.Join("..", "featuredir", "testdata", "equivalent")

const guestReport = `<testsuites><testsuite name="checkout">
<testcase classname="tests.checkout.GuestTests" name="test_card_payment_creates_order"/>
<testcase classname="tests.checkout.AddressTests" name="test_postcode | rejects"><failure message="boom"/></testcase>
</testsuite></testsuites>`

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
}

func gitT(t *testing.T, repo string, args ...string) string {
	t.Helper()
	full := append([]string{"-C", repo, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)
	cmd := exec.Command("git", full...)
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(kv), "GIT_") {
			env = append(env, kv)
		}
	}
	cmd.Env = append(env, "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func copyDir(t *testing.T, from, to string) {
	t.Helper()
	entries, err := os.ReadDir(from)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(from, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(to, e.Name()), string(data))
	}
}

// newRepo makes a git repository holding the guest-checkout feature in form
// and commits it. The JUnit report lives outside the repository.
func newRepo(t *testing.T, form string) (repo, report string) {
	t.Helper()
	requireGit(t)
	base := t.TempDir()
	repo = filepath.Join(base, "repo")
	copyDir(t, filepath.Join(equivalent, form, "002-guest-checkout"), filepath.Join(repo, "specs", "002-guest-checkout"))
	write(t, filepath.Join(repo, "README.md"), "demo\n")
	gitT(t, repo, "init", "-q")
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-q", "-m", "init")
	report = filepath.Join(base, "junit.xml")
	write(t, report, guestReport)
	record(t, repo, report)
	return repo, report
}

// record does what "craftrail run" does after the tests: it ties report to
// the commit repo is at (ADR-028).
func record(t *testing.T, repo, report string) {
	t.Helper()
	data, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	if err := evidence.Record(repo, gitT(t, repo, "rev-parse", "HEAD"), []string{evidence.Hash(data)}); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, opts Options) Report {
	t.Helper()
	r, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func statuses(r Report) map[string]string {
	out := map[string]string{}
	for _, c := range r.Criteria {
		out[c.Key] = string(c.Status) + "/" + string(c.Reason)
	}
	return out
}

func TestStatusOfAFeature(t *testing.T) {
	repo, report := newRepo(t, "yaml")
	r := run(t, Options{Repo: repo, JUnit: []string{report}})
	want := map[string]string{
		"002-guest-checkout:AC-001": "verified/",
		"002-guest-checkout:AC-002": "failing/failed",
		"002-guest-checkout:AC-003": "waived/",
	}
	if got := statuses(r); !reflect.DeepEqual(got, want) {
		t.Errorf("statuses = %v, want %v", got, want)
	}
	if r.ExitCode() != ExitUnsatisfied || r.Dirty || r.Features != 1 {
		t.Errorf("exit %d, dirty %v, features %d", r.ExitCode(), r.Dirty, r.Features)
	}
	if r.Commit != gitT(t, repo, "rev-parse", "HEAD") {
		t.Errorf("commit = %s", r.Commit)
	}
}

func TestNoReportsMeansNoEvidence(t *testing.T) {
	repo, _ := newRepo(t, "json")
	got := statuses(run(t, Options{Repo: repo}))
	if got["002-guest-checkout:AC-001"] != "pending/no-evidence" || got["002-guest-checkout:AC-003"] != "waived/" {
		t.Errorf("statuses = %v", got)
	}
}

// The Markdown, YAML and JSON forms of one feature give identical verdicts
// (M1 exit criterion, ADR-017).
func TestFormsGiveIdenticalVerdicts(t *testing.T) {
	var first []byte
	for _, form := range []string{"markdown", "yaml", "json"} {
		repo, report := newRepo(t, form)
		var doc struct {
			Criteria json.RawMessage `json:"criteria"`
			Summary  json.RawMessage `json:"summary"`
			ExitCode int             `json:"exit_code"`
		}
		if err := json.Unmarshal(run(t, Options{Repo: repo, JUnit: []string{report}}).JSON(), &doc); err != nil {
			t.Fatal(err)
		}
		got, _ := json.Marshal(doc)
		if first == nil {
			first = got
		} else if !bytes.Equal(got, first) {
			t.Errorf("%s verdict differs:\n%s\nvs\n%s", form, got, first)
		}
	}
}

// Two runs on the same inputs give byte-identical output (M1 slice 4 exit
// criterion; AC-009 of the archived feature 002).
func TestTwoRunsAreByteIdentical(t *testing.T) {
	repo, report := newRepo(t, "markdown")
	opts := Options{Repo: repo, JUnit: []string{report, report}}
	a, b := run(t, opts), run(t, opts)
	if !bytes.Equal(a.JSON(), b.JSON()) {
		t.Error("JSON output differs between runs")
	}
	if !bytes.Equal(a.Text(), b.Text()) {
		t.Error("text output differs between runs")
	}
}

func snapshot(t *testing.T, repo string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{"<status>": []byte(gitT(t, repo, "status", "--porcelain", "--ignored"))}
	err := filepath.Walk(repo, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(repo, path)
		if info.IsDir() {
			return nil
		}
		if strings.HasPrefix(rel, ".git"+string(filepath.Separator)) && rel != filepath.Join(".git", "index") {
			return nil
		}
		data, err := os.ReadFile(path)
		out[rel] = data
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A run leaves the repository exactly as it was, index included (M1 slice 4
// exit criterion), whether it succeeds or fails.
func TestTreeUnchangedAfterARun(t *testing.T) {
	repo, report := newRepo(t, "markdown")
	write(t, filepath.Join(repo, "README.md"), "edited\n") // a dirty tree is the riskiest case
	before := snapshot(t, repo)
	run(t, Options{Repo: repo, JUnit: []string{report}})
	if _, err := Run(Options{Repo: repo, JUnit: []string{filepath.Join(repo, "missing.xml")}}); err == nil {
		t.Fatal("run with a missing report succeeded")
	}
	if after := snapshot(t, repo); !reflect.DeepEqual(before, after) {
		t.Error("the repository changed during a run")
	}
}

func TestDirtyTreeResultsAreStale(t *testing.T) {
	repo, report := newRepo(t, "yaml")
	write(t, filepath.Join(repo, "README.md"), "edited\n")
	r := run(t, Options{Repo: repo, JUnit: []string{report}})
	if !r.Dirty {
		t.Error("Dirty = false")
	}
	got := statuses(r)
	if got["002-guest-checkout:AC-001"] != "pending/stale" || got["002-guest-checkout:AC-002"] != "pending/stale" {
		t.Errorf("statuses = %v, want stale", got)
	}
	if !strings.Contains(strings.Join(r.Warnings, "\n"), "tracked files differ from HEAD") {
		t.Errorf("warnings = %v", r.Warnings)
	}
	if !strings.Contains(string(r.Text()), "count as stale") {
		t.Error("text output does not mention the dirty tree")
	}
}

func TestDiscovery(t *testing.T) {
	repo, _ := newRepo(t, "json")
	write(t, filepath.Join(repo, "specs", "003-not-yet", "verification.md"), "# Old format\n")
	write(t, filepath.Join(repo, "specs", "004-Bad-Name", "feature.json"), "{}")
	write(t, filepath.Join(repo, "specs", "notes", "x.md"), "notes\n")
	write(t, filepath.Join(repo, "specs", "README.md"), "a file, not a folder\n")
	r := run(t, Options{Repo: repo})
	if r.Features != 1 || !reflect.DeepEqual(r.NotAdopted, []string{"003-not-yet"}) {
		t.Errorf("features %d, not adopted %v", r.Features, r.NotAdopted)
	}
	warnings := strings.Join(r.Warnings, "\n")
	if !strings.Contains(warnings, "specs/004-Bad-Name: skipped") || strings.Contains(warnings, "notes") {
		t.Errorf("warnings = %v", r.Warnings)
	}
}

func TestNoFeaturesIsSatisfiedAndSaysSo(t *testing.T) {
	requireGit(t)
	repo := t.TempDir()
	write(t, filepath.Join(repo, "a.txt"), "a\n")
	gitT(t, repo, "init", "-q")
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-q", "-m", "init")
	r := run(t, Options{Repo: repo})
	if r.ExitCode() != ExitSatisfied || len(r.Criteria) != 0 {
		t.Errorf("exit %d, criteria %v", r.ExitCode(), r.Criteria)
	}
	if !strings.Contains(string(r.Text()), "No acceptance criteria found under specs/.") {
		t.Errorf("text = %s", r.Text())
	}
}

func TestAllSatisfiedExitsZero(t *testing.T) {
	repo, base := newRepo(t, "json")
	report := filepath.Join(filepath.Dir(base), "green.xml")
	write(t, report, `<testsuite>
<testcase classname="tests.checkout.GuestTests" name="test_card_payment_creates_order"/>
<testcase classname="tests.checkout.AddressTests" name="test_postcode | rejects"/>
</testsuite>`)
	record(t, repo, report)
	r := run(t, Options{Repo: repo, JUnit: []string{report}})
	if r.ExitCode() != ExitSatisfied {
		t.Errorf("exit %d, statuses %v", r.ExitCode(), statuses(r))
	}
	if !strings.Contains(string(r.Text()), "Exit 0: every criterion is verified or waived.") {
		t.Errorf("text = %s", r.Text())
	}
}

func TestInputErrors(t *testing.T) {
	t.Run("malformed feature names file and line", func(t *testing.T) {
		repo, _ := newRepo(t, "yaml")
		path := filepath.Join(repo, "specs", "002-guest-checkout", "feature.yaml")
		data, _ := os.ReadFile(path)
		write(t, path, strings.Replace(string(data), "level: unit", "level: e2e", 1))
		_, err := Run(Options{Repo: repo})
		var input *feature.Error
		if !errors.As(err, &input) || input.File != path || input.Line < 2 {
			t.Fatalf("err = %v, want an input error at a line of %s", err, path)
		}
	})
	t.Run("two forms in one folder", func(t *testing.T) {
		repo, _ := newRepo(t, "yaml")
		write(t, filepath.Join(repo, "specs", "002-guest-checkout", "feature.json"), "{}")
		if _, err := Run(Options{Repo: repo}); err == nil || !strings.Contains(err.Error(), "exactly one form") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("bad report names the file", func(t *testing.T) {
		repo, report := newRepo(t, "yaml")
		write(t, report, "<html/>")
		_, err := Run(Options{Repo: repo, JUnit: []string{report}})
		var re *evidence.ReportError
		if !errors.As(err, &re) || !strings.Contains(err.Error(), report) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("not a git repository", func(t *testing.T) {
		requireGit(t)
		_, err := Run(Options{Repo: filepath.Join(t.TempDir(), "missing")})
		var ge *evidence.GitError
		if !errors.As(err, &ge) {
			t.Fatalf("err = %v, want a GitError", err)
		}
	})
}

// The JSON contract: keys sorted at every level, reason null when satisfied,
// checks and lists never null, and the schema version and advisory label
// present (ADR-013, ADR-020).
func TestJSONContract(t *testing.T) {
	repo, report := newRepo(t, "markdown")
	out := run(t, Options{Repo: repo, JUnit: []string{report}}).JSON()
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	wantKeys := []string{"acceptance", "advisory", "commit", "criteria", "dirty", "exit_code", "not_adopted", "schema", "summary", "warnings"}
	if got := keysInOrder(t, out); !reflect.DeepEqual(got, wantKeys) {
		t.Errorf("top-level keys = %v, want %v", got, wantKeys)
	}
	var parsed struct {
		Advisory   bool     `json:"advisory"`
		Schema     string   `json:"schema"`
		ExitCode   int      `json:"exit_code"`
		NotAdopted []string `json:"not_adopted"`
		Warnings   []string `json:"warnings"`
		Summary    map[string]int
		Criteria   []map[string]any `json:"criteria"`
	}
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatal(err)
	}
	if !parsed.Advisory || parsed.Schema != "craftrail.status/2" || parsed.ExitCode != 1 || parsed.NotAdopted == nil || parsed.Warnings == nil {
		t.Errorf("header = %+v", parsed)
	}
	// Without --base, acceptance is reported as not checked, with no base
	// and an empty, never null, list of changes.
	if got, want := string(doc["acceptance"]), `{
    "base": null,
    "changes": [],
    "checked": false,
    "satisfied_if_accepted": false
  }`; got != want {
		t.Errorf("acceptance = %s, want %s", got, want)
	}
	if want := map[string]int{"failing": 1, "pending": 0, "unlinked": 0, "verified": 1, "waived": 1}; !reflect.DeepEqual(parsed.Summary, want) {
		t.Errorf("summary = %v, want %v", parsed.Summary, want)
	}
	wantCrit := []string{"checks", "criterion", "feature", "key", "reason", "required_level", "status"}
	for _, c := range parsed.Criteria {
		var got []string
		for k := range c {
			got = append(got, k)
		}
		if len(got) != len(wantCrit) {
			t.Errorf("criterion keys = %v", got)
		}
		if c["status"] == "waived" && (c["reason"] != nil || c["checks"] == nil) {
			t.Errorf("waived criterion = %v, want reason null and checks []", c)
		}
	}
	if !bytes.Contains(out, []byte(`"reason": null`)) || !bytes.Contains(out, []byte(`"checks": []`)) {
		t.Error("expected a null reason and an empty checks list in the output")
	}
}

// keysInOrder returns the top-level keys of a JSON object as written.
func keysInOrder(t *testing.T, data []byte) []string {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(data))
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, tok.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			t.Fatal(err)
		}
	}
	return keys
}

func TestRequiredArtifactsWarn(t *testing.T) {
	requireGit(t)
	repo := t.TempDir()
	data, err := os.ReadFile(filepath.Join("..", "..", "examples", "001-account-recovery.json"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(repo, "specs", "001-account-recovery", "feature.json"), string(data))
	gitT(t, repo, "init", "-q")
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-q", "-m", "init")
	r := run(t, Options{Repo: repo})
	if !strings.Contains(strings.Join(r.Warnings, "\n"), "001-account-recovery:AC-002 lists required artifacts") {
		t.Errorf("warnings = %v", r.Warnings)
	}
	if got := statuses(r)["001-account-recovery:AC-002"]; got != string(verdict.Pending)+"/"+string(verdict.NoEvidence) {
		t.Errorf("AC-002 = %s", got)
	}
}

// This repository reports on itself (M1 exit criterion): craftrail status
// runs on the repository's own specs without an input error and gives a
// status for every criterion of its M1 feature, at the real HEAD.
func TestRepositoryReportsOnItself(t *testing.T) {
	requireGit(t)
	root := filepath.Join("..", "..")
	own, _, err := featuredir.Load(filepath.Join(root, SpecsDir, "001-commit-bound-verdict-core"))
	if err != nil {
		t.Fatalf("the repository's own M1 feature does not load: %v", err)
	}
	r, err := Run(Options{Repo: root})
	if err != nil {
		t.Fatalf("craftrail status on this repository failed with invalid input: %v", err)
	}
	got := map[string]bool{}
	for _, c := range r.Criteria {
		got[c.Key] = true
	}
	for _, c := range own.Criteria {
		if key := own.ID + ":" + c.ID; !got[key] {
			t.Errorf("no status for %s", key)
		}
	}
	if head := gitT(t, root, "rev-parse", "HEAD"); r.Commit != head {
		t.Errorf("commit = %s, want HEAD %s", r.Commit, head)
	}
	if code := r.ExitCode(); code != ExitSatisfied && code != ExitUnsatisfied {
		t.Errorf("exit code = %d", code)
	}
}
