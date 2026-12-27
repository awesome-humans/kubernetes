package diagram

import (
	"fmt"
	"html"
	"strings"
)

// Where a label sits against its position.
const (
	start  = "start"
	middle = "middle"
	end    = "end"
)

// How a line is drawn: solid for the usual path, dashed for a loop back.
const (
	solid  = "edge"
	dashed = "edge dash"
)

const arrowhead = ` marker-end="url(#ah)"`

// A drawing collects the SVG elements of one diagram.
type drawing struct {
	strings.Builder
}

func (d *drawing) rect(x, y, width, height, radius float64, class string) {
	fmt.Fprintf(d, `<rect x="%v" y="%v" width="%v" height="%v" rx="%v" class="%s"/>`, x, y, width, height, radius, class)
}

// accentEdge draws the coloured edge on the left of a box.
func (d *drawing) accentEdge(x, y, height float64, fill string) {
	fmt.Fprintf(d, `<rect x="%v" y="%v" width="4" height="%v" rx="2" fill="%s"/>`, x, y, height, fill)
}

func (d *drawing) diamond(cx, cy, half float64, class string) {
	fmt.Fprintf(d, `<path d="M%v %vL%v %vL%v %vL%v %vz" class="%s"/>`,
		cx, cy-half, cx+half, cy, cx, cy+half, cx-half, cy, class)
}

func (d *drawing) text(x, y float64, content, class, anchor string) {
	fmt.Fprintf(d, `<text x="%v" y="%v" class="%s" text-anchor="%s">%s</text>`, x, y, class, anchor, html.EscapeString(content))
}

// lines draws lines of text, vertically centred on y.
func (d *drawing) lines(x, y float64, items []string) {
	const step = 19
	y += 5 - float64(len(items)-1)*step/2
	for _, item := range items {
		d.text(x, y, item, "t", start)
		y += step
	}
}

func (d *drawing) line(x1, y1, x2, y2 float64) {
	d.segment(x1, y1, x2, y2, solid, "")
}

func (d *drawing) arrow(x1, y1, x2, y2 float64, edge string) {
	d.segment(x1, y1, x2, y2, edge, arrowhead)
}

func (d *drawing) segment(x1, y1, x2, y2 float64, edge, marker string) {
	fmt.Fprintf(d, `<line x1="%v" y1="%v" x2="%v" y2="%v" class="%s"%s/>`, x1, y1, x2, y2, edge, marker)
}

// path draws a path from SVG path data, whose verbs are filled from the coordinates.
func (d *drawing) path(edge, data string, coordinates ...any) {
	fmt.Fprintf(d, `<path d="%s" class="%s"/>`, fmt.Sprintf(data, coordinates...), edge)
}

func (d *drawing) pathArrow(edge, data string, coordinates ...any) {
	fmt.Fprintf(d, `<path d="%s" class="%s"%s/>`, fmt.Sprintf(data, coordinates...), edge, arrowhead)
}

// A node is a titled box with a subtitle, and a coloured edge on its left if accented names a colour.
type node struct {
	x, y, width, height         float64
	title, subtitle             string
	class, titleClass, accented string
}

func (d *drawing) node(n node) {
	d.rect(n.x, n.y, n.width, n.height, 8, n.class)
	if n.accented != "" {
		d.accentEdge(n.x, n.y, n.height, n.accented)
	}
	cy := n.y + n.height/2
	d.text(n.x+16, cy-4, n.title, n.titleClass, start)
	d.text(n.x+16, cy+17, n.subtitle, "ts", start)
}
