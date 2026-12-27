// Package check holds the content checks that CI runs, one function each.
package check

import (
	"fmt"
	"io/fs"
	"slices"

	"github.com/awesome-humans/kubernetes/internal/repo"
)

// Report is what a check found. A finding is the check's output, not an error: an error means
// the check couldn't run.
type Report struct {
	Failure  string   // The heading above the findings.
	Findings []string // Empty when the content is clean.
	Summary  string   // Printed when the content is clean.
}

func (r *Report) add(format string, args ...any) {
	r.Findings = append(r.Findings, fmt.Sprintf(format, args...))
}

// addIfEmpty reports a content directory that exists but holds nothing the check reads.
func (r *Report) addIfEmpty(fsys fs.FS, dir, what string, found []string) {
	if len(found) == 0 && repo.IsDir(fsys, dir) {
		r.add("no %s found under %s/", what, dir)
	}
}

// missingFrom returns the items of want that aren't in got, sorted, each once.
func missingFrom(got, want []string) []string {
	var missing []string
	for _, item := range want {
		if !slices.Contains(got, item) {
			missing = append(missing, item)
		}
	}
	slices.Sort(missing)
	return slices.Compact(missing)
}
