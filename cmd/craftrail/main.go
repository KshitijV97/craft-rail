// Command craftrail is a deterministic verification gate for AI coding agents.
//
// For each acceptance criterion at each commit it decides, from real evidence,
// whether the criterion is proven, and reports what is missing. M0 ships only
// the command skeleton and version reporting.
package main

import (
	"fmt"
	"io"
	"os"
	"runtime/debug"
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
  craftrail <command>

Commands:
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
