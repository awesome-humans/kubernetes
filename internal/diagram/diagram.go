// Package diagram draws the repository's diagrams as SVG: the maintenance pipeline, how a
// source gains and loses its standing, and the research lifecycle. The output is committed, and
// CI redraws it and fails on any difference.
//
// Each diagram has a file, with its data at the top and the drawing below. The colours and fonts
// are the Awesome Humans design system's, so the diagrams match awesome-humans.net, and they
// follow the reader's light or dark preference. Each diagram paints its own background, because
// GitHub can show a README in a theme other than the operating system's.
package diagram

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
)

// Export draws every diagram into dir.
func Export(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("can't create the diagrams directory: %w", err)
	}
	for name, svg := range diagrams() {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(svg), 0o644); err != nil {
			return fmt.Errorf("can't write a diagram: %w", err)
		}
	}
	return nil
}

func diagrams() map[string]string {
	return map[string]string{
		"maintenance-pipeline.svg": pipeline(),
		"source-standing.svg":      standing(),
		"research-lifecycle.svg":   research(),
	}
}

// The design system's colours. The website's DESIGN.md sets their rules, and its
// pages/stylesheets/awesome-humans.css holds each value, so copy a changed one from there. The
// Kubernetes accent stays out, because the site shows an ecosystem's accent in four places, and
// a diagram isn't one.
const (
	light = `--bg: #ffffff; --surface: #f6f7f8; --band: #eef0f2; --fg: #0d1117; --muted: #5b6572; --line: #e3e6ea;
  --accent: #087d4e; --human: #9a6100; --auto: #087d4e;
  --sources: #017b80; --research: #6d7123; --opinions: #955080; --reports: #8253ac;`
	dark = `--bg: #0d1117; --surface: #151a21; --band: #1c232c; --fg: #e8ecf0; --muted: #8b95a1; --line: #2a323c;
  --accent: #3dd392; --human: #f2c14e; --auto: #3dd392;
  --sources: #6ac9ce; --research: #b9be71; --opinions: #e79bce; --reports: #c9a5e9;`
)

// An SVG shown as an image can't load a web font, so most readers see a fallback after IBM Plex.
// Each family is literal, and apart from its size and weight, because a browser that rejects a
// custom property or the shorthand drops the whole declaration, and its default font is too wide
// for the layout. system-ui is out because privacy-hardened browsers restrict it.
const fonts = `.t, .tb, .ts, .gate-t, .check-t { font-family: "IBM Plex Sans", "Segoe UI", "Noto Sans", "DejaVu Sans", "Helvetica Neue", Arial, sans-serif; }
.tm, .th { font-family: "IBM Plex Mono", "Cascadia Mono", Consolas, "Noto Sans Mono", "DejaVu Sans Mono", Menlo, monospace; }
`

const classes = `.bg { fill: var(--bg); }
.box { fill: var(--surface); stroke: var(--line); stroke-width: 1.2; }
.chip { fill: var(--band); stroke: none; }
.ext { fill: var(--band); stroke: var(--muted); stroke-width: 1.2; }
.store { fill: var(--band); stroke: var(--line); stroke-width: 1.2; }
.t { fill: var(--fg); font-weight: 500; font-size: 16px; }
.tb { fill: var(--fg); font-weight: 600; font-size: 16px; }
.tm { fill: var(--fg); font-weight: 600; font-size: 15px; }
.ts { fill: var(--muted); font-weight: 400; font-size: 14px; }
.th { fill: var(--muted); font-weight: 600; font-size: 13px; letter-spacing: .08em; text-transform: uppercase; }
.edge { stroke: var(--muted); stroke-width: 1.4; fill: none; }
.edge.dash { stroke-dasharray: 4 4; }
.arrowhead { fill: var(--muted); }
.gate { fill: var(--surface); stroke: var(--human); stroke-width: 2; }
.gate-t { fill: var(--human); font-weight: 600; font-size: 14px; }
.check { fill: var(--surface); stroke: var(--auto); stroke-width: 2; }
.check-t { fill: var(--auto); font-weight: 600; font-size: 14px; }
.decision { fill: var(--surface); stroke: var(--accent); stroke-width: 2; }`

const marker = `<defs><marker id="ah" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path class="arrowhead" d="M0 0L10 5L0 10z"/></marker></defs>`

// document wraps a drawing in an accessible SVG document, with its styles and background.
func document(width, height float64, title, description string, body *drawing) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<svg role="img" aria-labelledby="title desc" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %v %v"><title id="title">%s</title><desc id="desc">%s</desc><style>
svg { %s }
@media (prefers-color-scheme: dark) { svg { %s } }

%s%s

</style>%s<rect width="%v" height="%v" rx="10" class="bg"/>%s</svg>
`, width, height, html.EscapeString(title), html.EscapeString(description), light, dark, fonts, classes, marker, width, height, body)
}
