package gitrepo

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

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
	cmd.Env = CleanEnv()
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

// repoWith commits files (path -> content) to a new repository and returns
// it and the commit.
func repoWith(t *testing.T, files map[string]string) (string, string) {
	t.Helper()
	requireGit(t)
	repo := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	gitT(t, repo, "init", "-q")
	for path, text := range files {
		write(t, filepath.Join(repo, filepath.FromSlash(path)), text)
	}
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-q", "-m", "init")
	return repo, gitT(t, repo, "rev-parse", "HEAD")
}

func wantError(t *testing.T, err error, fragment string) {
	t.Helper()
	var ge *Error
	if !errors.As(err, &ge) || !strings.Contains(err.Error(), fragment) {
		t.Fatalf("err = %v, want an Error containing %q", err, fragment)
	}
}

func keepAll(string) bool { return true }

func TestFilesReadsOnlyKeptFilesUnderDir(t *testing.T) {
	repo, commit := repoWith(t, map[string]string{
		"specs/001-a/feature.json":   "{}",
		"specs/001-a/notes.txt":      "ignored",
		"specs/001-a/deep/spec.md":   "deep",
		"specs/name with space/x.md": "spaced",
		"other/feature.json":         "outside",
	})
	keep := func(name string) bool { return strings.HasSuffix(name, ".json") || strings.HasSuffix(name, ".md") }
	got, err := Files(repo, commit, "specs", keep, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]byte{
		"specs/001-a/feature.json":   []byte("{}"),
		"specs/001-a/deep/spec.md":   []byte("deep"),
		"specs/name with space/x.md": []byte("spaced"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Files = %q, want %q", got, want)
	}
}

func TestFilesOfAMissingDirIsEmpty(t *testing.T) {
	repo, commit := repoWith(t, map[string]string{"a.txt": "a"})
	got, err := Files(repo, commit, "specs", keepAll, 1<<20)
	if err != nil || len(got) != 0 {
		t.Fatalf("Files = %v, %v; want empty", got, err)
	}
}

func TestFilesRejectsAnOversizedFile(t *testing.T) {
	repo, commit := repoWith(t, map[string]string{"specs/001-a/feature.json": "0123456789"})
	_, err := Files(repo, commit, "specs", keepAll, 9)
	wantError(t, err, "specs/001-a/feature.json is larger than 9 bytes")
	if got, err := Files(repo, commit, "specs", keepAll, 10); err != nil || len(got) != 1 {
		t.Fatalf("at the cap: %v, %v", got, err)
	}
}

func TestFilesOfAnUnknownCommitIsAnError(t *testing.T) {
	repo, _ := repoWith(t, map[string]string{"a.txt": "a"})
	_, err := Files(repo, strings.Repeat("0", 40), "specs", keepAll, 1<<20)
	wantError(t, err, "cannot list specs")
}

func TestCommit(t *testing.T) {
	repo, commit := repoWith(t, map[string]string{"a.txt": "a"})
	gitT(t, repo, "tag", "v1")
	for _, rev := range []string{"HEAD", "v1", commit, commit[:10]} {
		if got, err := Commit(repo, rev); err != nil || got != commit {
			t.Errorf("Commit(%q) = %q, %v; want %q", rev, got, err, commit)
		}
	}
	_, err := Commit(repo, "")
	wantError(t, err, "invalid revision")
	_, err = Commit(repo, "nope")
	wantError(t, err, `no commit named "nope"`)
}

func TestCommitOfATreeIsAnError(t *testing.T) {
	repo, _ := repoWith(t, map[string]string{"a.txt": "a"})
	tree := gitT(t, repo, "rev-parse", "HEAD^{tree}")
	if _, err := Commit(repo, tree); err == nil {
		t.Fatal("a tree resolved as a commit")
	}
}

func TestMergeBase(t *testing.T) {
	repo, first := repoWith(t, map[string]string{"a.txt": "a"})
	gitT(t, repo, "switch", "-q", "-c", "side")
	write(t, filepath.Join(repo, "b.txt"), "b")
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-q", "-m", "side")
	side := gitT(t, repo, "rev-parse", "HEAD")
	if got, err := MergeBase(repo, first, side); err != nil || got != first {
		t.Errorf("MergeBase = %q, %v; want %q", got, err, first)
	}
	_, err := MergeBase(repo, "nope", side)
	wantError(t, err, "cannot find the merge base of nope")
}

func TestReadsIgnoreInheritedGitVariables(t *testing.T) {
	repo, commit := repoWith(t, map[string]string{"a.txt": "a"})
	t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), "elsewhere"))
	if got, err := Commit(repo, "HEAD"); err != nil || got != commit {
		t.Fatalf("Commit with GIT_DIR set = %q, %v", got, err)
	}
}

func TestRunErrors(t *testing.T) {
	_, err := Run(CleanEnv(), filepath.Join(t.TempDir(), "missing"), "status")
	wantError(t, err, "is not a directory")
	requireGit(t)
	dir := t.TempDir()
	old := env
	t.Cleanup(func() { env = old })
	env = func() []string { return append(CleanEnv(), "GIT_CEILING_DIRECTORIES="+filepath.Dir(dir)) }
	_, err = Commit(dir, "HEAD")
	wantError(t, err, "not a git repository")
}

func TestFail(t *testing.T) {
	if got := Fail("x failed", Result{Stderr: []byte(" boom \n")}).Error(); got != "x failed: boom" {
		t.Errorf("with stderr: %q", got)
	}
	if got := Fail("x failed", Result{}).Error(); got != "x failed" {
		t.Errorf("without stderr: %q", got)
	}
}

func TestShort(t *testing.T) {
	if Short("0123456789abcdef") != "0123456789ab" || Short("abc") != "abc" {
		t.Error("Short")
	}
}
