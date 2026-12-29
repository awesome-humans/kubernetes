// Template-checks checks the files under templates/ the way Kubernetes reads them. Run it through
// just, which passes the repository root:
//
//	validate-templates   strict decoding, Kustomize, and the restricted Pod Security level
//	render-templates     writes what a reader would apply, for kube-linter
//	dry-run-templates    a strict server-side dry run on each supported minor version
//
// Its exit codes are those of cmd/checks: 0 when clean, 1 for findings or a check that couldn't
// run, and 2 for unknown arguments or when the directory isn't the repository root.
package main

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/awesome-humans/kubernetes/internal/check"
	"github.com/awesome-humans/kubernetes/internal/repo"
)

const (
	exitClean    = 0
	exitFindings = 1
	exitUsage    = 2
)

const usage = `Usage: go tool template-checks <name> <repository root>

  validate-templates <root>        Check the templates' files, with no API server
  render-templates <root> <out>    Write each template as a reader would apply it in <out>
  dry-run-templates <root> <bin>   Dry-run each template on every supported Kubernetes minor
                                   version, with the API servers downloaded to <bin>
`

type command struct {
	args int // How many arguments it takes after the root.
	run  func(ctx context.Context, fsys fs.FS, args []string) (check.Report, error)
}

var commands = map[string]command{
	"validate-templates": {run: func(_ context.Context, fsys fs.FS, _ []string) (check.Report, error) { return validate(fsys) }},
	"render-templates":   {args: 1, run: writeRendered},
	"dry-run-templates":  {args: 1, run: dryRun},
}

func main() {
	// A signal cancels the run instead of ending it, so that it stops the API servers it started.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	name, root, args := args[0], args[1], args[2:]
	command, ok := commands[name]
	if !ok || len(args) != command.args {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	fsys := os.DirFS(root)
	if !repo.IsRoot(fsys) {
		fmt.Fprintf(stderr, "No AGENTS.md and go.mod in %s. Pass the repository root, as just does.\n", root)
		return exitUsage
	}

	report, err := command.run(ctx, fsys, args)
	if err == nil && len(report.Findings) == 0 {
		fmt.Fprintln(stdout, report.Summary)
		return exitClean
	}
	// A dry run can return both: findings from some versions, and an error from another.
	if len(report.Findings) > 0 {
		fmt.Fprintln(stdout, report.Failure)
		for _, finding := range report.Findings {
			fmt.Fprintf(stdout, "  - %s\n", finding)
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", name, err)
	}
	return exitFindings
}

// writeRendered replaces out with one directory per manifest, because kube-linter reads a
// directory as one app.
func writeRendered(_ context.Context, fsys fs.FS, args []string) (check.Report, error) {
	report := check.Report{Failure: "Templates that don't build:"}
	manifests, findings, err := render(fsys)
	if err != nil || len(findings) > 0 {
		report.Findings = findings
		return report, err
	}
	out := args[0]
	if err := os.RemoveAll(out); err != nil {
		return report, err
	}
	for _, manifest := range manifests {
		file := filepath.Join(out, manifest.copyName(), filepath.FromSlash(manifest.name), "manifest.yaml")
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return report, err
		}
		if err := os.WriteFile(file, manifest.yaml, 0o644); err != nil {
			return report, err
		}
	}
	report.Summary = fmt.Sprintf("Wrote %d built templates to %s.", len(manifests), out)
	return report, nil
}
