package status

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/KshitijV97/craft-rail/internal/acceptance"
	"github.com/KshitijV97/craft-rail/internal/feature"
	"github.com/KshitijV97/craft-rail/internal/verdict"
)

// M2 slice 3: craftrail status --base. Only links and waivers on the base
// count; acceptance changes give exit 3 once nothing else is left (ADR-014,
// ADR-027).

const demoReport = `<testsuites><testsuite name="demo">
<testcase classname="demo" name="passes"/>
<testcase classname="demo" name="also_passes"/>
<testcase classname="demo" name="fails"><failure message="boom"/></testcase>
</testsuite></testsuites>`

const (
	passes     = "demo::passes"
	alsoPasses = "demo::also_passes"
	fails      = "demo::fails"
)

// demoMain is the feature on main: AC-001 verified by an accepted link,
// AC-002 waived.
func demoMain() feature.Feature {
	return feature.Feature{
		ID:    "010-demo",
		Title: "Demo",
		Criteria: []feature.Criterion{
			{ID: "AC-001", Level: verdict.Unit, Text: "First."},
			{ID: "AC-002", Level: verdict.Unit, Text: "Second."},
		},
		Links:   []feature.Link{{Criterion: "AC-001", Check: passes, Level: verdict.Unit}},
		Waivers: []feature.Waiver{{Criterion: "AC-002", Approver: "Owner", Reason: "Later", Scope: "M2"}},
	}
}

func commitFeature(t *testing.T, repo string, f feature.Feature, message string) {
	t.Helper()
	write(t, filepath.Join(repo, "specs", f.ID, "feature.json"), string(feature.RenderJSON(f)))
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-q", "--allow-empty", "-m", message)
}

// baseRepo commits onMain to main, then commits onBranch to a feature branch
// cut from it and checks the branch out, with a clean tree. The JUnit report
// lives outside the repository.
func baseRepo(t *testing.T, onMain, onBranch feature.Feature) (repo, report string) {
	t.Helper()
	requireGit(t)
	dir := t.TempDir()
	repo = filepath.Join(dir, "repo")
	write(t, filepath.Join(repo, "README.md"), "demo\n")
	gitT(t, repo, "init", "-q")
	commitFeature(t, repo, onMain, "main")
	gitT(t, repo, "branch", "-M", "main")
	gitT(t, repo, "switch", "-q", "-c", "feature")
	commitFeature(t, repo, onBranch, "branch")
	report = filepath.Join(dir, "junit.xml")
	write(t, report, demoReport)
	record(t, repo, report)
	return repo, report
}

func clone(f feature.Feature) feature.Feature {
	f.Criteria = append([]feature.Criterion(nil), f.Criteria...)
	f.Links = append([]feature.Link(nil), f.Links...)
	f.Waivers = append([]feature.Waiver(nil), f.Waivers...)
	return f
}

func runBase(t *testing.T, repo, report string) Report {
	t.Helper()
	return run(t, Options{Repo: repo, JUnit: []string{report}, Base: "main"})
}

