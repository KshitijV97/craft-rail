// Command craftrail is a deterministic verification gate for AI coding agents.
//
// For each acceptance criterion at each commit it decides, from real evidence,
// whether the criterion is proven, and reports what is missing.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"slices"
	"strings"

	craftrail "github.com/KshitijV97/craft-rail"
	"github.com/KshitijV97/craft-rail/internal/featuredir"
	"github.com/KshitijV97/craft-rail/internal/gitrepo"
	"github.com/KshitijV97/craft-rail/internal/status"
	"github.com/KshitijV97/craft-rail/internal/testrun"
	"github.com/KshitijV97/craft-rail/schema"
)

// version is set at release time with -ldflags "-X main.version=vX.Y.Z".
var version = ""

// Exit codes follow ADR-013: 0 satisfied, 1 unsatisfied, 2 invalid input or
// configuration, 3 acceptance changes present.
const (
	exitOK           = 0
	exitInvalidInput = 2
)

const usage = `craftrail: deterministic verification gate for AI coding agents

Usage:
  craftrail <command> [arguments]

Commands:
  status      Compute every acceptance criterion's status at HEAD
  run         Run your test command and record the commit its reports belong to
  convert     Write a feature folder in another form (markdown, yaml, json)
  guide       Print the guide for coding agents, for this version
  schema      Print the JSON Schema for feature files
  version     Print the version
  help        Show this help

Flags:
  --version   Print the version
  -h, --help  Show this help
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitInvalidInput
	}
	switch args[0] {
	case "version", "--version":
		fmt.Fprintf(stdout, "craftrail %s\n", resolveVersion())
		return exitOK
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return exitOK
	case "status":
		return runStatus(args[1:], stdout, stderr)
	case "run":
		return runRun(args[1:], stdout, stderr)
	case "guide":
		return runPrint("guide", "Prints the guide for coding agents: the loop, every status and reason code,\nthe feature-file forms, and what only a human may do.", craftrail.Guide, args[1:], stdout, stderr)
	case "schema":
		return runPrint("schema", "Prints the JSON Schema for feature.yaml and feature.json.", schema.Feature, args[1:], stdout, stderr)
	case "convert":
		return runConvert(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "craftrail: unknown command %q\n\n%s", args[0], usage)
		return exitInvalidInput
	}
}

// resolveVersion prefers the release-stamped version, then the module version
// recorded by `go install module@version`, and falls back to "dev".
func resolveVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	return "dev"
}

// runPrint implements the commands that print a document embedded in the
// binary, byte for byte.
func runPrint(name, about string, doc []byte, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprintf(stderr, "Usage:\n  craftrail %s\n\n%s\n", name, about) }
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitInvalidInput
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "craftrail: %s takes no arguments, got %q\n", name, fs.Arg(0))
		return exitInvalidInput
	}
	if _, err := stdout.Write(doc); err != nil {
		return reportError(stderr, err)
	}
	return exitOK
}

const convertUsage = `Usage:
  craftrail convert --to FORM [--out DIR] FEATURE_DIR

Reads the feature in FEATURE_DIR, whatever its form, and writes it in FORM:
markdown (spec.md and verification.md), yaml (feature.yaml) or json
(feature.json). YAML and JSON go to standard output unless --out is given;
Markdown needs --out. --out never overwrites: it refuses a folder that already
holds feature files. Only the criteria, links and waivers are carried over;
other prose in spec.md is not.

Flags:
`

// runConvert implements "craftrail convert". Input errors exit 2 (ADR-013).
func runConvert(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("convert", flag.ContinueOnError)
	fs.SetOutput(stderr)
	to := fs.String("to", "", "form to write: markdown, yaml or json")
	out := fs.String("out", "", "folder to write into instead of standard output")
	fs.Usage = func() {
		fmt.Fprint(stderr, convertUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitInvalidInput
	}
	if fs.NArg() != 1 || *to == "" {
		fs.Usage()
		return exitInvalidInput
	}
	form, err := featuredir.ParseForm(*to)
	if err != nil {
		fmt.Fprintf(stderr, "craftrail: %v\n", err)
		return exitInvalidInput
	}
	if form == featuredir.Markdown && *out == "" {
		fmt.Fprintln(stderr, "craftrail: the Markdown form is two files; give a folder with --out")
		return exitInvalidInput
	}
	f, _, err := featuredir.Load(fs.Arg(0))
	if err != nil {
		return reportError(stderr, err)
	}
	if *out == "" {
		files, err := featuredir.Render(f, form)
		if err != nil {
			return reportError(stderr, err)
		}
		stdout.Write(files[featuredir.Files(form)[0]])
		return exitOK
	}
	written, err := featuredir.Write(*out, f, form)
	if err != nil {
		return reportError(stderr, err)
	}
	for _, path := range written {
		fmt.Fprintf(stdout, "wrote %s\n", path)
	}
	return exitOK
}

// reportError prints err and returns the invalid-input exit code. Input
// errors already name their file, and their line where there is one.
func reportError(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "craftrail: %v\n", err)
	return exitInvalidInput
}

const statusUsage = `Usage:
  craftrail status [--junit REPORT]... [--base REF] [--format text|json] [--repo DIR] [--ci]

Reads every feature under DIR/specs, reads the JUnit XML reports given with
--junit, and computes each acceptance criterion's status at HEAD. A report's
results count only if "craftrail run" recorded that the tests ran at HEAD;
otherwise, or when tracked files differ from HEAD, they are stale. Local runs
are advisory: only CI's verdict for a commit can satisfy the merge gate.

With --base, links, waivers and criteria are compared with the base branch
REF as it was at its merge base with HEAD, read from git. Only links and
waivers on the base count; every link or waiver added, changed or removed,
and every criterion removed or given a different required level or required
artifacts, is an acceptance change for a human to review. REF must be
fetched, with enough history to reach the merge base.

