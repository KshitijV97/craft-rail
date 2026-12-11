package evidence

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/KshitijV97/craft-rail/internal/verdict"
)

// Ported from the archived repository's tests/test_status_git.py. The tests
// run against real temporary repositories built with the git binary.

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
}

// gitT runs git for test setup with a fixed identity and no user config.
func gitT(t *testing.T, repo string, args ...string) string {
	t.Helper()
	full := append([]string{"-C", repo, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)
	cmd := exec.Command("git", full...)
	cmd.Env = cleanGitEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func initRepo(t *testing.T, repo string) {
	t.Helper()
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	gitT(t, repo, "init", "-q")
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

func commitFile(t *testing.T, repo, name, text string) string {
	t.Helper()
	write(t, filepath.Join(repo, name), text)
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-q", "-m", "change")
	return gitT(t, repo, "rev-parse", "HEAD")
}

// newRepo returns a repository with one commit of a.txt and that commit.
func newRepo(t *testing.T) (string, string) {
	t.Helper()
	requireGit(t)
	repo := filepath.Join(t.TempDir(), "repo")
	initRepo(t, repo)
	return repo, commitFile(t, repo, "a.txt", "one\n")
}

func dirty(t *testing.T, repo string) bool {
	t.Helper()
	d, err := IsDirty(repo)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func wantGitError(t *testing.T, err error, fragment string) {
	t.Helper()
	var ge *GitError
	if !errors.As(err, &ge) || !strings.Contains(err.Error(), fragment) {
		t.Fatalf("err = %v, want a GitError containing %q", err, fragment)
	}
}

func TestHeadIsTheFullSHA(t *testing.T) {
	repo, _ := newRepo(t)
	second := commitFile(t, repo, "a.txt", "two\n")
	got, err := Head(repo)
	if err != nil || got != second || len(got) != 40 {
		t.Fatalf("Head = %q, %v; want %q", got, err, second)
	}
}

func TestHeadWithoutCommits(t *testing.T) {
	requireGit(t)
	empty := filepath.Join(t.TempDir(), "empty")
	initRepo(t, empty)
	_, err := Head(empty)
	wantGitError(t, err, "no commits")
	_, err = IsDirty(empty)
	wantGitError(t, err, "no commits")
}

func TestDirtyTree(t *testing.T) {
	tests := []struct {
		name   string
		change func(t *testing.T, repo string)
		want   bool
	}{
		{"clean tree", func(*testing.T, string) {}, false},
		{"unstaged change", func(t *testing.T, repo string) { write(t, filepath.Join(repo, "a.txt"), "edited\n") }, true},
		{"staged change", func(t *testing.T, repo string) {
			write(t, filepath.Join(repo, "a.txt"), "edited\n")
			gitT(t, repo, "add", "a.txt")
		}, true},
		{"staged new file", func(t *testing.T, repo string) {
			write(t, filepath.Join(repo, "b.txt"), "new\n")
			gitT(t, repo, "add", "b.txt")
		}, true},
		{"untracked file is ignored", func(t *testing.T, repo string) { write(t, filepath.Join(repo, "scratch.txt"), "x\n") }, false},
		{"touched but unchanged file is clean", func(t *testing.T, repo string) {
			old := time.Unix(1_000_000, 0)
			if err := os.Chtimes(filepath.Join(repo, "a.txt"), old, old); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"deleted tracked file", func(t *testing.T, repo string) {
			if err := os.Remove(filepath.Join(repo, "a.txt")); err != nil {
				t.Fatal(err)
			}
		}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, _ := newRepo(t)
			tt.change(t, repo)
			if got := dirty(t, repo); got != tt.want {
				t.Errorf("IsDirty = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNotARepository(t *testing.T) {
	requireGit(t)
	base := t.TempDir()
	plain := filepath.Join(base, "plain")
	if err := os.Mkdir(plain, 0o755); err != nil {
		t.Fatal(err)
	}
	// Stop git from finding a repository in a parent of the temp folder.
	old := gitEnv
	t.Cleanup(func() { gitEnv = old })
	gitEnv = func() []string { return append(cleanGitEnv(), "GIT_CEILING_DIRECTORIES="+base) }

	_, err := Head(plain)
	wantGitError(t, err, "not a git repository")
	_, err = Head(filepath.Join(base, "missing"))
	wantGitError(t, err, "not a git repository")
}

// A failure that is not an unborn HEAD keeps git's own message.
func TestOtherGitFailuresAreNotReportedAsNoCommits(t *testing.T) {
	old := runGit
	t.Cleanup(func() { runGit = old })
	runGit = func(string, ...string) (gitResult, error) {
		return gitResult{code: 128, stderr: []byte("fatal: detected dubious ownership in repository at '/x'\n")}, nil
	}
	for name, call := range map[string]func() error{
		"Head":    func() error { _, err := Head("repo"); return err },
		"IsDirty": func() error { _, err := IsDirty("repo"); return err },
	} {
		err := call()
		wantGitError(t, err, "dubious ownership")
		if strings.Contains(err.Error(), "no commits") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestGitStatusFailureIsSurfaced(t *testing.T) {
	old := runGit
	t.Cleanup(func() { runGit = old })
	runGit = func(_ string, args ...string) (gitResult, error) {
		if args[0] == "rev-parse" {
			return gitResult{stdout: []byte(strings.Repeat("a", 40) + "\n")}, nil
		}
		return gitResult{code: 128, stderr: []byte("fatal: boom\n")}, nil
	}
	_, err := IsDirty("repo")
	wantGitError(t, err, "git status failed: fatal: boom")
	if got := gitFail("what", gitResult{code: 1}).Error(); got != "what" {
		t.Errorf("gitFail without stderr = %q", got)
	}
}

// A damaged repository is reported as damaged, not as empty.
func TestCorruptHeadIsNotReportedAsNoCommits(t *testing.T) {
	requireGit(t)
	broken := filepath.Join(t.TempDir(), "broken")
	initRepo(t, broken)
	write(t, filepath.Join(broken, ".git", "HEAD"), "not a valid head\n")
	old := gitEnv
	t.Cleanup(func() { gitEnv = old })
	gitEnv = func() []string { return append(cleanGitEnv(), "GIT_CEILING_DIRECTORIES="+filepath.Dir(broken)) }
	_, err := Head(broken)
	if err == nil || strings.Contains(err.Error(), "no commits") {
		t.Fatalf("err = %v, want a damage error", err)
	}
}

func TestGitNotInstalled(t *testing.T) {
	repo := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	_, err := Head(repo)
	wantGitError(t, err, "git is not installed")
}

// The caller's git configuration and GIT_* variables cannot change results.
func TestGlobalConfigDoesNotChangeResults(t *testing.T) {
	repo, first := newRepo(t)
	config := filepath.Join(filepath.Dir(repo), "gitconfig")
	write(t, config, "[core]\n\tquotePath = true\n[alias]\n\trev-parse = status\n")
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	t.Setenv("GIT_DIR", filepath.Join(filepath.Dir(repo), "nope"))
	if got, err := Head(repo); err != nil || got != first {
		t.Fatalf("Head = %q, %v; want %q", got, err, first)
	}
}

func snapshot(t *testing.T, repo string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{"<status>": []byte(gitT(t, repo, "status", "--porcelain"))}
	err := filepath.Walk(repo, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(repo, path)
		if info.IsDir() || strings.HasPrefix(rel, ".git") {
			return nil
		}
		data, err := os.ReadFile(path)
		out[rel] = data
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	index, err := os.ReadFile(filepath.Join(repo, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	out["<index>"] = index
	return out
}

// Reading leaves the repository exactly as it was, index included.
func TestHelpersLeaveTheRepositoryUnchanged(t *testing.T) {
	repo, _ := newRepo(t)
	write(t, filepath.Join(repo, "a.txt"), "edited\n")
	write(t, filepath.Join(repo, "untracked.txt"), "u\n")
	old := time.Unix(1_000_000, 0)
	if err := os.Chtimes(filepath.Join(repo, "a.txt"), old, old); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, repo)
	if _, err := Head(repo); err != nil {
		t.Fatal(err)
	}
	dirty(t, repo)
	if _, _, err := ObservedCommit(repo); err != nil {
		t.Fatal(err)
	}
	after := snapshot(t, repo)
	if !reflect.DeepEqual(before, after) {
		for k := range before {
			if !bytes.Equal(before[k], after[k]) {
				t.Errorf("%s changed", k)
			}
		}
		t.Fatal("the repository changed")
	}
}

func TestObservedCommit(t *testing.T) {
	repo, first := newRepo(t)
	commit, head, err := ObservedCommit(repo)
	if err != nil || commit != first || head != first {
		t.Fatalf("clean: ObservedCommit = %q, %q, %v; want %q twice", commit, head, err, first)
	}
	write(t, filepath.Join(repo, "a.txt"), "edited\n")
	commit, head, err = ObservedCommit(repo)
	if err != nil || commit != "" || head != first {
		t.Fatalf("dirty: ObservedCommit = %q, %q, %v; want \"\" and %q", commit, head, err, first)
	}
}

// Results from a dirty tree are never fresh (M1 slice 3 exit criterion): the
// same passing report verifies a criterion from a clean tree and leaves it
// pending as stale from a dirty one.
func TestResultsFromADirtyTreeAreNeverFresh(t *testing.T) {
	repo, _ := newRepo(t)
	obs, err := ReadReport(fixture("properties_commit.xml")) // c::t passed, with commit claims
	if err != nil {
		t.Fatal(err)
	}
	criteria := []verdict.Criterion{{Feature: "001", ID: "AC-001", RequiredLevel: verdict.Unit}}
	links := []verdict.Link{{Criterion: "001:AC-001", Check: "c::t", Level: verdict.Unit}}
	judge := func() verdict.CriterionStatus {
		t.Helper()
		commit, head, err := ObservedCommit(repo)
		if err != nil {
			t.Fatal(err)
		}
		got, err := verdict.Compute(criteria, links, nil, Stamp(obs, commit), head)
		if err != nil {
			t.Fatal(err)
		}
		return got[0]
	}

	if got := judge(); got.Status != verdict.Verified {
		t.Fatalf("clean tree: %+v, want verified", got)
	}
	write(t, filepath.Join(repo, "a.txt"), "edited\n")
	if got := judge(); got.Status != verdict.Pending || got.Reason != verdict.Stale {
		t.Fatalf("dirty tree: %+v, want pending/stale", got)
	}
	gitT(t, repo, "add", "a.txt")
	if got := judge(); got.Status != verdict.Pending || got.Reason != verdict.Stale {
		t.Fatalf("staged change: %+v, want pending/stale", got)
	}
}
