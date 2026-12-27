package check

import (
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"github.com/awesome-humans/kubernetes/internal/repo"
)

const (
	scopeHeading  = "Scope"
	layoutHeading = "Repository layout"
	skillsHeading = "Maintenance via skills"
)

var (
	sectionHeading = regexp.MustCompile(`(?m)^## (.*)$`)
	// An inline link to an opinion, with an optional #anchor and "title".
	inlineLink = regexp.MustCompile(`\]\(\s*(opinions/[\w.-]+\.md)(?:#[^)\s]*)?(?:\s+"[^"]*")?\s*\)`)
	// A reference-style link definition: [label]: opinions/x.md
	referenceLink = regexp.MustCompile(`(?m)^\s*\[[^\]]+\]:\s*(opinions/[\w.-]+\.md)`)
	// A Scope bullet's bold title: group 1 when it's a link, and group 2 when it's plain text.
	scopeBullet  = regexp.MustCompile(`(?m)^- \*\*(?:\[([^\]]+)\]|([^*]+?):?\*\*)`)
	treeNode     = regexp.MustCompile(`^[├└]── (\S+)`)
	markdownFile = regexp.MustCompile(`[\w.-]+\.md`)
	// A table's first cell is a skill's name in backticks, bare or linked.
	tableID = regexp.MustCompile("^(?:\\[\\s*)?`([\\w.-]+)`(?:\\s*\\]\\([^)]*\\))?$")
)

// ReadmeIndex checks that README.md lists every opinion and skill, in order, and lists nothing
// that doesn't exist. Each list is needed only once the directory it covers exists.
func ReadmeIndex(fsys fs.FS) (Report, error) {
	report := Report{Failure: "README index validation failed:"}
	readme, err := repo.Read(fsys, repo.Readme)
	if err != nil {
		return Report{}, err
	}
	opinions, err := repo.Opinions(fsys)
	if err != nil {
		return Report{}, err
	}
	skills, err := repo.Skills(fsys)
	if err != nil {
		return Report{}, err
	}
	report.addIfEmpty(fsys, repo.OpinionsDir, "markdown files", opinions)
	report.addIfEmpty(fsys, repo.SkillsDir, "skill directories", skills)

	indexes := []struct {
		heading, dir string
		check        func(body string)
	}{
		{scopeHeading, repo.OpinionsDir, func(body string) { report.checkScope(body, opinions) }},
		{layoutHeading, repo.OpinionsDir, func(body string) { report.checkLayout(body, opinions) }},
		{skillsHeading, repo.SkillsDir, func(body string) { report.checkSkills(body, skills) }},
	}
	for _, index := range indexes {
		if body, ok := sectionOf(readme, index.heading); ok {
			index.check(body)
		} else if repo.IsDir(fsys, index.dir) {
			report.add("README.md: '## %s' section not found: its index check can't run", index.heading)
		}
	}

	report.Summary = fmt.Sprintf("README indexes all %d opinion files and %d skills, in order, with no stale entries.", len(opinions), len(skills))
	return report, nil
}

func (r *Report) checkScope(scope string, opinions []string) {
	var linked []string
	for _, pattern := range []*regexp.Regexp{inlineLink, referenceLink} {
		for _, match := range pattern.FindAllStringSubmatch(scope, -1) {
			linked = append(linked, match[1])
		}
	}
	for _, name := range missingFrom(linked, opinions) {
		r.add("README.md: Scope has no bullet linking to %s: add one when adding an opinion", name)
	}
	for _, name := range missingFrom(opinions, linked) {
		r.add("README.md: Scope links to %s, which no longer exists: drop or repoint the bullet", name)
	}

	// Linked bullets are sorted by title, ignoring case. An unlinked one summarises the files
	// above it, so it stays last.
	previous, unlinked := "", ""
	for _, match := range scopeBullet.FindAllStringSubmatch(scope, -1) {
		title := match[1]
		if title == "" {
			if unlinked == "" {
				unlinked = match[2]
			}
			continue
		}
		if unlinked != "" {
			r.add("README.md: Scope bullet '%s' follows the unlinked '%s' bullet: unlinked bullets stay last", title, unlinked)
		} else if strings.ToLower(previous) > strings.ToLower(title) {
			r.add("README.md: Scope isn't sorted by title: '%s' follows '%s'", title, previous)
		}
		previous = title
	}
}

func (r *Report) checkLayout(layout string, opinions []string) {
	names := make([]string, len(opinions))
	for i, name := range opinions {
		names[i] = path.Base(name)
	}
	listed := treeOpinions(layout)
	if len(listed) == 0 && len(names) > 0 {
		r.add("README.md: Repository layout tree lists nothing under `%s/`", repo.OpinionsDir)
		return
	}
	for _, name := range missingFrom(listed, names) {
		r.add("README.md: Repository layout tree doesn't list %s/%s", repo.OpinionsDir, name)
	}
	for _, name := range missingFrom(names, listed) {
		r.add("README.md: Repository layout tree lists %s/%s, which no longer exists", repo.OpinionsDir, name)
	}
	for i := 1; i < len(listed); i++ {
		if listed[i-1] > listed[i] {
			r.add("README.md: Repository layout tree isn't sorted under `%s/`: %s follows %s", repo.OpinionsDir, listed[i], listed[i-1])
		}
	}
}

func (r *Report) checkSkills(section string, skills []string) {
	rows := tableIDs(section)
	if len(rows) == 0 && len(skills) > 0 {
		r.add("README.md: no skill rows parsed from the '%s' table", skillsHeading)
		return
	}
	for _, name := range missingFrom(rows, skills) {
		r.add("README.md: '%s' table has no row for `%s`", skillsHeading, name)
	}
	for _, name := range missingFrom(skills, rows) {
		r.add("README.md: '%s' table has a row for `%s`, which isn't a skill directory", skillsHeading, name)
	}
	for i := 1; i < len(rows); i++ {
		if rows[i-1] > rows[i] {
			r.add("README.md: '%s' table isn't sorted by skill name: `%s` follows `%s`", skillsHeading, rows[i], rows[i-1])
		}
	}
}

// sectionOf returns the body of a level-2 section, up to the next level-2 heading.
func sectionOf(text, heading string) (string, bool) {
	matches := sectionHeading.FindAllStringSubmatchIndex(text, -1)
	for i, match := range matches {
		if strings.TrimSpace(text[match[2]:match[3]]) != heading {
			continue
		}
		end := len(text)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		return text[match[1]:end], true
	}
	return "", false
}

// treeOpinions returns the files under the layout tree's opinions/ node, in tree order.
func treeOpinions(layout string) []string {
	var listed []string
	inside := false
	for line := range strings.SplitSeq(layout, "\n") {
		if match := treeNode.FindStringSubmatch(line); match != nil {
			inside = match[1] == repo.OpinionsDir+"/"
		} else if strings.HasPrefix(line, "```") {
			inside = false
		} else if inside {
			if name := markdownFile.FindString(line); name != "" {
				listed = append(listed, name)
			}
		}
	}
	return listed
}

// tableIDs returns the names in the first cell of each table row, in table order.
func tableIDs(section string) []string {
	var ids []string
	for line := range strings.SplitSeq(section, "\n") {
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cell, _, _ := strings.Cut(strings.Trim(strings.TrimSpace(line), "|"), "|")
		if match := tableID.FindStringSubmatch(strings.TrimSpace(cell)); match != nil {
			ids = append(ids, match[1])
		}
	}
	return ids
}