Exit codes, highest first: 2 invalid input, such as a malformed feature file
or report, a missing base ref, or no git repository; 1 at least one
criterion is not verified or waived, even counting the branch's links and
waivers; 3 acceptance changes need a human's review and nothing else is
left; 0 every criterion is verified or waived. Diagnostics go to standard
error.

--ci labels the verdict as CI's verdict for the commit instead of advisory,
and counts reports without a record from "craftrail run": the workflow must
produce them in the same run, for the same commit, never from a cache.
The CraftRail GitHub Action sets it; it is refused unless the environment
variable CI is "true". The label does not make a run trustworthy: what
counts is that the merge gate requires the check from CI (ADR-020).

Flags:
`

// paths is a repeatable path flag.
type paths []string

func (p *paths) String() string     { return strings.Join(*p, ",") }
func (p *paths) Set(v string) error { *p = append(*p, v); return nil }

// runStatus implements "craftrail status" (ADR-013).
func runStatus(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var junit paths
	fs.Var(&junit, "junit", "JUnit XML report to read; repeat for several")
	format := fs.String("format", "text", "output format: text or json")
	repo := fs.String("repo", ".", "repository root; features are read from its specs folder")
	base := fs.String("base", "", "base branch to check acceptance against, such as origin/main")
	ci := fs.Bool("ci", false, "label the verdict as CI's verdict for this commit (needs CI=true)")
	fs.Usage = func() {
		fmt.Fprint(stderr, statusUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitInvalidInput
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "craftrail: unexpected argument %q; give reports with --junit\n", fs.Arg(0))
		return exitInvalidInput
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintf(stderr, "craftrail: unknown format %q; expected text or json\n", *format)
		return exitInvalidInput
	}
	// Every error Run returns is invalid input or configuration: a malformed
	// feature file or report, an unreadable file, a missing base, or a git
	// failure.
	if *ci && os.Getenv("CI") != "true" {
		fmt.Fprintln(stderr, "craftrail: --ci is for CI runs, where CI=true; run without it for an advisory verdict")
		return exitInvalidInput
	}
	report, err := status.Run(status.Options{Repo: *repo, JUnit: junit, Base: *base, CI: *ci})
	if err != nil {
		return reportError(stderr, err)
	}
	for _, w := range report.Warnings {
		fmt.Fprintf(stderr, "craftrail: warning: %s\n", w)
	}
	if *format == "json" {
		stdout.Write(report.JSON())
	} else {
		stdout.Write(report.Text())
	}
	return report.ExitCode()
}

const runUsage = `Usage:
  craftrail run --junit REPORT [--junit REPORT]... [--repo DIR] -- COMMAND [ARG]...

Runs your own test command and records which commit it tested, so that
"craftrail status" can tell this report from one left over from an earlier
commit. COMMAND must write each REPORT as JUnit XML.

Each REPORT is DELETED before COMMAND starts, so an old one can't be recorded
if COMMAND fails early. A file git tracks or keeps in its own directory, or
anything that is not a regular file, is refused. COMMAND runs in the current folder without a shell; for a
pipeline, use a script or: -- sh -c "..."

Reports are recorded only if no tracked file differed from HEAD, and HEAD was
the same commit, before and after COMMAND. Commit first. Records are kept in
the git directory, for the current commit only, and are never committed.

Exit code: COMMAND's own, or 128 plus the signal number if a signal ended it.
2 if COMMAND can't be started, or if it succeeds but a REPORT is missing or
can't be recorded. Failing tests are recorded too. CraftRail's messages go to
standard error.

Flags:
`

// runRun implements "craftrail run" (ADR-028).
func runRun(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var junit paths
	fs.Var(&junit, "junit", "JUnit XML report the command writes; deleted first; repeat for several")
	repo := fs.String("repo", ".", "repository the tests belong to")
	fs.Usage = func() {
		fmt.Fprint(stderr, runUsage)
		fs.PrintDefaults()
	}
	// The command starts after the first "--", so none of its own flags can
	// be read as craftrail's.
	flags, command := args, []string(nil)
	if i := slices.Index(args, "--"); i >= 0 {
		flags, command = args[:i], args[i+1:]
	}
	if err := fs.Parse(flags); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitInvalidInput
	}
	switch {
	case fs.NArg() != 0:
		fmt.Fprintf(stderr, "craftrail: unexpected argument %q; put the test command after --\n", fs.Arg(0))
		return exitInvalidInput
	case len(command) == 0:
		fmt.Fprintln(stderr, "craftrail: no test command; give it after --, for example: craftrail run --junit reports/junit.xml -- pytest --junit-xml=reports/junit.xml")
		return exitInvalidInput
	case len(junit) == 0:
		fmt.Fprintln(stderr, "craftrail: name the report the command writes with --junit")
		return exitInvalidInput
	}
	r, err := testrun.Run(testrun.Options{Repo: *repo, Reports: junit, Command: command, Stdin: os.Stdin, Stdout: stdout, Stderr: stderr})
	if err != nil {
		return reportError(stderr, err)
	}
	if r.Recorded > 0 {
		fmt.Fprintf(stderr, "craftrail: recorded %d of %d reports at %s\n", r.Recorded, len(junit), gitrepo.Short(r.Commit))
	}
	if r.NotRecorded != "" {
		fmt.Fprintf(stderr, "craftrail: warning: nothing recorded, so craftrail status will count these results as stale: %s\n", r.NotRecorded)
	}
	if r.Problem != nil {
		code := reportError(stderr, r.Problem)
		if r.CommandCode == 0 {
			return code
		}
	}
	return r.CommandCode
}