// The exit-code precedence table: 2 > 1 > 3 > 0 (ADR-014).
func TestBaseExitCodes(t *testing.T) {
	tests := []struct {
		name     string
		main     func(f *feature.Feature)
		branch   func(f *feature.Feature)
		exit     int
		statuses map[string]string
		changes  []string
	}{
		{name: "no changes and all satisfied exits 0",
			branch:   func(*feature.Feature) {},
			exit:     ExitSatisfied,
			statuses: map[string]string{"010-demo:AC-001": "verified/", "010-demo:AC-002": "waived/"}},
		{name: "rewording a criterion is not a change",
			branch: func(f *feature.Feature) { f.Criteria[0].Text = "First, reworded." },
			exit:   ExitSatisfied},
		{name: "a passing proposed link is link-unaccepted and exits 3",
			main: func(f *feature.Feature) { f.Waivers = nil },
			branch: func(f *feature.Feature) {
				f.Waivers = nil
				f.Links = append(f.Links, feature.Link{Criterion: "AC-002", Check: alsoPasses, Level: verdict.Unit})
			},
			exit:     ExitAcceptanceChanges,
			statuses: map[string]string{"010-demo:AC-001": "verified/", "010-demo:AC-002": "pending/link-unaccepted"},
			changes:  []string{"added link 010-demo:AC-002"}},
		{name: "a failing proposed link leaves work for the agent and exits 1",
			main: func(f *feature.Feature) { f.Waivers = nil },
			branch: func(f *feature.Feature) {
				f.Waivers = nil
				f.Links = append(f.Links, feature.Link{Criterion: "AC-002", Check: fails, Level: verdict.Unit})
			},
			exit:     ExitUnsatisfied,
			statuses: map[string]string{"010-demo:AC-002": "pending/link-unaccepted"},
			changes:  []string{"added link 010-demo:AC-002"}},
		{name: "a proposed waiver exits 3 and does not count yet",
			main: func(f *feature.Feature) { f.Waivers = nil },
			branch: func(f *feature.Feature) {
				f.Waivers = []feature.Waiver{{Criterion: "AC-002", Approver: "Owner", Reason: "Later", Scope: "M2"}}
			},
			exit:     ExitAcceptanceChanges,
			statuses: map[string]string{"010-demo:AC-002": "unlinked/no-link"},
			changes:  []string{"added waiver 010-demo:AC-002"}},
		{name: "an agent rewriting a waiver's approver exits 3 and loses the waiver",
			branch:   func(f *feature.Feature) { f.Waivers[0].Approver = "Agent" },
			exit:     ExitAcceptanceChanges,
			statuses: map[string]string{"010-demo:AC-002": "unlinked/no-link"},
			changes:  []string{"changed waiver 010-demo:AC-002"}},
		{name: "lowering a level to pass an accepted link exits 3 (ADR-027)",
			main: func(f *feature.Feature) {
				f.Waivers = nil
				f.Criteria[1].Level = verdict.Integration
				f.Links = append(f.Links, feature.Link{Criterion: "AC-002", Check: alsoPasses, Level: verdict.Unit})
			},
			branch:   func(f *feature.Feature) { f.Criteria[1].Level = verdict.Unit },
			exit:     ExitAcceptanceChanges,
			statuses: map[string]string{"010-demo:AC-002": "verified/"},
			changes:  []string{"changed criterion 010-demo:AC-002"}},
		{name: "deleting an unsatisfied criterion exits 3 (ADR-027)",
			main: func(f *feature.Feature) { f.Waivers = nil },
			branch: func(f *feature.Feature) {
				f.Waivers = nil
				f.Criteria = f.Criteria[:1]
			},
			exit:    ExitAcceptanceChanges,
			changes: []string{"removed criterion 010-demo:AC-002"}},
		{name: "unsatisfied work outranks acceptance changes and exits 1",
			main: func(f *feature.Feature) { f.Waivers = nil },
			branch: func(f *feature.Feature) {
				f.Waivers = nil
				f.Links = append(f.Links, feature.Link{Criterion: "AC-001", Check: alsoPasses, Level: verdict.Unit})
			},
			exit:     ExitUnsatisfied,
			statuses: map[string]string{"010-demo:AC-001": "verified/", "010-demo:AC-002": "unlinked/no-link"},
			changes:  []string{"added link 010-demo:AC-001"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			onMain := demoMain()
			if tt.main != nil {
				tt.main(&onMain)
			}
			onBranch := clone(onMain)
			tt.branch(&onBranch)
			repo, report := baseRepo(t, onMain, onBranch)
			r := runBase(t, repo, report)
			if got := r.ExitCode(); got != tt.exit {
				t.Errorf("exit %d, want %d; statuses %v; changes %+v", got, tt.exit, statuses(r), r.Changes)
			}
			got := statuses(r)
			for key, want := range tt.statuses {
				if got[key] != want {
					t.Errorf("%s = %s, want %s", key, got[key], want)
				}
			}
			var changes []string
			for _, c := range r.Changes {
				changes = append(changes, string(c.Kind)+" "+string(c.Item)+" "+c.Key())
			}
			if !reflect.DeepEqual(changes, tt.changes) {
				t.Errorf("changes = %v, want %v", changes, tt.changes)
			}
		})
	}
}

func TestExitCodePrecedence(t *testing.T) {
	ok := []verdict.CriterionStatus{{Status: verdict.Verified}}
	pending := []verdict.CriterionStatus{{Status: verdict.Pending, Reason: verdict.LinkUnaccepted}}
	change := []acceptance.Change{{Kind: acceptance.Added}}
	tests := []struct {
		name string
		r    Report
		want int
	}{
		{"satisfied", Report{Criteria: ok, IfAccepted: ok}, ExitSatisfied},
		{"changes only", Report{Criteria: ok, IfAccepted: ok, Changes: change}, ExitAcceptanceChanges},
		{"satisfied only if accepted", Report{Criteria: pending, IfAccepted: ok, Changes: change}, ExitAcceptanceChanges},
		{"unsatisfied with changes", Report{Criteria: pending, IfAccepted: pending, Changes: change}, ExitUnsatisfied},
		{"unsatisfied without changes", Report{Criteria: pending, IfAccepted: pending}, ExitUnsatisfied},
		{"never 0 while a criterion is unsatisfied", Report{Criteria: pending, IfAccepted: ok}, ExitUnsatisfied},
	}
	for _, tt := range tests {
		if got := tt.r.ExitCode(); got != tt.want {
			t.Errorf("%s: exit %d, want %d", tt.name, got, tt.want)
		}
	}
}

func proposedLinkRepo(t *testing.T) (repo, report string) {
	t.Helper()
	onMain := demoMain()
	onMain.Waivers = nil
	onBranch := clone(onMain)
	onBranch.Links = append(onBranch.Links, feature.Link{Criterion: "AC-002", Check: alsoPasses, Level: verdict.Unit})
	return baseRepo(t, onMain, onBranch)
}

