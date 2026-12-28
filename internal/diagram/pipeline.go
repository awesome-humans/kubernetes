package diagram

import (
	"fmt"
	"strings"
)

const pipelineDescription = "Swimlane diagram of how this repository maintains itself: vet-source, stage-research, resolve-research, harvest-sources, refresh-kubernetes-versions, " +
	"and weave-house-opinion each work on their own branch, pass the CI checks, get an agent review, pass the maintainer's review, and land in the roster, research, or the opinions and templates; " +
	"audit-freshness, review-opinions, and review-project only report. Their findings, the release watch, and the harvest reminder start the next run. " +
	"harvest-sources scans from the last harvest, or from the roster's first vetting on its first run. " +
	"follow-opinions and research-topic aren't shown, because neither changes this repository."

// A lane groups the skills that do one kind of work. In lower case, it names its colour.
type lane string

const (
	sourcesLane  lane = "Sources"
	researchLane lane = "Research"
	opinionsLane lane = "Opinions"
	reportsLane  lane = "Reports"
)

func (l lane) colour() string {
	return fmt.Sprintf("var(--%s)", strings.ToLower(string(l)))
}

// A store is where a skill's result lands. It spans the rows that land in it.
type store struct {
	class, labelClass string
	labels            []string
	subtitle          string
}

var (
	rosterStore   = &store{"store", "tm", []string{"AWESOME-HUMANS.md"}, "the roster"}
	researchStore = &store{"store", "tm", []string{"research/"}, "staged, unresolved"}
	opinionsStore = &store{"store", "tm", []string{"opinions/", "templates/"}, "distilled guidance"}
	reportStore   = &store{"ext", "tb", []string{"a report"}, "never saved here"}
)

// A skillRow is one skill, from what starts it to where its result lands. A skill with no branch
// only reports, so it opens no pull request and passes neither gate.
type skillRow struct {
	lane      lane
	picksUp   []string
	skill     string
	branch    string
	humanGate string // What the maintainer does with the pull request.
	landsIn   *store
}

var skillRows = []skillRow{
	{sourcesLane, []string{"candidate source,", "or a change in standing"}, "vet-source", "vet/<source-id>", "check evidence", rosterStore},
	{researchLane, []string{"a question", "about <topic>"}, "stage-research", "research/<topic>", "review", researchStore},
	{researchLane, []string{"topic saved in", "research/"}, "resolve-research", "resolve/<topic>", "approve weave", opinionsStore},
	{opinionsLane, []string{"harvest reminder,", "to scan for new posts"}, "harvest-sources", "harvest/<date>", "review", opinionsStore},
	{opinionsLane, []string{"release PR, newer pin,", "or shipped feature"}, "refresh-kubernetes-versions", "refresh/kubernetes-<version>", "review", opinionsStore},
	{opinionsLane, []string{"HOUSE-OPINIONS.md", "inbox entry"}, "weave-house-opinion", "house/<slug>", "confirm wording", opinionsStore},
	{reportsLane, []string{"periodic cadence"}, "audit-freshness", "", "", reportStore},
	{reportsLane, []string{"periodic cadence,", "or before a release"}, "review-opinions", "", "", reportStore},
	{reportsLane, []string{"a project path", "or repository URL"}, "review-project", "", "", reportStore},
}

// The columns, left to right, and the height of a row.
const (
	bandX      = 12
	bandWidth  = 96
	bracketX   = 118
	picksUpX   = 128
	picksUpW   = 192
	skillX     = 344
	skillWidth = 272
	agentGateX = 640
	agentGateW = 116
	gateHalf   = 20
	humanGateX = 800
	landsInX   = 946
	landsInW   = 184
	rowHeight  = 66
)

// The box that the loop of findings leads back to.
const (
	startX     = 460
	startWidth = 402
)

func pipeline() string {
	d := &drawing{}
	tops := rowTops()
	bottom := tops[len(tops)-1] + rowHeight
	d.columnHeadings()
	for _, l := range []lane{sourcesLane, researchLane, opinionsLane, reportsLane} {
		d.lane(l, tops)
	}
	for i, row := range skillRows {
		d.skillRow(row, tops[i])
	}
	for _, s := range []*store{rosterStore, researchStore, opinionsStore, reportStore} {
		d.store(s, tops)
	}
	loopY := bottom + 56
	d.findingsLoop(tops, bottom, loopY)
	return document(landsInX+landsInW+12, loopY+50, "Maintenance pipeline", pipelineDescription, d)
}

// rowTops returns the top of each row. Lanes have a gap between them.
func rowTops() []float64 {
	tops := make([]float64, len(skillRows))
	y := 44.0
	for i, row := range skillRows {
		if i > 0 && row.lane != skillRows[i-1].lane {
			y += 18
		}
		tops[i] = y
		y += rowHeight + 8
	}
	return tops
}

