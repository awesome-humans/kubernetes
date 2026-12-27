// Checks runs this repository's own content checks, one subcommand each. Run them from the
// repository root through just, or as go tool checks <name>.
//
// It exits 0 when clean, 1 for findings or a file it can't read, and 2 when it isn't run from
// the repository root or doesn't recognise its arguments. CI and the skills read these codes.
package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/awesome-humans/kubernetes/internal/check"
	"github.com/awesome-humans/kubernetes/internal/repo"
)

const (
	exitClean    = 0
	exitFindings = 1
	exitUsage    = 2
)

const usage = `Usage: go tool checks <name>

  validate-metadata      Check the metadata on every opinion, research topic, and template
  validate-sources       Check the roster, and every source cited against it
  validate-readme-index  Check that README.md indexes every opinion and skill, in order
`

var checks = map[string]func(fs.FS) (check.Report, error){
	"validate-metadata":     check.Metadata,
	"validate-sources":      check.Sources,
	"validate-readme-index": check.ReadmeIndex,
}

func main() {
	os.Exit(run(os.Args[1:], os.DirFS("."), os.Stdout, os.Stderr))
}

func run(args []string, fsys fs.FS, stdout, stderr io.Writer) int {
	if len(args) != 1 || checks[args[0]] == nil {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	if !repo.IsRoot(fsys) {
		fmt.Fprintln(stderr, "No AGENTS.md and go.mod here. Run this from the repository root, as just does.")
		return exitUsage
	}

	report, err := checks[args[0]](fsys)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", args[0], err)
		return exitFindings
	}
	if len(report.Findings) == 0 {
		fmt.Fprintln(stdout, report.Summary)
		return exitClean
	}
	fmt.Fprintln(stdout, report.Failure)
	for _, finding := range report.Findings {
		fmt.Fprintf(stdout, "  - %s\n", finding)
	}
	return exitFindings
}
