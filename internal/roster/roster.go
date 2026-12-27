// Package roster parses the vetted sources in AWESOME-HUMANS.md, and checks the file's shape:
// each table and the notes sorted by ID, no ID used twice, and the count sentence above the
// Citable table in step with its rows.
package roster

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/awesome-humans/kubernetes/internal/repo"
)

// Standing is the table a source is listed in.
type Standing int

// The roster's tables.
const (
	Citable Standing = iota
	WatchList
	OptedOut
)

// Standings holds every standing, in the order of the roster's tables.
var Standings = []Standing{Citable, WatchList, OptedOut}

// String returns the standing as sources.json gives it.
func (s Standing) String() string {
	return [...]string{"citable", "watch-list", "opted-out"}[s]
}

// Heading returns how the heading of the standing's table opens. The heading can go on after it.
func (s Standing) Heading() string {
	return [...]string{"## Citable", "## Watch list", "## Opted out"}[s]
}

// The markings that limit how a source is cited.
const (
	Corroborate   = "**Corroborate.**"    // Never the only citation for a claim.
	DiscoveryOnly = "**Discovery-only.**" // Never cited, only followed to its primary source.
)

const notesHeading = "## Source notes"

var (
	// A row's first cell is a bare source ID in backticks.
	rowID = regexp.MustCompile("^`([a-z0-9-]+)`$")
	// A notes heading opens with the ID, then says where the source stands.
	notesID      = regexp.MustCompile("^### `([a-z0-9-]+)`")
	citableCount = regexp.MustCompile(`^The table lists (\d+ sources: \d+ people and \d+ publications)\.$`)
)

// Source is one row of the roster.
type Source struct {
	Standing Standing
	// DiscoveryOnly marks a channel that leads to a primary source, and is never cited.
	DiscoveryOnly bool
	// Corroborate marks a source that's never the only citation for a claim.
	Corroborate bool
}

// Roster holds the sources by ID.
type Roster struct {
	Sources map[string]Source
	Tables  int
	Notes   int
}

type table struct {
	heading string
	ids     []string
}

// The part of the file a line is in.
type section int

const (
	elsewhere section = iota
	inTable
	inNotes
)

type parser struct {
	findings []string
	sources  map[string]Source

	section  section
	standing Standing
	tables   []table

	noteIDs []string
	notes   map[string]*strings.Builder
	note    *strings.Builder // The open source's notes, or nil.

	// The count sentence is kept by hand, and drifts unless the rows are counted here.
	stated               string
	people, publications int
}

// Parse reads the roster, and returns a finding for each way its shape is wrong.
func Parse(text string) (Roster, []string) {
	p := parser{sources: map[string]Source{}, notes: map[string]*strings.Builder{}}
	for line := range strings.SplitSeq(text, "\n") {
		p.line(line)
	}
	p.checkCount()
	if len(p.sources) == 0 {
		p.report("no source rows parsed: roster tables may have changed shape")
	}
	for _, t := range p.tables {
		p.checkOrder(t.heading, t.ids)
	}
	p.checkNotes()

	for id, notes := range p.notes {
		if source, ok := p.sources[id]; ok {
			source.DiscoveryOnly = strings.Contains(notes.String(), DiscoveryOnly)
			source.Corroborate = strings.Contains(notes.String(), Corroborate)
			p.sources[id] = source
		}
	}
	return Roster{Sources: p.sources, Tables: len(p.tables), Notes: len(p.noteIDs)}, p.findings
}

func (p *parser) report(format string, args ...any) {
	p.findings = append(p.findings, repo.Roster+": "+fmt.Sprintf(format, args...))
}

func (p *parser) line(line string) {
	switch {
	case strings.HasPrefix(line, "## "):
		p.openSection(line)
	case p.section == inNotes && strings.HasPrefix(line, "### "):
		p.openNote(line)
	case p.section == inNotes && p.note != nil:
		p.note.WriteString("\n" + line)
	case p.section == inTable && strings.HasPrefix(line, "|"):
		p.row(line)
	case p.section == inTable && p.standing == Citable:
		if match := citableCount.FindStringSubmatch(line); match != nil {
			p.stated = match[1]
		}
	}
}

func (p *parser) openSection(line string) {
	p.section, p.note = elsewhere, nil
	if strings.HasPrefix(line, notesHeading) {
		p.section = inNotes
		return
	}
	for _, standing := range Standings {
		if strings.HasPrefix(line, standing.Heading()) {
			p.section, p.standing = inTable, standing
			p.tables = append(p.tables, table{heading: strings.TrimSpace(strings.TrimPrefix(line, "## "))})
			return
		}
	}
}

// openNote starts a source's notes. A level-3 heading that names no source belongs to the notes
// it's in.
func (p *parser) openNote(line string) {
	match := notesID.FindStringSubmatch(line)
	if match == nil {
		return
	}
	id := match[1]
	p.noteIDs = append(p.noteIDs, id)
	if notes, ok := p.notes[id]; ok {
		p.report("source id '%s' has more than one notes section", id)
		p.note = notes
		return
	}
	p.note = &strings.Builder{}
	p.note.WriteString(line)
	p.notes[id] = p.note
}

func (p *parser) row(line string) {
	cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	match := rowID.FindStringSubmatch(cells[0])
	if match == nil {
		return // The header or separator row.
	}
	id := match[1]
	last := &p.tables[len(p.tables)-1]
	last.ids = append(last.ids, id)

	// The site reads the kind to take a source's name from its link, so a wrong one fails here,
	// not in the site build.
	if len(cells) < 5 {
		p.report("the row for '%s' has %d cells, not the 5 of id, Kind, Source, Focus and Since", id, len(cells))
	} else if kind := cells[1]; kind != "person" && kind != "publication" {
		p.report("the row for '%s' has Kind '%s', not 'person' or 'publication'", id, kind)
	} else if p.standing == Citable && kind == "person" {
		p.people++
	} else if p.standing == Citable {
		p.publications++
	}

	if _, ok := p.sources[id]; ok {
		p.report("source id '%s' appears on more than one row: ids are unique", id)
		return
	}
	p.sources[id] = Source{Standing: p.standing}
}

func (p *parser) checkCount() {
	counted := fmt.Sprintf("%d sources: %d people and %d publications", p.people+p.publications, p.people, p.publications)
	switch p.stated {
	case counted:
	case "":
		p.report("'## Citable' has no sentence of the form 'The table lists N sources: N people and N publications.'")
	default:
		p.report("'## Citable' says it lists %s, but the table has %s", p.stated, counted)
	}
}

func (p *parser) checkOrder(heading string, ids []string) {
	for i := 1; i < len(ids); i++ {
		if ids[i-1] > ids[i] {
			p.report("'%s' isn't sorted by id: '%s' follows '%s'", heading, ids[i], ids[i-1])
		}
	}
}

func (p *parser) checkNotes() {
	for _, id := range p.noteIDs {
		source, ok := p.sources[id]
		if !ok {
			p.report("'%s' has a section for '%s', which is on no roster table", notesHeading, id)
		} else if source.Standing == OptedOut {
			// The notes were about work the source asked us to stop citing, so they go with it.
			p.report("'%s' has a section for '%s', which has opted out: delete the section", notesHeading, id)
		}
	}
	p.checkOrder(notesHeading, p.noteIDs)
}
