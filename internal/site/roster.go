package site

import (
	"cmp"
	"html"
	"regexp"
	"slices"
	"strings"

	"github.com/awesome-humans/kubernetes/internal/repo"
	"github.com/awesome-humans/kubernetes/internal/roster"
)

// The roster is split so that no page holds all of it. The overview has the criteria, each table
// has a page with the notes for its sources, and so does the decision log.
const (
	rosterOverview  page = "awesome-humans/index.md"
	citablePage     page = "awesome-humans/citable.md"
	watchListPage   page = "awesome-humans/watch-list.md"
	decisionLogPage page = "awesome-humans/decision-log.md"
)

// The anchor of the Citable table's heading.
const citableAnchor = "citable-quotable-in-opinions-and-templates"

var (
	// The first cell of a table row: | `id` |.
	tableID = regexp.MustCompile("(?m)^\\| `([a-z0-9-]+)` +\\|")
	// A whole table row: | `id` | Kind | Source | Focus | Since |.
	tableRow     = regexp.MustCompile("(?m)^\\| `([a-z0-9-]+)` +\\| (person|publication) +\\| ([^|]+)\\| ([^|]+)\\| ([^|]+)\\|$")
	notesHeading = regexp.MustCompile("(?m)^### (`([a-z0-9-]+)`.*)$")
	// A heading, or a source's collapsed notes, which stand in for one.
	anchorSource = regexp.MustCompile(`(?m)^(?:(#{1,6}) (.+)|<details id="([^"]+)".*)$`)

	firstLink  = regexp.MustCompile(`\[([^\]]+)\]\((https://[^)\s]+)\)`)
	personName = regexp.MustCompile(`^(.+?)(?::\s| \(|'s\s|$)`)
	sinceYear  = regexp.MustCompile(`^~?\d{4}`)
	codeSpan   = regexp.MustCompile("`([^`]+)`")
	strongText = regexp.MustCompile(`\*\*(.+?)\*\*`)
)

type rosterPages struct {
	order   []page // The pages, in the order the roster fills them.
	body    map[page]string
	sources map[string]roster.Source
	notes   map[string]string   // The heading of each source's notes, by ID.
	anchors map[string][]anchor // The pages that hold each heading.
}

type anchor struct {
	page    page
	isTitle bool
}

func (r *rosterPages) add(p page, text string) {
	if _, ok := r.body[p]; !ok {
		r.order = append(r.order, p)
	}
	r.body[p] += text
}

// splitRoster divides the roster between its pages. A section or notes with no page is a
// finding.
func (s *site) splitRoster() {
	s.roster = rosterPages{body: map[page]string{}, notes: map[string]string{}, anchors: map[string][]anchor{}}
	text, ok := s.text[repo.Roster]
	if !ok {
		return
	}
	// validate-sources reports what's wrong with the roster's shape.
	parsed, _ := roster.Parse(text)
	s.roster.sources = parsed.Sources
	for _, match := range notesHeading.FindAllStringSubmatch(text, -1) {
		s.roster.notes[match[2]] = match[1]
	}

	for i, section := range splitBefore(text, "## ") {
		heading, _, _ := strings.Cut(section, "\n")
		opens := func(prefix string) bool { return strings.HasPrefix(heading, prefix) }
		switch {
		case i == 0, opens("## Admission criteria"), opens("## Named references"), opens(roster.OptedOut.Heading()):
			s.roster.add(rosterOverview, section)
		case opens(roster.Citable.Heading()):
			// On its own page, a section's heading is the title.
			s.roster.add(citablePage, section[1:]+"\n## Source notes\n\n")
		case opens(roster.WatchList.Heading()):
			s.roster.add(watchListPage, section[1:]+"\n## Source notes\n\n")
		case opens("## Decision log"):
			s.roster.add(decisionLogPage, section[1:])
		case opens("## Source notes"):
			s.splitNotes(section)
		default:
			s.report("%s: no site page for the section headed %s; add one in internal/site/roster.go", repo.Roster, heading)
		}
	}

	for _, p := range s.roster.order {
		for _, match := range anchorSource.FindAllStringSubmatch(s.roster.body[p], -1) {
			name := match[3]
			if name == "" {
				name = slug(match[2])
			}
			s.roster.anchors[name] = append(s.roster.anchors[name], anchor{p, match[1] == "#"})
		}
	}
}

// splitNotes puts each source's notes on the page of the table it's in, collapsed, so that the
// page reads as a list of sources.
func (s *site) splitNotes(section string) {
	for i, note := range splitBefore(section, "### `") {
		if i == 0 {
			s.roster.add(rosterOverview, note)
			continue
		}
		heading, body, _ := strings.Cut(strings.TrimPrefix(note, "### "), "\n")
		id, _, _ := strings.Cut(strings.TrimPrefix(heading, "`"), "`")
		p := s.notesPage(id)
		// The notes come after the tables, so the page exists by now.
		if _, ok := s.roster.body[p]; !ok {
			s.report("%s: no roster page for the notes headed ### %s", repo.Roster, heading)
			continue
		}
		s.roster.add(p, collapsed(heading, body))
	}
}

