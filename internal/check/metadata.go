package check

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"

	"github.com/awesome-humans/kubernetes/internal/metadata"
	"github.com/awesome-humans/kubernetes/internal/repo"
)

// Metadata checks that every opinion, research topic, and template has the fields
// agents/metadata.md requires, with an ISO 8601 date and a sorted sources list.
func Metadata(fsys fs.FS) (Report, error) {
	report := Report{Failure: "Resource metadata validation failed:"}

	opinions, err := repo.Opinions(fsys)
	if err != nil {
		return Report{}, err
	}
	report.addIfEmpty(fsys, repo.OpinionsDir, "markdown files", opinions)

	// An empty research/ isn't a finding: resolve-research deletes each topic it finishes.
	research, err := repo.Research(fsys)
	if err != nil {
		return Report{}, err
	}

	templates, err := repo.Templates(fsys)
	if err != nil {
		return Report{}, err
	}
	report.addIfEmpty(fsys, repo.TemplatesDir, "files", templates)
	templates = repo.WithHeader(templates)

	kinds := []struct {
		names     []string
		parse     func(string) (metadata.Fields, error)
		forbidden []string
	}{
		{names: opinions, parse: metadata.ParseFrontmatter},
		// A topic on disk is unresolved by definition, so it has no status
		// (agents/metadata.md).
		{names: research, parse: metadata.ParseFrontmatter, forbidden: []string{"status"}},
		{names: templates, parse: metadata.ParseHeader},
	}
	for _, kind := range kinds {
		for _, name := range kind.names {
			text, err := repo.Read(fsys, name)
			if err != nil {
				return Report{}, err
			}
			fields, err := kind.parse(text)
			if err != nil {
				report.add("%s: %v", name, err)
				continue
			}
			report.checkFields(name, fields, kind.forbidden)
		}
	}

	report.Summary = fmt.Sprintf("All %d resources have valid metadata (%d opinions, %d research, %d templates).",
		len(opinions)+len(research)+len(templates), len(opinions), len(research), len(templates))
	return report, nil
}

func (r *Report) checkFields(name string, fields metadata.Fields, forbidden []string) {
	for _, field := range []string{"targets", "last-reviewed", "sources"} {
		if fields[field].IsEmpty() {
			r.add("%s: missing or empty metadata field '%s'", name, field)
		}
	}
	for _, field := range []string{"targets", "sources"} {
		value := fields[field]
		if value.IsEmpty() {
			continue // Reported above.
		}
		if ids := value.IDs(); value.Kind == metadata.Other {
			r.add("%s: '%s' must be a list", name, field)
		} else if slices.Contains(ids, "") {
			r.add("%s: '%s' has an empty item", name, field)
		}
	}
	for _, field := range forbidden {
		if _, ok := fields[field]; ok {
			r.add("%s: field '%s' isn't allowed here", name, field)
		}
	}

	if reviewed := fields["last-reviewed"]; !reviewed.IsEmpty() {
		if reviewed.Kind != metadata.Text {
			r.add("%s: 'last-reviewed' isn't a single ISO 8601 date (YYYY-MM-DD)", name)
		} else if _, err := time.Parse(time.DateOnly, reviewed.Text); err != nil {
			r.add("%s: 'last-reviewed' is '%s', not an ISO 8601 date (YYYY-MM-DD)", name, reviewed.Text)
		}
	}

	// In a sorted list, two edits that add the same source land on the same line. A blank item is
	// reported above, and has no place in the order.
	if ids := fields["sources"].IDs(); !slices.IsSorted(ids) && !slices.Contains(ids, "") {
		r.add("%s: 'sources' isn't sorted; expected [%s]", name, strings.Join(slices.Sorted(slices.Values(ids)), ", "))
	}
}
