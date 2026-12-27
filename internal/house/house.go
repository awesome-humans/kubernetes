// Package house finds house opinions. A house opinion belongs to a house profile, and sits
// beside the sourced text it changes, never inside it (HOUSE-OPINIONS.md). In an opinion it's
// a block:
//
//	/// house | simon-mckenna
//
//	**House:** Set a CPU limit in every namespace that other teams share. …
//
//	///
//
// In a template it's a region between two comment lines:
//
//	# house:simon-mckenna begin
//	…
//	# house:simon-mckenna end
package house

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/awesome-humans/kubernetes/internal/markdown"
	"github.com/awesome-humans/kubernetes/internal/metadata"
)

const (
	// Prefix opens a house profile's ID in a sources list: house:simon-mckenna.
	Prefix = "house:"
	// Marking opens every house opinion, so grep can find it.
	Marking = "**House:**"
)

var (
	profileID    = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	blockOpening = regexp.MustCompile(`^/// house \|(.*)$`)
	regionMarker = regexp.MustCompile(`^\s*#\s*house:(\S+) (begin|end)\s*$`)
	// The sources field in frontmatter, with the lines a long list wraps onto.
	sourcesList = regexp.MustCompile(`(?m)^sources:.*(?:\n[ \t-].*)*`)
)

// Span is one house block or region. Start and End are the indexes of its opening and closing
// lines, counted from 0.
type Span struct {
	Profile    string
	Start, End int
	Marked     bool // Marked reports whether it contains Marking.
}

// Noun returns what a house opinion is in the file: a region in a template, or a block.
func Noun(name string) string {
	if isTemplate(name) {
		return "region"
	}
	return "block"
}

func isTemplate(name string) bool {
	return !strings.EqualFold(path.Ext(name), ".md")
}

// validProfile reports whether a profile ID is lowercase words joined by hyphens. "none" is
// reserved for the copy with no house opinions.
func validProfile(profile string) bool {
	return profile != "none" && profileID.MatchString(profile)
}

// An edge is a line that opens or closes a block or region. A block's closing line names no
// profile.
type edge struct {
	profile string
	opens   bool
}

// Spans returns the house blocks in an opinion, or the house regions in a template, in file
// order, and a finding for each malformed one.
func Spans(name, text string) (spans []Span, findings []string) {
	template := isTemplate(name)
	lines := strings.Split(text, "\n")
	report := func(index int, format string, args ...any) {
		findings = append(findings, fmt.Sprintf("%s:%d: %s", name, index+1, fmt.Sprintf(format, args...)))
	}

	open := false
	var current Span
	var fence markdown.Fence
	for i, line := range lines {
		// A fenced code block in an opinion can hold a /// line of its own, so a marker
		// counts only outside one. A template has no fences.
		if !template && fence.Contains(line) {
			continue
		}

		found, ok := edgeOf(line, template, open)
		switch {
		case !ok:
		case found.opens && open:
			report(i, "house:%s opens inside house:%s, which hasn't closed", found.profile, current.Profile)
		case found.opens:
			if !validProfile(found.profile) {
				report(i, "'%s' isn't a profile id: use lowercase words joined by hyphens, other than none", found.profile)
			}
			open = true
			current = Span{Profile: found.profile, Start: i}
		case !open:
			report(i, "a house %s closes, but none is open", Noun(name))
		case template && found.profile != current.Profile:
			report(i, "house:%s ends, but the open region is house:%s", found.profile, current.Profile)
		default:
			open = false
			current.End = i
			current.Marked = strings.Contains(strings.Join(lines[current.Start:i], "\n"), Marking)
			spans = append(spans, current)
		}
	}

	if open {
		report(current.Start, "house:%s never closes", current.Profile)
	}
	return spans, findings
}

func edgeOf(line string, template, open bool) (edge, bool) {
	if template {
		match := regionMarker.FindStringSubmatch(line)
		if match == nil {
			return edge{}, false
		}
		return edge{profile: match[1], opens: match[2] == "begin"}, true
	}
	if match := blockOpening.FindStringSubmatch(line); match != nil {
		return edge{profile: strings.TrimSpace(match[1]), opens: true}, true
	}
	// A bare /// outside a block isn't a house marker.
	return edge{}, open && strings.TrimRight(line, " \t") == "///"
}

// Profiles returns the valid profiles with a house block or region in the file, sorted, each
// once, and a finding for each malformed one.
func Profiles(name, text string) (profiles, findings []string) {
	spans, findings := Spans(name, text)
	for _, span := range spans {
		if validProfile(span.Profile) {
			profiles = append(profiles, span.Profile)
		}
	}
	slices.Sort(profiles)
	return slices.Compact(profiles), findings
}

// Copy returns the text with only the given profile's house opinions, or with none for "". A
// kept region loses its two marker lines, and the sources list loses every other profile, so a
// copy names only the house opinions it contains.
func Copy(name, text, profile string) string {
	template := isTemplate(name)
	lines := strings.Split(text, "\n")
	spans, _ := Spans(name, text)

	removed := map[string]bool{}
	// From the end, so that the indexes of earlier spans stay right.
	for _, span := range slices.Backward(spans) {
		if span.Profile == profile {
			if template {
				lines = slices.Delete(lines, span.End, span.End+1)
				lines = slices.Delete(lines, span.Start, span.Start+1)
			}
			continue
		}
		removed[Prefix+span.Profile] = true
		end := span.End + 1
		// A block takes the blank line after it, so that two don't meet where it was.
		if !template && end < len(lines) && lines[end] == "" {
			end++
		}
		lines = slices.Delete(lines, span.Start, end)
	}

	if len(removed) == 0 {
		return strings.Join(lines, "\n")
	}
	if template {
		lines[0] = withoutInHeader(lines[0], removed)
		return strings.Join(lines, "\n")
	}
	return withoutInFrontmatter(strings.Join(lines, "\n"), removed)
}

// without joins the IDs that aren't removed.
func without(ids []string, removed map[string]bool) string {
	return strings.Join(slices.DeleteFunc(ids, func(id string) bool { return removed[id] }), ", ")
}

func withoutInHeader(header string, removed map[string]bool) string {
	segments := strings.Split(header, "|")
	for i, segment := range segments {
		key, value, _ := strings.Cut(segment, ":")
		if strings.TrimSpace(key) != "sources" {
			continue
		}
		ids := metadata.Value{Kind: metadata.Text, Text: value}.IDs()
		segments[i] = " " + strings.TrimSpace("sources: "+without(ids, removed)) + " "
	}
	return strings.TrimRight(strings.Join(segments, "|"), " ")
}

// withoutInFrontmatter writes the list back on one line, however it was wrapped.
func withoutInFrontmatter(text string, removed map[string]bool) string {
	fields, err := metadata.ParseFrontmatter(text)
	if err != nil {
		return text
	}
	end := strings.Index(text, "\n---")
	list := sourcesList.ReplaceAllLiteralString(text[:end], "sources: ["+without(fields["sources"].IDs(), removed)+"]")
	return list + text[end:]
}
