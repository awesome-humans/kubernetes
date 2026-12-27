package diagram

import "github.com/awesome-humans/kubernetes/internal/roster"

const standingDescription = "Flow diagram: vet-source sorts a candidate source into citable, with two years of writing and all four criteria; the watch list, under two years or dormant; " +
	"or declined. A citable source is unmarked, marked Corroborate and never the only citation on a claim, or marked Discovery-only and never cited. " +
	"Citable and watch-listed sources go back through vet-source when they go dormant, drop in quality, or clear a blocker."

// Each marking a citable source can have, and what it lets a citation rest on.
var markings = []struct{ marking, rule string }{
	{"unmarked", "may support a claim alone"},
	{roster.Corroborate, "cited, never as the only source on a claim"},
	{roster.DiscoveryOnly, "never cited, only followed to its primary source"},
}

// standing draws how vet-source sorts a candidate source, what each marking lets a citation rest
// on, and the way back for a source whose standing changes. The boxes leave room for DejaVu
// Sans, the widest fallback a reader without IBM Plex sees.
func standing() string {
	const (
		candidateX    = 20
		candidateY    = 20
		vetX          = 136
		vetY          = 196
		vetHalf       = 38
		spineX        = 276
		outX          = 508
		outWidth      = 416
		outRight      = outX + outWidth
		chipHeight    = 52
		chipGap       = 8
		citableY      = 20
		citableHeight = 64 + 3*(chipHeight+chipGap) + 8
		watchY        = citableY + citableHeight + 24
		declinedY     = watchY + 84
		loopX         = 1066
		loopY         = declinedY + 60 + 36
	)
	d := &drawing{}

	d.node(node{
		x: candidateX, y: candidateY, width: 232, height: 64,
		title: "Candidate source", subtitle: "blog, docs, book, newsletter",
		class: "box", titleClass: "tb",
	})
	d.arrow(vetX, candidateY+64, vetX, vetY-vetHalf-2, solid)
	d.diamond(vetX, vetY, vetHalf, "decision")
	d.text(vetX+12, candidateY+104, "vet-source", "tm", start)
	d.text(vetX, vetY+4, "criteria", "ts", middle)
	d.line(vetX+vetHalf, vetY, spineX, vetY)

	d.rect(outX, citableY, outWidth, citableHeight, 8, "box")
	d.accentEdge(outX, citableY, citableHeight, "var(--accent)")
	d.text(outX+16, citableY+27, "Citable", "tb", start)
	d.text(outX+16, citableY+48, "quotable in opinions and templates, within its marking", "ts", start)
	top := float64(citableY + 64)
	for _, m := range markings {
		d.rect(outX+16, top, outWidth-32, chipHeight, 6, "chip")
		d.text(outX+28, top+22, m.marking, "tm", start)
		d.text(outX+28, top+42, m.rule, "ts", start)
		top += chipHeight + chipGap
	}

	for _, other := range []node{
		{y: watchY, title: "Watch list", subtitle: "leads only, never cited"},
		{y: declinedY, title: "Declined", subtitle: "off the roster, the decision logged"},
	} {
		other.x, other.width, other.height = outX, outWidth, 60
		other.class, other.titleClass = "ext", "tb"
		d.node(other)
	}

	for _, branch := range []struct {
		y     float64
		label string
	}{
		{citableY + 32, "two years and all four criteria"},
		{watchY + 30, "under two years, or dormant"},
		{declinedY + 30, "otherwise"},
	} {
		d.pathArrow(solid, "M%v %vV%vH%v", spineX, vetY, branch.y, outX-2)
		d.text(spineX+12, branch.y-8, branch.label, "ts", start)
	}

	// Citable and watch-listed sources share one way back.
	d.path(dashed, "M%v %vH%vV%v", outRight, citableY+32, loopX, loopY)
	d.path(dashed, "M%v %vH%v", outRight, watchY+30, loopX)
	d.pathArrow(dashed, "M%v %vH%vV%v", loopX, loopY, vetX, vetY+vetHalf+2)
	d.text(outRight+10, citableY+24, "dormant, weaker", "ts", start)
	d.text(outRight+10, watchY+22, "blocker clears", "ts", start)
	d.text((vetX+loopX)/2.0, loopY-8, "re-vetted: standing is never permanent", "ts", middle)

	return document(loopX+20, loopY+28, "Source standing", standingDescription, d)
}