// notesPage returns the page of the table that a source is in, or "" when it has none.
func (s *site) notesPage(id string) page {
	listed, ok := s.roster.sources[id]
	switch {
	case ok && listed.Standing == roster.Citable:
		return citablePage
	case ok && listed.Standing == roster.WatchList:
		return watchListPage
	default:
		return ""
	}
}

// collapsed returns a source's notes as a collapsed block, whose id is the anchor its heading
// had. The site opens the block when a link lands on it.
func collapsed(heading, body string) string {
	summary := html.EscapeString(heading)
	summary = codeSpan.ReplaceAllString(summary, "<code>$1</code>")
	summary = strongText.ReplaceAllString(summary, "<strong>$1</strong>")
	return `<details id="` + slug(heading) + `" markdown="1">` + "\n<summary>" + summary + "</summary>\n\n" +
		strings.Trim(body, "\n") + "\n\n</details>\n\n"
}

// splitBefore splits text before each line that starts with prefix. The first part is the text
// ahead of them all.
func splitBefore(text, prefix string) []string {
	parts := []string{""}
	for line := range strings.Lines(text) {
		if strings.HasPrefix(line, prefix) {
			parts = append(parts, "")
		}
		parts[len(parts)-1] += line
	}
	return parts
}

func (s *site) renderRoster() {
	for _, p := range s.roster.order {
		// Each ID in a table links to the source's notes, when the page has any.
		body := tableID.ReplaceAllStringFunc(s.roster.body[p], func(cell string) string {
			id := tableID.FindStringSubmatch(cell)[1]
			heading, ok := s.roster.notes[id]
			if !ok || s.notesPage(id) != p {
				return cell
			}
			return "| [`" + id + "`](#" + slug(heading) + ") |"
		})
		s.write(p, repo.Roster, s.rewrite(repo.Roster, strings.TrimRight(body, "\n")+"\n", p))
	}
}

// rosterLink links to the page that now holds one of the roster's headings, preferring the page
// the link is on.
func (s *site) rosterLink(source, target, name string, from page) string {
	found := s.roster.anchors[name]
	if len(found) == 0 {
		s.report("%s: link to %s names no heading in %s", source, target, repo.Roster)
		return target
	}
	at := max(0, slices.IndexFunc(found, func(a anchor) bool { return a.page == from }))
	switch held := found[at]; {
	case held.page == from && held.isTitle:
		return "#"
	case held.page == from:
		return "#" + name
	case held.isTitle:
		return held.page.from(from)
	default:
		return held.page.from(from) + "#" + name
	}
}

// A source is one roster row, as sources.json gives it.
type source struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Kind     string  `json:"kind"`
	URL      string  `json:"url"`
	Standing string  `json:"standing"`
	Marking  string  `json:"marking,omitempty"`
	Focus    string  `json:"focus"`
	Since    *string `json:"since"` // Nil when the roster has a dash.
}

// renderSources exports the roster. An opted-out source is exported too, so that issue intake
// can turn away a suggestion of it.
func (s *site) renderSources() {
	sources := []source{}
	if text, ok := s.text[repo.Roster]; ok {
		sections := splitBefore(text, "## ")
		for _, standing := range roster.Standings {
			i := slices.IndexFunc(sections, func(section string) bool { return strings.HasPrefix(section, standing.Heading()) })
			if i < 0 {
				s.report("%s: no '%s' section to export", repo.Roster, standing.Heading())
				continue
			}
			for _, row := range tableRow.FindAllStringSubmatch(sections[i], -1) {
				if exported, ok := s.source(row, s.roster.sources[row[1]]); ok {
					sources = append(sources, exported)
				}
			}
		}
	}
	slices.SortFunc(sources, func(a, b source) int { return cmp.Compare(a.ID, b.ID) })
	s.writeJSON("sources.json", struct {
		Schema  string   `json:"$schema"`
		Version int      `json:"version"`
		Sources []source `json:"sources"`
	}{schemaURL + "sources.schema.json", 1, sources})
}

// source exports a table row. A person's name is the start of their link text, before ": ",
// " (", or "'s", and a publication's is all of it. Since keeps only its year, so
// "~2016 (old docs)" becomes "~2016".
func (s *site) source(row []string, listed roster.Source) (source, bool) {
	id, kind, since := row[1], row[2], strings.TrimSpace(row[5])
	link := firstLink.FindStringSubmatch(row[3])
	if link == nil {
		s.report("%s: the Source cell for '%s' has no link", repo.Roster, id)
		return source{}, false
	}
	exported := source{
		ID: id, Name: link[1], Kind: kind, URL: link[2],
		Standing: listed.Standing.String(), Focus: strings.TrimSpace(row[4]),
	}
	if kind == "person" {
		exported.Name = personName.FindStringSubmatch(link[1])[1]
	}
	if year := sinceYear.FindString(since); year != "" {
		exported.Since = &year
	} else if since != "—" {
		s.report("%s: the Since cell for '%s' is '%s', not a year, a ~year, or —", repo.Roster, id, since)
		return source{}, false
	}
	switch {
	case listed.DiscoveryOnly:
		exported.Marking = "discovery-only"
	case listed.Corroborate:
		exported.Marking = "corroborate"
	}
	return exported, true
}