// span returns the top of the first row that matches, and the bottom of the last.
func span(tops []float64, match func(skillRow) bool) (top, bottom float64) {
	found := false
	for i, row := range skillRows {
		if !match(row) {
			continue
		}
		if !found {
			top, found = tops[i], true
		}
		bottom = tops[i] + rowHeight
	}
	return top, bottom
}

func (d *drawing) columnHeadings() {
	for _, column := range []struct {
		x     float64
		label string
	}{
		{bandX, "lane"},
		{picksUpX, "picks up"},
		{skillX, "skill"},
		{agentGateX, "agent gate"},
		{humanGateX - gateHalf, "human gate"},
		{landsInX, "lands in"},
	} {
		d.text(column.x, 24, column.label, "th", start)
	}
}

func (d *drawing) lane(l lane, tops []float64) {
	top, bottom := span(tops, func(row skillRow) bool { return row.lane == l })
	fmt.Fprintf(d, `<rect x="%v" y="%v" width="%v" height="%v" rx="6" fill="%s" opacity=".14"/>`,
		bandX, top, bandWidth, bottom-top, l.colour())
	d.accentEdge(bandX, top, bottom-top, l.colour())
	d.text(bandX+14, (top+bottom)/2+6, string(l), "tb", start)
}

func (d *drawing) skillRow(row skillRow, top float64) {
	cy := top + rowHeight/2
	d.rect(picksUpX, top+6, picksUpW, rowHeight-12, 6, "chip")
	d.lines(picksUpX+12, cy, row.picksUp)
	d.arrow(picksUpX+picksUpW, cy, skillX-2, cy, solid)

	d.rect(skillX, top+4, skillWidth, rowHeight-8, 6, "box")
	d.accentEdge(skillX, top+4, rowHeight-8, row.lane.colour())
	d.text(skillX+14, cy-4, row.skill, "tm", start)
	if row.branch != "" {
		d.text(skillX+14, cy+16, row.branch, "ts", start)
		d.gates(row, cy)
		return
	}
	d.text(skillX+14, cy+16, "report only", "ts", start)
	d.arrow(skillX+skillWidth, cy, landsInX-2, cy, dashed)
	d.text((agentGateX+landsInX)/2.0, cy-8, "no pull request", "ts", middle)
}

// gates draws a pull request's two gates: the CI checks and agent review, then the maintainer's
// review.
func (d *drawing) gates(row skillRow, cy float64) {
	const centre = agentGateX + agentGateW/2
	d.arrow(skillX+skillWidth, cy, agentGateX-2, cy, solid)
	d.rect(agentGateX, cy-gateHalf, agentGateW, gateHalf*2, 6, "check")
	d.text(centre, cy-3, "CI checks,", "check-t", middle)
	d.text(centre, cy+13, "agent review", "check-t", middle)
	d.arrow(agentGateX+agentGateW, cy, humanGateX-gateHalf-2, cy, solid)

	d.diamond(humanGateX, cy, gateHalf, "gate")
	d.arrow(humanGateX+gateHalf, cy, landsInX-2, cy, solid)
	d.text(humanGateX+gateHalf+8, cy-9, row.humanGate, "gate-t", start)
}

func (d *drawing) store(s *store, tops []float64) {
	top, bottom := span(tops, func(row skillRow) bool { return row.landsIn == s })
	d.rect(landsInX, top+4, landsInW, bottom-top-8, 6, s.class)
	y := (top+bottom)/2 - float64(len(s.labels))*11 + 5
	for _, label := range s.labels {
		d.text(landsInX+14, y, label, s.labelClass, start)
		y += 22
	}
	d.text(landsInX+14, y, s.subtitle, "ts", start)
}

// findingsLoop draws the way back: a report's findings, with the scheduled workflows and the
// maintainer, start the next run in whichever row it belongs to.
func (d *drawing) findingsLoop(tops []float64, bottom, loopY float64) {
	const storeCentre = landsInX + landsInW/2
	d.pathArrow(solid, "M%v %vV%vH%v", storeCentre, bottom-4, loopY, startX+startWidth+2)
	d.text(storeCentre-8, loopY-8, "findings", "ts", end)
	d.rect(startX, loopY-34, startWidth, 68, 6, "box")
	d.text(startX+16, loopY-5, "What starts a run", "tb", start)
	d.text(startX+16, loopY+17, "findings, the release watch, the harvest reminder, you", "ts", start)
	d.path(solid, "M%v %vH%vV%v", startX, loopY, bracketX, tops[0]+rowHeight/2)
	d.text((startX+bracketX)/2.0, loopY-8, "starts the next skill", "ts", middle)
	for _, top := range tops {
		cy := top + rowHeight/2
		d.arrow(bracketX, cy, picksUpX-1, cy, solid)
	}
}
