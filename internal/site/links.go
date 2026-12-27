package site

import (
	"path"
	"regexp"
	"strings"

	"github.com/awesome-humans/kubernetes/internal/house"
	"github.com/awesome-humans/kubernetes/internal/markdown"
	"github.com/awesome-humans/kubernetes/internal/repo"
)

// The website stages each shared convention as a raw copy, so an agent that can fetch only the
// site can read it there.
const (
	conventionSource = "https://github.com/awesome-humans/website/blob/main/pages/conventions/"
	conventionCopies = siteURL + "raw/none/conventions/"
)

var (
	markdownLink = regexp.MustCompile(`\]\([^)\s]+\)`)
	// GitHub keeps a heading's trailing #, and Zensical reads it as a closing sequence.
	trailingHash = regexp.MustCompile(`^(#{1,6} .*[^\s\\#])(#+)$`)
)

// replaceLinks replaces the target of each Markdown link outside a fenced code block.
func replaceLinks(text string, replace func(target string) string) string {
	var fence markdown.Fence
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if fence.Contains(line) {
			continue
		}
		lines[i] = markdownLink.ReplaceAllStringFunc(line, func(link string) string {
			return "](" + replace(link[2:len(link)-1]) + ")"
		})
	}
	return strings.Join(lines, "\n")
}

func escapeTrailingHashes(text string) string {
	var fence markdown.Fence
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if fence.Contains(line) {
			continue
		}
		if match := trailingHash.FindStringSubmatch(line); match != nil {
			lines[i] = match[1] + strings.ReplaceAll(match[2], "#", `\#`)
		}
	}
	return strings.Join(lines, "\n")
}

func isExternal(target string) bool {
	return strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:")
}

// splitAnchor splits a link target into its path and its anchor, which keeps the #.
func splitAnchor(target string) (name, anchor string) {
	if i := strings.IndexByte(target, '#'); i >= 0 {
		return target[:i], target[i:]
	}
	return target, ""
}

// rewrite points every relative link in text, which comes from the file source, from the page on
// the site that shows it.
func (s *site) rewrite(source, text string, from page) string {
	return replaceLinks(escapeTrailingHashes(text), func(target string) string {
		return s.link(source, target, from)
	})
}

// link returns where a link in the file source points from a page. One that points nowhere is a
// finding.
func (s *site) link(source, target string, from page) string {
	if isExternal(target) {
		return target
	}
	name, anchor := splitAnchor(target)
	resolved := source
	if name != "" {
		resolved = path.Join(path.Dir(source), name)
	}

	switch p, ok := s.pages[resolved]; {
	case resolved == repo.Roster && anchor != "":
		return s.rosterLink(source, target, strings.TrimPrefix(anchor, "#"), from)
	case s.cutFromOverview(resolved, anchor):
		return github(resolved, false) + anchor
	case name == "":
		return target
	case ok:
		return p.from(from) + anchor
	case repo.IsFile(s.fsys, resolved):
		return github(resolved, false) + anchor
	case repo.IsDir(s.fsys, resolved):
		return github(resolved, true) + anchor
	default:
		s.report("%s: link to %s resolves to %s, which doesn't exist", source, target, resolved)
		return target
	}
}

// cutFromOverview reports whether a link is to a heading in README.md that the overview leaves out.
func (s *site) cutFromOverview(name, anchor string) bool {
	return name == repo.Readme && anchor != "" && !s.overviewAnchors[anchor]
}

// sourceLink links a source ID to its notes, or to the Citable table when it has none, and links
// a house profile to the house opinions.
func (s *site) sourceLink(name, id string) string {
	p := s.pages[name]
	if strings.HasPrefix(id, house.Prefix) {
		return "[" + id + "](" + s.pages[repo.HouseOpinions].from(p) + ")"
	}
	anchor := citableAnchor
	if heading, ok := s.roster.notes[id]; ok {
		anchor = slug(heading)
	}
	return "[" + id + "](" + s.rosterLink(name, id, anchor, p) + ")"
}

// absoluteLinks points every link in a raw copy at an absolute address, because the copy isn't
// served from where its file is. In a citation-free copy, a link to an opinion goes to that
// opinion's citation-free copy.
func (s *site) absoluteLinks(source, text, profile string, citationFree bool) string {
	return replaceLinks(text, func(target string) string {
		name, anchor := splitAnchor(target)
		if convention, ok := strings.CutPrefix(name, conventionSource); ok && isMarkdown(convention) {
			return conventionCopies + convention + ".txt" + anchor
		}
		if isExternal(target) || name == "" {
			return target
		}
		resolved := path.Join(path.Dir(source), name)
		_, hasPage := s.pages[resolved]
		switch isDir := repo.IsDir(s.fsys, resolved); {
		case s.cutFromOverview(resolved, anchor):
			return github(resolved, false) + anchor
		case isDir && !hasPage:
			return github(resolved, true) + anchor
		case !isDir && !repo.IsFile(s.fsys, resolved):
			return target // An example, such as opinions/<file>.md, names no file.
		case citationFree && isOpinion(resolved):
			return s.citationFreeURL(resolved, profile) + anchor
		default:
			return s.rawURL(resolved, profile) + anchor
		}
	})
}

// rawURL returns the address of the copy of a file that a profile reads. A file with a page and
// no copy, such as README.md, is that page, so an agent stays on the site.
func (s *site) rawURL(name, profile string) string {
	if _, ok := s.copied[name]; ok {
		return rawCopy(name, s.copyFor(name, profile)).url()
	}
	if p, ok := s.pages[name]; ok {
		return p.url()
	}
	return "https://raw.githubusercontent.com/" + repository + "/main/" + name
}

func (s *site) citationFreeURL(name, profile string) string {
	return citationFreeCopy(name, s.copyFor(name, profile)).url()
}

// copyFor returns the profile, or "" when the file has none of its house opinions, and so no
// copy of its own for it.
func (s *site) copyFor(name, profile string) string {
	for _, held := range s.copied[name] {
		if held == profile {
			return profile
		}
	}
	return ""
}
