package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const helperEnv = "CRAFTRAIL_TEST_HELPER"

// TestMain lets the test binary stand in for a project's test command, so
// that the tests need no shell and run on every platform.
func TestMain(m *testing.M) {
	if os.Getenv(helperEnv) == "1" {
		os.Exit(helper(os.Args[1:]))
	}
	os.Exit(m.Run())
}

// helper carries out its arguments in order: write PATH TEXT, commit REPO,
// print TEXT, exit CODE.
func helper(args []string) int {
	for len(args) > 1 {
		var err error
		switch args[0] {
		case "write":
			err = os.WriteFile(args[1], []byte(args[2]), 0o644)
			args = args[1:]
		case "commit":
			err = exec.Command("git", "-C", args[1], "-c", "user.name=T", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "during").Run()
		case "print":
			fmt.Println(args[1])
		case "exit":
			code, _ := strconv.Atoi(args[1])
			return code
		default:
			err = fmt.Errorf("unknown step %q", args[0])
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "helper:", err)
			return 99
		}
		args = args[2:]
	}
	return 0
}

const (
	passing = `<testsuite><testcase classname="tests.checkout.GuestTests" name="test_card_payment_creates_order"/><testcase classname="tests.checkout.AddressTests" name="test_postcode | rejects"/></testsuite>`
	failing = `<testsuite><testcase classname="tests.checkout.GuestTests" name="test_card_payment_creates_order"><failure/></testcase><testcase classname="tests.checkout.AddressTests" name="test_postcode | rejects"/></testsuite>`
)

// unrecorded is statusRepo with a leftover, passing report nobody recorded.
func unrecorded(t *testing.T) (repo, report string) {
	t.Helper()
	repo, report = statusRepo(t)
	if err := os.WriteFile(report, []byte(passing), 0o644); err != nil {
		t.Fatal(err)
	}
	return repo, report
}

// craftrailRun runs "craftrail run" with the helper as the test command.
func craftrailRun(t *testing.T, repo, report string, steps ...string) (code int, stdout, stderr string) {
	t.Helper()
	t.Setenv(helperEnv, "1")
	var out, errOut bytes.Buffer
	args := append([]string{"run", "--repo", repo, "--junit", report, "--", os.Args[0]}, steps...)
	code = run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

// firstCriterion is AC-001's row in "craftrail status", and the exit code.
func firstCriterion(t *testing.T, repo, report string) (string, int) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run([]string{"status", "--repo", repo, "--junit", report}, &out, &errOut)
	for _, line := range strings.Split(out.String(), "\n") {
		if f := strings.Fields(line); len(f) > 3 && f[0] == "002-guest-checkout:AC-001" {
			return f[1] + "/" + f[3], code
		}
	}
	t.Fatalf("exit %d, no AC-001 in:\n%s%s", code, out.String(), errOut.String())
	return "", 0
}

