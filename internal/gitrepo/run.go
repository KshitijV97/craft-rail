// Package gitrepo runs git read-only and reads what a commit holds.
//
// Every git command runs with a cleaned environment: no inherited GIT_*
// variables, no global or system configuration, and no optional locks, so
// neither a hook's GIT_DIR nor a user's aliases can change what CraftRail
// reads, and reading never writes to the repository.
package gitrepo

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Error is a git read that failed. Its message says why in terms a user can
// act on, keeping git's own message where there is one. Callers report it as
// invalid input or configuration (exit code 2).
type Error struct{ Msg string }

func (e *Error) Error() string { return e.Msg }

// Errorf returns an *Error with a formatted message.
func Errorf(format string, args ...any) *Error {
	return &Error{fmt.Sprintf(format, args...)}
}

// Result is the outcome of one git command.
type Result struct {
	Stdout, Stderr []byte
	Code           int
}

// Fail returns an *Error saying what failed, with git's own message when it
// printed one.
func Fail(what string, r Result) *Error {
	if detail := strings.TrimSpace(string(r.Stderr)); detail != "" {
		return Errorf("%s: %s", what, detail)
	}
	return Errorf("%s", what)
}

// CleanEnv is the environment git runs with: the process environment without
// any GIT_* variable, with global and system configuration ignored, optional
// locks off so a read never refreshes the index, no terminal prompts, and the
// C locale so messages are stable.
func CleanEnv() []string {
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

// Run runs git with env in repo. A non-zero exit is not an error: the caller
// reads Code. It returns an *Error when repo is not a directory or not a git
// repository, or when git cannot be run.
func Run(env []string, repo string, args ...string) (Result, error) {
	if info, err := os.Stat(repo); err != nil || !info.IsDir() {
		return Result{}, Errorf("not a git repository: %s is not a directory", repo)
	}
	bin, err := exec.LookPath("git")
	if err != nil {
		return Result{}, Errorf("git is not installed or is not on PATH")
	}
	cmd := exec.Command(bin, append([]string{"-C", repo}, args...)...)
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return Result{}, Errorf("cannot run git: %v", err)
	}
	r := Result{Stdout: stdout.Bytes(), Stderr: stderr.Bytes(), Code: cmd.ProcessState.ExitCode()}
	if r.Code != 0 && bytes.Contains(r.Stderr, []byte("not a git repository")) {
		return r, Errorf("not a git repository: %s", repo)
	}
	return r, nil
}
