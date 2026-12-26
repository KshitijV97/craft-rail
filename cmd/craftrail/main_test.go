package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KshitijV97/craft-rail/internal/evidence"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{"version flag", []string{"--version"}, exitOK, "craftrail ", ""},
		{"version command", []string{"version"}, exitOK, "craftrail ", ""},
		{"help flag", []string{"--help"}, exitOK, "Usage:", ""},
		{"short help flag", []string{"-h"}, exitOK, "Usage:", ""},
		{"no arguments", nil, exitInvalidInput, "", "Usage:"},
		{"unknown command", []string{"frobnicate"}, exitInvalidInput, "", `unknown command "frobnicate"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if !strings.Contains(stdout.String(), tt.wantStdout) {
				t.Errorf("stdout = %q, want it to contain %q", stdout.String(), tt.wantStdout)
			}
			if tt.wantStdout == "" && stdout.Len() != 0 {
				t.Errorf("stdout = %q, want empty", stdout.String())
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantStderr)
			}
			if tt.wantStderr == "" && stderr.Len() != 0 {
				t.Errorf("stderr = %q, want empty", stderr.String())
			}
		})
	}
}

// guide and schema print the repository's own files, byte for byte.
func TestEmbeddedDocuments(t *testing.T) {
	for name, path := range map[string]string{"guide": "docs/guide.md", "schema": "schema/feature.schema.json"} {
		want, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		if code := run([]string{name}, &stdout, &stderr); code != exitOK || stderr.Len() != 0 || !bytes.Equal(stdout.Bytes(), want) {
			t.Errorf("%s: exit %d, stderr %q, identical to %s: %v", name, code, stderr.String(), path, bytes.Equal(stdout.Bytes(), want))
		}
		stdout.Reset()
		if code := run([]string{name, "extra"}, &stdout, &stderr); code != exitInvalidInput || stdout.Len() != 0 {
			t.Errorf("%s with an argument: exit %d, stdout %q", name, code, stdout.String())
		}
		stderr.Reset()
		if code := run([]string{name, "-h"}, &stdout, &stderr); code != exitOK || !strings.Contains(stderr.String(), "Usage:") {
			t.Errorf("%s -h: exit %d, stderr %q", name, code, stderr.String())
		}
	}
}

func TestResolveVersionPrefersStampedVersion(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })

	version = "v1.2.3"
	if got := resolveVersion(); got != "v1.2.3" {
		t.Errorf("resolveVersion() = %q, want %q", got, "v1.2.3")
	}
}

func TestResolveVersionFallsBackWhenUnstamped(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })

	version = ""
	if got := resolveVersion(); got == "" {
		t.Error("resolveVersion() returned an empty string")
	}
}

func TestConvert(t *testing.T) {
	fixtures := filepath.Join("..", "..", "internal", "featuredir", "testdata", "equivalent")
	md := filepath.Join(fixtures, "markdown", "002-guest-checkout")
	yamlDir := filepath.Join(fixtures, "yaml", "002-guest-checkout")

	t.Run("markdown to json on stdout", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if code := run([]string{"convert", "--to", "json", md}, &stdout, &stderr); code != exitOK {
			t.Fatalf("exit %d: %s", code, stderr.String())
		}
		if !strings.HasPrefix(stdout.String(), "{\n  \"schemaVersion\": \"craftrail.feature/1\",") {
			t.Errorf("stdout = %q", stdout.String())
		}
	})

	t.Run("yaml to markdown in a folder, deterministic", func(t *testing.T) {
		var outputs []string
		for i := 0; i < 2; i++ {
			out := filepath.Join(t.TempDir(), "002-guest-checkout")
			var stdout, stderr bytes.Buffer
			if code := run([]string{"convert", "--to=markdown", "--out", out, yamlDir}, &stdout, &stderr); code != exitOK {
				t.Fatalf("exit %d: %s", code, stderr.String())
			}
			spec, err := os.ReadFile(filepath.Join(out, "spec.md"))
			if err != nil {
				t.Fatal(err)
			}
			ver, err := os.ReadFile(filepath.Join(out, "verification.md"))
			if err != nil {
				t.Fatal(err)
			}
			outputs = append(outputs, string(spec)+string(ver))
			if !strings.Contains(stdout.String(), "wrote ") {
				t.Errorf("stdout = %q", stdout.String())
			}
		}
		if outputs[0] != outputs[1] {
			t.Error("two conversions differ")
		}
	})

	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStderr string
	}{
		{"help", []string{"convert", "-h"}, exitOK, "Usage:"},
		{"no form", []string{"convert", md}, exitInvalidInput, "Usage:"},
		{"no folder", []string{"convert", "--to", "yaml"}, exitInvalidInput, "Usage:"},
		{"unknown form", []string{"convert", "--to", "toml", md}, exitInvalidInput, `unknown form "toml"`},
		{"markdown needs out", []string{"convert", "--to", "markdown", yamlDir}, exitInvalidInput, "give a folder with --out"},
		{"no feature", []string{"convert", "--to", "yaml", t.TempDir()}, exitInvalidInput, "no feature file"},
		{"refuses to overwrite", []string{"convert", "--to", "json", "--out", md, yamlDir}, exitInvalidInput, "already exists"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, &stdout, &stderr); code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}

	t.Run("input error names file and line", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "005-broken")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		doc := "schemaVersion: craftrail.feature/1\nfeature: {id: 005-broken, title: T}\ncriteria:\n  - {id: AC-001, level: e2e, text: x}\n"
		if err := os.WriteFile(filepath.Join(dir, "feature.yaml"), []byte(doc), 0o644); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		if code := run([]string{"convert", "--to", "json", dir}, &stdout, &stderr); code != exitInvalidInput {
			t.Fatalf("exit %d", code)
		}
		want := "craftrail: " + filepath.Join(dir, "feature.yaml") + `:4: unknown level "e2e"`
		if !strings.HasPrefix(stderr.String(), want) {
			t.Errorf("stderr = %q, want prefix %q", stderr.String(), want)
		}
	})
}

// statusRepo makes a git repository with the guest-checkout feature in YAML
// and returns it with a JUnit report kept outside it.
func statusRepo(t *testing.T) (string, string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	base := t.TempDir()
	repo := filepath.Join(base, "repo")
	src := filepath.Join("..", "..", "internal", "featuredir", "testdata", "equivalent", "yaml", "002-guest-checkout", "feature.yaml")
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(repo, "specs", "002-guest-checkout", "feature.yaml")
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=T", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "init"}} {
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	report := filepath.Join(base, "junit.xml")
	if err := os.WriteFile(report, []byte(`<testsuite><testcase classname="tests.checkout.GuestTests" name="test_card_payment_creates_order"/></testsuite>`), 0o644); err != nil {
		t.Fatal(err)
	}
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
	head, err := evidence.Head(repo)
	if err != nil {
		t.Fatal(err)
	}
	if err := evidence.Record(repo, head, []string{evidence.Hash(data)}); err != nil {
		t.Fatal(err)
	}
}

func TestStatus(t *testing.T) {
	repo, report := statusRepo(t)

	t.Run("json on stdout, exit 1", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"status", "--repo", repo, "--junit", report, "--format", "json"}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("exit %d, stderr %s", code, stderr.String())
		}
		var doc struct {
			Schema   string `json:"schema"`
			ExitCode int    `json:"exit_code"`
		}
		if err := json.Unmarshal(stdout.Bytes(), &doc); err != nil {
			t.Fatalf("stdout is not JSON: %v\n%s", err, stdout.String())
		}
		if doc.Schema != "craftrail.status/2" || doc.ExitCode != 1 {
			t.Errorf("doc = %+v", doc)
		}
	})

	t.Run("text by default", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		run([]string{"status", "--repo", repo, "--junit", report}, &stdout, &stderr)
		if !strings.Contains(stdout.String(), "002-guest-checkout:AC-001  verified") {
			t.Errorf("stdout = %s", stdout.String())
		}
	})

	t.Run("warnings go to stderr only", func(t *testing.T) {
		if err := os.MkdirAll(filepath.Join(repo, "specs", "003-later"), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.RemoveAll(filepath.Join(repo, "specs", "003-later")) })
		var stdout, stderr bytes.Buffer
		run([]string{"status", "--repo", repo, "--format", "json"}, &stdout, &stderr)
		if !strings.Contains(stderr.String(), "craftrail: warning: not adopted, so not judged: 003-later") {
			t.Errorf("stderr = %q", stderr.String())
		}
		if !json.Valid(stdout.Bytes()) {
			t.Error("stdout is not valid JSON")
		}
	})

	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStderr string
	}{
		{"help", []string{"status", "-h"}, exitOK, "Usage:"},
		{"unknown format", []string{"status", "--repo", repo, "--format", "xml"}, exitInvalidInput, `unknown format "xml"`},
		{"stray argument", []string{"status", "--repo", repo, report}, exitInvalidInput, "give reports with --junit"},
		{"missing report", []string{"status", "--repo", repo, "--junit", filepath.Join(repo, "nope.xml")}, exitInvalidInput, "nope.xml: cannot read report"},
		{"not a repository", []string{"status", "--repo", filepath.Join(t.TempDir(), "missing")}, exitInvalidInput, "not a git repository"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, &stdout, &stderr); code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantStderr)
			}
			if tt.wantCode == exitInvalidInput && stdout.Len() != 0 {
				t.Errorf("stdout = %q, want nothing on invalid input", stdout.String())
			}
		})
	}
}

// gitC runs git in repo for test setup, with a fixed identity and no user
// configuration.
func gitC(t *testing.T, repo string, args ...string) {
	t.Helper()
	full := append([]string{"-C", repo, "-c", "user.name=T", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)
	cmd := exec.Command("git", full...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// TestStatusBase runs status --base end to end: 0 with nothing changed, 3
// when a branch rewrites a waiver, and 2 for a base that is not there.
func TestStatusBase(t *testing.T) {
	repo, report := statusRepo(t)
	full := `<testsuite>
<testcase classname="tests.checkout.GuestTests" name="test_card_payment_creates_order"/>
<testcase classname="tests.checkout.AddressTests" name="test_postcode | rejects"/>
</testsuite>`
	if err := os.WriteFile(report, []byte(full), 0o644); err != nil {
		t.Fatal(err)
	}
	record(t, repo, report)
	gitC(t, repo, "branch", "-M", "main")
	gitC(t, repo, "switch", "-q", "-c", "feature")

	status := func(base string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"status", "--repo", repo, "--junit", report, "--base", base}, &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}

	if code, out, errOut := status("main"); code != 0 || !strings.Contains(out, "No acceptance changes") {
		t.Fatalf("unchanged branch: exit %d\n%s%s", code, out, errOut)
	}

	path := filepath.Join(repo, "specs", "002-guest-checkout", "feature.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(data), "Project owner", "Coding agent", 1)
	if edited == string(data) {
		t.Fatal("fixture has no approver to rewrite")
	}
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	gitC(t, repo, "commit", "-q", "-am", "rewrite the waiver")
	record(t, repo, report)
	code, out, errOut := status("main")
	if code != 3 || !strings.Contains(out, "changed  waiver     002-guest-checkout:AC-003  (approver)") {
		t.Fatalf("rewritten waiver: exit %d\n%s%s", code, out, errOut)
	}

	if code, _, errOut := status("origin/main"); code != 2 || !strings.Contains(errOut, "fetch it first") {
		t.Fatalf("missing base: exit %d, stderr %s", code, errOut)
	}
}

func TestStatusCIFlagNeedsCI(t *testing.T) {
	repo, report := statusRepo(t)
	for _, tt := range []struct {
		env  string
		code int
	}{{"", 2}, {"1", 2}, {"true", 1}} {
		t.Setenv("CI", tt.env)
		var stdout, stderr bytes.Buffer
		code := run([]string{"status", "--repo", repo, "--junit", report, "--ci", "--format", "json"}, &stdout, &stderr)
		if code != tt.code {
			t.Errorf("CI=%q: exit %d, want %d; stderr %s", tt.env, code, tt.code, stderr.String())
		}
		if tt.code == 2 && !strings.Contains(stderr.String(), "--ci is for CI runs") {
			t.Errorf("CI=%q: stderr %s", tt.env, stderr.String())
		}
		if tt.code == 1 && !strings.Contains(stdout.String(), `"advisory": false`) {
			t.Errorf("CI=%q: output not labelled as the CI verdict", tt.env)
		}
	}
}
