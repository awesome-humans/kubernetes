package check

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/awesome-humans/kubernetes/internal/house"
	"github.com/awesome-humans/kubernetes/internal/metadata"
	"github.com/awesome-humans/kubernetes/internal/repo"
	"github.com/awesome-humans/kubernetes/internal/roster"
)

// A citing file is one held to the roster, with the IDs its sources list declares.
type citing struct {
	name, text string
	ids        []string
}

// Sources checks the roster, and that every source an opinion or template cites is on it and may
// be cited. research/ is exempt, because a topic can cite unvetted material that it flags.
//
// Without a roster there's nothing to check, unless a file cites a source.
func Sources(fsys fs.FS) (Report, error) {
	report := Report{Failure: "Roster and source validation failed:"}
	files, err := report.citingFiles(fsys)
	if err != nil {
		return Report{}, err
	}
	if len(files) == 0 && !repo.IsFile(fsys, repo.Roster) {
		report.Summary = fmt.Sprintf("No %s yet, and no opinion or template cites a source.", repo.Roster)
		return report, nil
	}

	text, err := repo.Read(fsys, repo.Roster)
	if err != nil {
		return Report{}, err
	}
	sources, findings := roster.Parse(text)
	report.Findings = append(report.Findings, findings...)

	for _, file := range files {
		report.checkCitations(file, sources)
		report.checkHouse(file)
	}

	report.Summary = fmt.Sprintf("All sources in %d opinions and templates resolve to the roster (%d sources across %d tables, %d with notes), and every table and the notes are sorted by id.",
		len(files), len(sources.Sources), sources.Tables, sources.Notes)
	return report, nil
}

// citingFiles returns every opinion and template with readable metadata. Metadata reports the
// others.
func (r *Report) citingFiles(fsys fs.FS) ([]citing, error) {
	opinions, err := repo.Opinions(fsys)
	if err != nil {
		return nil, err
	}
	templates, err := repo.Templates(fsys)
	if err != nil {
		return nil, err
	}

	var files []citing
	for _, name := range opinions {
		text, err := repo.Read(fsys, name)
		if err != nil {
			return nil, err
		}
		fields, err := metadata.ParseFrontmatter(text)
		if err != nil {
			continue
		}
		sources := fields["sources"]
		if !sources.IsEmpty() && sources.Kind != metadata.List {
			r.add("%s: 'sources' must be a list", name)
			continue
		}
		files = append(files, citing{name: name, text: text, ids: citedIDs(sources)})
	}
	for _, name := range repo.WithHeader(templates) {
		text, err := repo.Read(fsys, name)
		if err != nil {
			return nil, err
		}
		fields, err := metadata.ParseHeader(text)
		if err != nil {
			continue
		}
		files = append(files, citing{name: name, text: text, ids: citedIDs(fields["sources"])})
	}
	return files, nil
}

// citedIDs returns the IDs in a sources list, without the blank items that Metadata reports.
func citedIDs(sources metadata.Value) []string {
	return slices.DeleteFunc(sources.IDs(), func(id string) bool { return id == "" })
}

func (r *Report) checkCitations(file citing, sources roster.Roster) {
	corroborate, unmarked := false, false
	for _, id := range file.ids {
		if strings.HasPrefix(id, house.Prefix) {
			continue // checkHouse holds a house profile to its blocks.
		}
		if id == "house" {
			r.add("%s: 'house' names no profile: write %s<profile>, such as %ssimon-mckenna", file.name, house.Prefix, house.Prefix)
			continue
		}
		source, ok := sources.Sources[id]
		switch {
		case !ok:
			r.add("%s: source '%s' isn't on the roster in %s", file.name, id, repo.Roster)
			continue
		case source.Standing == roster.WatchList:
			r.add("%s: source '%s' is on the watch list and may not feed opinions or templates: corroborate with a citable source or admit it via vet-source", file.name, id)
		case source.Standing == roster.OptedOut:
			r.add("%s: source '%s' has opted out and may not feed opinions or templates: re-source the claim with research-topic, or cut it back to what other citable sources support", file.name, id)
		case source.DiscoveryOnly:
			r.add("%s: source '%s' is marked discovery-only and never appears in 'sources:': cite the primary source it led you to", file.name, id)
		case source.Corroborate:
			corroborate = true
		default:
			unmarked = true
		}
	}

	// A house profile doesn't count as the unmarked source: it's its owner's position, not a
	// second reading of the evidence.
	if corroborate && !unmarked {
		r.add("%s: every citable source here is marked '%s': add a citable source that isn't, or drop the claim", file.name, roster.Corroborate)
	}
}

// checkHouse checks that a house profile in sources and its blocks always appear together, and
// that every house opinion sits inside one, so removing the blocks leaves none behind.
func (r *Report) checkHouse(file citing) {
	spans, findings := house.Spans(file.name, file.text)
	r.Findings = append(r.Findings, findings...)
	noun := house.Noun(file.name)

	var declared, found []string
	for _, id := range file.ids {
		if profile, ok := strings.CutPrefix(id, house.Prefix); ok {
			declared = append(declared, profile)
		}
	}
	for _, span := range spans {
		found = append(found, span.Profile)
	}
	for _, profile := range missingFrom(found, declared) {
		r.add("%s: sources name %s%s, but no house %s here belongs to it", file.name, house.Prefix, profile, noun)
	}
	for _, profile := range missingFrom(declared, found) {
		r.add("%s: a house %s belongs to %s, but sources don't name %s%s", file.name, noun, profile, house.Prefix, profile)
	}

	for _, span := range spans {
		if !span.Marked {
			r.add("%s:%d: the house %s for %s doesn't contain '%s'", file.name, span.Start+1, noun, span.Profile, house.Marking)
		}
	}
	for i, line := range strings.Split(file.text, "\n") {
		if strings.Contains(line, house.Marking) && !inside(spans, i) {
			r.add("%s:%d: '%s' outside a house %s, so the default copy would include it", file.name, i+1, house.Marking, noun)
		}
	}
}

func inside(spans []house.Span, line int) bool {
	for _, span := range spans {
		if span.Start < line && line < span.End {
			return true
		}
	}
	return false
}