// The case in issue 26: pass, break and commit without rerunning, rerun.
func TestRunCatchesALeftoverReport(t *testing.T) {
	repo, report := unrecorded(t)
	if got, code := firstCriterion(t, repo, report); got != "pending/stale" || code != 1 {
		t.Fatalf("never recorded: %s, exit %d", got, code)
	}
	code, stdout, stderr := craftrailRun(t, repo, report, "print", "1 passed", "write", report, passing)
	if code != 0 || strings.TrimSpace(stdout) != "1 passed" || !strings.Contains(stderr, "recorded 1 of 1 reports at ") {
		t.Fatalf("run: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if got, code := firstCriterion(t, repo, report); got != "verified/-" || code != 0 {
		t.Fatalf("after a recorded run: %s, exit %d", got, code)
	}
	gitC(t, repo, "commit", "-q", "--allow-empty", "-m", "break it")
	if got, code := firstCriterion(t, repo, report); got != "pending/stale" || code != 1 {
		t.Fatalf("leftover report: %s, exit %d", got, code)
	}
	if code, _, stderr := craftrailRun(t, repo, report, "write", report, failing, "exit", "5"); code != 5 || !strings.Contains(stderr, "recorded 1 of 1") {
		t.Fatalf("failing tests: exit %d, stderr %q", code, stderr)
	}
	if got, code := firstCriterion(t, repo, report); got != "failing/failed" || code != 1 {
		t.Fatalf("after failing tests: %s, exit %d", got, code)
	}
	if out, err := exec.Command("git", "-C", repo, "status", "--porcelain", "--ignored").Output(); err != nil || len(out) != 0 {
		t.Errorf("run left something in the tree: %q, %v", out, err)
	}
	if dirs, err := os.ReadDir(filepath.Join(repo, ".git", "craftrail", "runs")); err != nil || len(dirs) != 1 {
		t.Errorf("records of old commits remain: %v, %v", dirs, err)
	}
}

func TestRunThatRecordsNothing(t *testing.T) {
	tests := []struct {
		name       string
		dirty      bool
		steps      func(repo, report string) []string
		wantCode   int
		wantStderr string
	}{
		{"succeeds without a report", false, func(_, _ string) []string { return []string{"exit", "0"} }, 2, "did not write this report"},
		{"fails before writing a report", false, func(_, _ string) []string { return []string{"exit", "7"} }, 7, "did not write this report"},
		{"dirty tree", true, func(_, report string) []string { return []string{"write", report, passing} }, 0, "tracked files differed from HEAD"},
		{"command edits a tracked file", false, func(repo, report string) []string {
			return []string{"write", report, passing, "write", filepath.Join(repo, "tracked.txt"), "changed"}
		}, 0, "changed tracked files"},
		{"command moves HEAD", false, func(repo, report string) []string { return []string{"write", report, passing, "commit", repo} }, 0, "HEAD moved"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, report := unrecorded(t)
			tracked := filepath.Join(repo, "tracked.txt")
			if err := os.WriteFile(tracked, []byte("one"), 0o644); err != nil {
				t.Fatal(err)
			}
			gitC(t, repo, "add", "-A")
			gitC(t, repo, "commit", "-q", "-m", "tracked")
			if tt.dirty {
				if err := os.WriteFile(tracked, []byte("two"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			code, _, stderr := craftrailRun(t, repo, report, tt.steps(repo, report)...)
			if code != tt.wantCode || !strings.Contains(stderr, tt.wantStderr) || strings.Contains(stderr, "craftrail: recorded") {
				t.Errorf("exit %d (want %d), stderr %q", code, tt.wantCode, stderr)
			}
			// Even once the tree is clean, the report must not count.
			gitC(t, repo, "checkout", "-q", "--", "tracked.txt")
			if _, err := os.Stat(report); err != nil {
				return // the leftover is gone, so nothing can be misread
			}
			if got, _ := firstCriterion(t, repo, report); got != "pending/stale" {
				t.Errorf("status = %s, want pending/stale", got)
			}
		})
	}
}

// A refused run starts nothing and deletes nothing.
func TestRunRefusals(t *testing.T) {
	repo, report := unrecorded(t)
	t.Setenv(helperEnv, "1")
	marker := filepath.Join(t.TempDir(), "started")
	folder := t.TempDir()
	feature := filepath.Join(repo, "specs", "002-guest-checkout", "feature.yaml")
	gitConfig := filepath.Join(repo, ".git", "config")
	command := []string{"--", os.Args[0], "write", marker, "x"}
	with := func(flags ...string) []string { return append(append([]string{"run"}, flags...), command...) }
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStderr string
	}{
		{"help", []string{"run", "-h"}, exitOK, "Usage:"},
		{"no command", []string{"run", "--junit", report}, exitInvalidInput, "no test command"},
		{"no dashes", []string{"run", "--junit", report, "pytest"}, exitInvalidInput, "put the test command after --"},
		{"no report named", with("--repo", repo), exitInvalidInput, "with --junit"},
		{"unknown command", []string{"run", "--repo", repo, "--junit", report, "--", "craftrail-no-such-command"}, exitInvalidInput, "cannot start the command"},
		{"tracked file", with("--repo", repo, "--junit", report, "--junit", feature), exitInvalidInput, "tracked by git"},
		{"file in the git directory", with("--repo", repo, "--junit", report, "--junit", gitConfig), exitInvalidInput, "inside a git directory"},
		{"folder", with("--repo", repo, "--junit", report, "--junit", folder), exitInvalidInput, "not a regular file"},
		{"not a repository", with("--repo", filepath.Join(folder, "missing"), "--junit", report), exitInvalidInput, "not a git repository"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, &stdout, &stderr); code != tt.wantCode || !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("exit %d (want %d), stderr %q", code, tt.wantCode, stderr.String())
			}
			for _, path := range []string{report, feature, gitConfig, folder} {
				if _, err := os.Stat(path); err != nil {
					t.Errorf("deleted %s", path)
				}
			}
			if _, err := os.Stat(marker); err == nil {
				t.Error("the command was started")
			}
		})
	}
}

// Records belong to one worktree, and a linked worktree has its own.
func TestRunInALinkedWorktree(t *testing.T) {
	repo, report := unrecorded(t)
	linked := filepath.Join(t.TempDir(), "linked")
	gitC(t, repo, "worktree", "add", "-q", "--detach", linked)
	if code, _, stderr := craftrailRun(t, linked, report, "write", report, passing); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if got, _ := firstCriterion(t, linked, report); got != "verified/-" {
		t.Errorf("linked worktree: %s", got)
	}
	if got, _ := firstCriterion(t, repo, report); got != "pending/stale" {
		t.Errorf("main worktree: %s", got)
	}
}
