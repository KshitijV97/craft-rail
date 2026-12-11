package evidence

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// GitError is a git read that failed. Its message says why in terms a user
// can act on, keeping git's own message where there is one. Callers report it
// as invalid input or configuration (exit code 2).
type GitError struct{ Msg string }

func (e *GitError) Error() string { return e.Msg }

func gitErrorf(format string, args ...any) *GitError {
	return &GitError{fmt.Sprintf(format, args...)}
}

// gitResult is the outcome of one git command.
type gitResult struct {
	stdout, stderr []byte
	code           int
}

// runGit runs git read-only in repo. A variable so tests can simulate
// failures git rarely produces on demand.
var runGit = execGit

// gitEnv is the environment git runs with. A variable so a test can add a
// ceiling directory.
var gitEnv = cleanGitEnv

// cleanGitEnv drops every inherited GIT_* variable and ignores global and
// system configuration, so neither a git hook's GIT_DIR nor a user's aliases
// can change what CraftRail reads. GIT_OPTIONAL_LOCKS=0 stops a read from
// refreshing the index, so reading never writes to the repository.
func cleanGitEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(kv), "GIT_") {
			env = append(env, kv)
		}
	}
	return append(env,
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_CONFIG_SYSTEM="+os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
		"LC_ALL=C",
	)
}

func execGit(repo string, args ...string) (gitResult, error) {
	if info, err := os.Stat(repo); err != nil || !info.IsDir() {
		return gitResult{}, gitErrorf("not a git repository: %s is not a directory", repo)
	}
	bin, err := exec.LookPath("git")
	if err != nil {
		return gitResult{}, gitErrorf("git is not installed or is not on PATH")
	}
	cmd := exec.Command(bin, append([]string{"-C", repo}, args...)...)
	cmd.Env = gitEnv()
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return gitResult{}, gitErrorf("cannot run git: %v", err)
	}
	r := gitResult{stdout: stdout.Bytes(), stderr: stderr.Bytes(), code: cmd.ProcessState.ExitCode()}
	if r.code != 0 && bytes.Contains(r.stderr, []byte("not a git repository")) {
		return r, gitErrorf("not a git repository: %s", repo)
	}
	return r, nil
}

func gitFail(what string, r gitResult) *GitError {
	if detail := strings.TrimSpace(string(r.stderr)); detail != "" {
		return gitErrorf("%s: %s", what, detail)
	}
	return gitErrorf("%s", what)
}

// Head returns the full SHA of the commit HEAD names in repo.
func Head(repo string) (string, error) {
	r, err := runGit(repo, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	if err != nil {
		return "", err
	}
	if sha := strings.TrimSpace(string(r.stdout)); r.code == 0 && sha != "" {
		return sha, nil
	}
	// A quiet failure means HEAD names no commit. Text on stderr means
	// something else went wrong, and git's own message is the useful one.
	if len(bytes.TrimSpace(r.stderr)) > 0 {
		return "", gitFail("cannot read HEAD in "+repo, r)
	}
	return "", gitErrorf("no commits yet in %s: HEAD does not name a commit", repo)
}

// IsDirty reports whether a tracked file differs from HEAD, staged or not.
// Untracked files do not count, and neither does a changed modification time
// alone.
func IsDirty(repo string) (bool, error) {
	if _, err := Head(repo); err != nil {
		return false, err
	}
	r, err := runGit(repo, "status", "--porcelain", "--untracked-files=no", "--ignore-submodules=none")
	if err != nil {
		return false, err
	}
	if r.code != 0 {
		return false, gitFail("git status failed", r)
	}
	return len(bytes.TrimSpace(r.stdout)) > 0, nil
}

// ObservedCommit is the commit to stamp on results produced from repo's
// working tree: HEAD when the tree matches it, and "" when a tracked file
// differs, because then the runs did not test any commit (ADR-004, ADR-008).
// It also returns HEAD, which the verdict judges freshness against.
func ObservedCommit(repo string) (commit, head string, err error) {
	head, err = Head(repo)
	if err != nil {
		return "", "", err
	}
	dirty, err := IsDirty(repo)
	if err != nil {
		return "", "", err
	}
	if dirty {
		return "", head, nil
	}
	return head, head, nil
}
