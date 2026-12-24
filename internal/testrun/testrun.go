// Package testrun runs a project's own test command and records which commit
// its JUnit reports belong to (ADR-028). It is the only part of CraftRail
// that starts a command it was given; the verdict never does.
package testrun

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/KshitijV97/craft-rail/internal/evidence"
	"github.com/KshitijV97/craft-rail/internal/gitrepo"
)

// Options are the inputs of one run.
type Options struct {
	// Repo is the repository whose commit the run is tied to.
	Repo string
	// Reports are the JUnit reports the command writes, relative to the
	// working directory. They are deleted before the command starts.
	Reports []string
	// Command is the program and its arguments. No shell is involved.
	Command []string

	Stdin          io.Reader
	Stdout, Stderr io.Writer
}

// Result is the outcome of a run whose command was started.
type Result struct {
	// CommandCode is the command's own exit code, or 128 plus the signal
	// number if a signal ended it.
	CommandCode int
	// Recorded is how many reports were recorded, at Commit.
	Recorded int
	Commit   string
	// NotRecorded says why no report could be recorded; empty otherwise.
	NotRecorded string
	// Problem is a report that is missing or a record that could not be
	// written, or nil.
	Problem error
}

// Run deletes the reports, runs the command and records each report it wrote,
// provided no tracked file differed from HEAD and HEAD was the same commit
// both before and after. An error means the command was not started.
func Run(opts Options) (Result, error) {
	var r Result
	before, _, err := evidence.ObservedCommit(opts.Repo)
	if err != nil {
		return r, err
	}
	// Everything that can be refused is refused before anything is deleted.
	cmd := exec.Command(opts.Command[0], opts.Command[1:]...)
	if cmd.Err != nil {
		return r, fmt.Errorf("cannot start the command: %w", cmd.Err)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = opts.Stdin, opts.Stdout, opts.Stderr
	for _, path := range opts.Reports {
		if err := checkDeletable(path); err != nil {
			return r, err
		}
	}
	for _, path := range opts.Reports {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return r, fmt.Errorf("cannot delete the old report: %w", err)
		}
	}

	err = cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		if cmd.ProcessState == nil {
			return r, fmt.Errorf("cannot start the command: %w", err)
		}
		// The command ran, but its output could not be passed on.
		r.Problem = fmt.Errorf("cannot pass on the command's output: %w", err)
	}
	r.CommandCode = exitCode(cmd.ProcessState)

	var hashes []string
	for _, path := range opts.Reports {
		hash, err := hashReport(path)
		if err != nil {
			if r.Problem == nil {
				r.Problem = err
			}
			continue
		}
		hashes = append(hashes, hash)
	}

	after, head, err := evidence.ObservedCommit(opts.Repo)
	if err != nil {
		r.Problem = err
		return r, nil
	}
	switch {
	case before == "":
		r.NotRecorded = "tracked files differed from HEAD when the command started; commit or stash the changes and run it again"
	case after == "" && head == before:
		r.NotRecorded = "the command changed tracked files; commit or restore them and run it again"
	case after != before:
		r.NotRecorded = "HEAD moved while the command ran; run it again"
	case len(hashes) > 0:
		if err := evidence.Record(opts.Repo, before, hashes); err != nil {
			r.Problem = err
			return r, nil
		}
		r.Recorded, r.Commit = len(hashes), before
	}
	return r, nil
}

// checkDeletable refuses a report path that names anything but a regular file
// git neither tracks nor keeps for itself. A path where nothing exists is fine.
func checkDeletable(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("cannot read report: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s: not a regular file, so it will not be deleted; name the report file itself", path)
	}
	// Ask the repository the file is in, which need not be opts.Repo. icase
	// matters on file systems where Report.xml and report.xml are one file.
	dir, name := filepath.Split(path)
	if dir == "" {
		dir = "."
	}
	res, err := gitrepo.Run(gitrepo.CleanEnv(), dir, "rev-parse", "--is-inside-git-dir")
	if err != nil {
		if res.Code != 0 {
			return nil // not in any git repository, so not tracked
		}
		return err
	}
	if res.Code != 0 {
		return gitrepo.Fail("cannot tell whether "+path+" is tracked", res)
	}
	// Git does not list its own files as tracked.
	if strings.TrimSpace(string(res.Stdout)) != "false" {
		return fmt.Errorf("%s: inside a git directory, so it will not be deleted", path)
	}
	res, err = gitrepo.Run(gitrepo.CleanEnv(), dir, "ls-files", "-z", "--", ":(icase,literal)"+name)
	if err != nil {
		return err
	}
	if res.Code != 0 {
		return gitrepo.Fail("cannot tell whether "+path+" is tracked", res)
	}
	if len(res.Stdout) > 0 {
		return fmt.Errorf("%s: tracked by git, so it will not be deleted; write reports to an ignored path", path)
	}
	return nil
}

func hashReport(path string) (string, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("%s: the command did not write this report", path)
	}
	if err != nil {
		return "", fmt.Errorf("cannot read report: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s: not a regular file", path)
	}
	data, err := evidence.ReadFile(path)
	if err != nil {
		return "", err
	}
	return evidence.Hash(data), nil
}

func exitCode(state *os.ProcessState) int {
	if ws, ok := state.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return 128 + int(ws.Signal())
	}
	return state.ExitCode()
}