func TestBaseTextOutput(t *testing.T) {
	repo, report := proposedLinkRepo(t)
	r := runBase(t, repo, report)
	text := string(r.Text())
	for _, want := range []string{
		"Acceptance checked against main (merge base " + r.Base.Commit[:12] + ")",
		"010-demo:AC-002  pending    unit            link-unaccepted  demo::also_passes",
		"Acceptance changes for human review (1):\n  added    link       010-demo:AC-002  demo::also_passes\n",
		"Exit 3: every criterion would be verified or waived once the acceptance changes above are accepted",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("text lacks %q:\n%s", want, text)
		}
	}
}

func TestBaseTextWithoutChangesSaysSo(t *testing.T) {
	repo, report := baseRepo(t, demoMain(), demoMain())
	if text := string(runBase(t, repo, report).Text()); !strings.Contains(text, "No acceptance changes against the base.\nExit 0") {
		t.Errorf("text:\n%s", text)
	}
}

func TestTextWithoutBaseSaysAcceptanceWasNotChecked(t *testing.T) {
	repo, report := proposedLinkRepo(t)
	r := run(t, Options{Repo: repo, JUnit: []string{report}})
	text := string(r.Text())
	if !strings.Contains(text, "Acceptance not checked: every link and waiver counts.") || strings.Contains(text, "Acceptance changes") {
		t.Errorf("text:\n%s", text)
	}
	if r.ExitCode() != ExitSatisfied {
		t.Errorf("without --base the branch's own link counts; exit %d", r.ExitCode())
	}
}

func TestBaseJSON(t *testing.T) {
	repo, report := proposedLinkRepo(t)
	r := runBase(t, repo, report)
	var doc struct {
		Acceptance struct {
			Base struct {
				Commit string `json:"commit"`
				Ref    string `json:"ref"`
			} `json:"base"`
			Changes             []map[string]any `json:"changes"`
			Checked             bool             `json:"checked"`
			SatisfiedIfAccepted bool             `json:"satisfied_if_accepted"`
		} `json:"acceptance"`
		ExitCode int `json:"exit_code"`
	}
	out := r.JSON()
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	a := doc.Acceptance
	if !a.Checked || !a.SatisfiedIfAccepted || a.Base.Ref != "main" || a.Base.Commit != r.Base.Commit || doc.ExitCode != 3 {
		t.Errorf("acceptance = %+v, exit %d", a, doc.ExitCode)
	}
	want := []map[string]any{{
		"check": alsoPasses, "criterion": "AC-002", "feature": "010-demo", "fields": []any{},
		"item": "link", "key": "010-demo:AC-002", "kind": "added",
	}}
	if !reflect.DeepEqual(a.Changes, want) {
		t.Errorf("changes = %v, want %v", a.Changes, want)
	}
	if !bytes.Contains(out, []byte(`"reason": "link-unaccepted"`)) {
		t.Error("JSON lacks the link-unaccepted reason")
	}
}

func TestBaseJSONNamesNoCheckForCriterionChanges(t *testing.T) {
	onMain := demoMain()
	onBranch := clone(onMain)
	onBranch.Criteria[0].Level = verdict.Integration
	onBranch.Links[0].Level = verdict.Integration
	onBranch.Links[0].Dependencies = "Nothing simulated"
	repo, report := baseRepo(t, onMain, onBranch)
	out := string(runBase(t, repo, report).JSON())
	if !strings.Contains(out, `"check": null,
        "criterion": "AC-001",
        "feature": "010-demo",
        "fields": [
          "level"
        ],
        "item": "criterion"`) {
		t.Errorf("JSON:\n%s", out)
	}
}

func TestTwoRunsWithBaseAreByteIdentical(t *testing.T) {
	repo, report := proposedLinkRepo(t)
	before := snapshot(t, repo)
	first, second := runBase(t, repo, report), runBase(t, repo, report)
	if !bytes.Equal(first.JSON(), second.JSON()) || !bytes.Equal(first.Text(), second.Text()) {
		t.Error("two runs with --base differ")
	}
	if after := snapshot(t, repo); !reflect.DeepEqual(before, after) {
		t.Error("the repository changed during a run with --base")
	}
}

func TestMissingBaseIsAnError(t *testing.T) {
	repo, report := baseRepo(t, demoMain(), demoMain())
	_, err := Run(Options{Repo: repo, JUnit: []string{report}, Base: "origin/main"})
	wantGitError(t, err, "fetch it first")
}

// Only a run marked CI is labelled as the CI verdict; every other run is
// advisory (ADR-020).
func TestCIRunIsNotAdvisory(t *testing.T) {
	repo, report := baseRepo(t, demoMain(), demoMain())
	advisory := run(t, Options{Repo: repo, JUnit: []string{report}})
	ci := run(t, Options{Repo: repo, JUnit: []string{report}, CI: true})
	if !bytes.Contains(advisory.JSON(), []byte(`"advisory": true`)) || !bytes.Contains(advisory.Text(), []byte("(advisory: local runs never satisfy the merge gate)")) {
		t.Error("a local run is not labelled advisory")
	}
	if !bytes.Contains(ci.JSON(), []byte(`"advisory": false`)) || !bytes.Contains(ci.Text(), []byte("(CI verdict for this commit)")) {
		t.Error("a CI run is labelled advisory")
	}
}
