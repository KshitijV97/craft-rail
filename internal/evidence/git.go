package evidence

import (
	"bytes"
	"strings"

	"github.com/KshitijV97/craft-rail/internal/gitrepo"
)

// GitError is a git read that failed (see gitrepo.Error). Callers report it
// as invalid input or configuration (exit code 2).
type GitError = gitrepo.Error

func gitErrorf(format string, args ...any) *GitError { return gitrepo.Errorf(format, args...) }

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

func cleanGitEnv() []string { return gitrepo.CleanEnv() }

func execGit(repo string, args ...string) (gitResult, error) {
	r, err := gitrepo.Run(gitEnv(), repo, args...)
	return gitResult{stdout: r.Stdout, stderr: r.Stderr, code: r.Code}, err
}

func gitFail(what string, r gitResult) *GitError {
	return gitrepo.Fail(what, gitrepo.Result{Stdout: r.stdout, Stderr: r.stderr, Code: r.code})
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
