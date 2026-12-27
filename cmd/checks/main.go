// Checks runs this repository's own content checks, draws its diagrams, stages its pages of
// awesome-humans.net, and records the supported Kubernetes versions, one subcommand each. Run
// them from the repository root through just, or as go tool checks <name>.
//
// It exits 0 when clean, 1 for findings or a file it can't read or write, and 2 when it isn't run
// from the repository root or doesn't recognise its arguments. CI and the skills read these codes.
package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/awesome-humans/kubernetes/internal/check"
	"github.com/awesome-humans/kubernetes/internal/diagram"
	"github.com/awesome-humans/kubernetes/internal/release"
	"github.com/awesome-humans/kubernetes/internal/repo"
	"github.com/awesome-humans/kubernetes/internal/site"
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
  export-diagrams        Draw the SVG diagrams in assets/diagrams/
  build-site <out>       Stage the /kubernetes/ pages of awesome-humans.net in <out>/kubernetes/
  snapshot-releases <stable.txt> <schedule.yaml>
                         Record the supported Kubernetes versions from the two downloaded files
`

type command struct {
	args int // How many arguments it takes after its name.
	run  func(fsys fs.FS, args []string) (check.Report, error)
}

var commands = map[string]command{
	"validate-metadata":     {run: validate(check.Metadata)},
	"validate-sources":      {run: validate(check.Sources)},
	"validate-readme-index": {run: validate(check.ReadmeIndex)},
	"export-diagrams":       {run: exportDiagrams},
	"build-site":            {args: 1, run: buildSite},
	"snapshot-releases":     {args: 2, run: snapshotReleases},
}

func validate(run func(fs.FS) (check.Report, error)) func(fs.FS, []string) (check.Report, error) {
	return func(fsys fs.FS, _ []string) (check.Report, error) { return run(fsys) }
}

func exportDiagrams(fs.FS, []string) (check.Report, error) {
	err := diagram.Export(filepath.FromSlash(repo.DiagramsDir))
	return check.Report{Summary: "Drew the diagrams in " + repo.DiagramsDir + "/."}, err
}

func buildSite(fsys fs.FS, args []string) (check.Report, error) {
	findings, err := site.Build(fsys, args[0], time.Now().UTC())
	return check.Report{
		Failure:  "Site staging failed:",
		Findings: findings,
		Summary:  "Staged the site in " + filepath.Join(args[0], "kubernetes") + ".",
	}, err
}

func snapshotReleases(_ fs.FS, args []string) (check.Report, error) {
	err := release.Update(".", args[0], args[1], time.Now())
	return check.Report{Summary: "Recorded the supported Kubernetes versions in " + release.SnapshotFile + "."}, err
}

func main() {
	os.Exit(run(os.Args[1:], os.DirFS("."), os.Stdout, os.Stderr))
}

func run(args []string, fsys fs.FS, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	name, args := args[0], args[1:]
	command, ok := commands[name]
	if !ok || len(args) != command.args {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	if !repo.IsRoot(fsys) {
		fmt.Fprintln(stderr, "No AGENTS.md and go.mod here. Run this from the repository root, as just does.")
		return exitUsage
	}

	report, err := command.run(fsys, args)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", name, err)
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
