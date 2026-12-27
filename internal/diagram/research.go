package diagram

const researchDescription = "Flow diagram: stage-research opens a pull request that saves research/<topic>.md; resolve-research then promotes it into the opinions and templates, " +
	"discards it, or promotes part of it, deleting the topic in the same pull request. A blocked remainder stays staged and goes back through resolve-research " +
	"once vet-source clears the source it waits on."

// research draws the lifecycle: stage-research saves a topic, and resolve-research promotes it,
// discards it, or promotes part of it. The topic sits below the skill that saves it, so the
// diagram is narrow enough for its text to stay legible in a README.
func research() string {
	const (
		centreY      = 182
		topicX       = 20
		topicWidth   = 232
		topicCentre  = topicX + topicWidth/2
		resolveX     = 340
		resolveHalf  = 38
		spineX       = 424
		outX         = 448
		outWidth     = 386
		outHeight    = 60
		outGap       = 16
		partialX     = outX + outWidth/2
		partialEndY  = centreY + outHeight + outGap + outHeight/2
		loopY        = 328
		vettedLabelX = (resolveX + partialX) / 2.0
	)
	d := &drawing{}

	d.node(node{
		x: topicX, y: 20, width: topicWidth, height: 64,
		title: "stage-research", subtitle: "cited, on research/<topic>",
		class: "box", titleClass: "tm",
	})
	d.arrow(topicCentre, 84, topicCentre, centreY-34, solid)
	d.text(topicCentre+12, centreY-60, "PR merges", "ts", start)
	d.node(node{
		x: topicX, y: centreY - 32, width: topicWidth, height: 64,
		title: "research/<topic>.md", subtitle: "on record, unresolved",
		class: "store", titleClass: "tm",
	})

	d.arrow(topicX+topicWidth, centreY, resolveX-resolveHalf-2, centreY, solid)
	d.diamond(resolveX, centreY, resolveHalf, "decision")
	d.text(resolveX, centreY-resolveHalf-14, "resolve-research", "tm", middle)
	d.text(resolveX, centreY+4, "own PR", "ts", middle)
	d.line(resolveX+resolveHalf, centreY, spineX, centreY)

	// Promoting is the outcome the work aims for, so it alone is accented.
	outcomes := []node{
		{title: "Promote", subtitle: "opinions and templates updated, topic deleted", class: "box", accented: "var(--accent)"},
		{title: "Discard", subtitle: "nothing woven, topic deleted", class: "ext"},
		{title: "Partial promotion", subtitle: "the rest woven, the blocked remainder stays staged", class: "ext"},
	}
	top := float64(centreY - outHeight - outGap - outHeight/2)
	for _, outcome := range outcomes {
		d.pathArrow(solid, "M%v %vV%vH%v", spineX, centreY, top+outHeight/2, outX-2)
		outcome.x, outcome.y, outcome.width, outcome.height = outX, top, outWidth, outHeight
		outcome.titleClass = "tb"
		d.node(outcome)
		top += outHeight + outGap
	}

	// The remainder waits for vet-source, then goes round again.
	d.pathArrow(dashed, "M%v %vV%vH%vV%v", partialX, partialEndY, loopY, resolveX, centreY+resolveHalf+2)
	d.text(vettedLabelX, loopY-8, "once vet-source clears its source", "ts", middle)

	return document(outX+outWidth+20, loopY+28, "Research lifecycle", researchDescription, d)
}
