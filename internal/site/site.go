// Package site stages the /kubernetes/ pages of awesome-humans.net, to the staging contract in
// awesome-humans/website's README.md. Everything is generated from this repository's own files,
// so the site never holds a second copy to drift (agents/site.md).
//
// Every page is rendered in memory first, and only a run with no findings writes anything.
//
// A missing directory stops the run. An empty one gets no page and no navigation, because
// research/ empties whenever its last topic is resolved. The validators report an empty
// opinions/, templates/, or skills/.
package site

import (
	"cmp"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/awesome-humans/kubernetes/internal/house"
	"github.com/awesome-humans/kubernetes/internal/repo"
)

const (
	ecosystem     = "kubernetes"
	ecosystemName = "Kubernetes"
	repository    = "awesome-humans/kubernetes"
	siteURL       = "https://awesome-humans.net/"
	schemaURL     = "https://raw.githubusercontent.com/awesome-humans/website/main/schemas/"
)

var (
	// A bullet in README.md's Scope list: - **[Title](opinions/file.md):** summary.
	scopeBullet = regexp.MustCompile(`(?m)^- \*\*\[([^\]]+)\]\((opinions/[^)]+)\):\*\*(.*)$`)
	// A row in README.md's skills table: | [`name`](skills/name/SKILL.md) | purpose |.
	skillRow = regexp.MustCompile("(?m)^\\| \\[`([^`]+)`\\]\\(skills/[^)]+\\)\\s*\\|\\s*(.*?)\\s*\\|$")
	title    = regexp.MustCompile(`(?m)^# (.+)$`)
)

// An entry is an opinion in README.md's Scope list, a skill in its table, or a research topic.
type entry struct {
	path, title, summary string
}

// A file is one staged file, and what it was made from.
type file struct {
	source, content string
}

// A site holds what the repository's files say, then the pages rendered from them.
type site struct {
	fsys  fs.FS
	today time.Time

	text      map[string]string // Every file the site reads, by path.
	opinions  []string
	templates []string
	diagrams  []string
	scope     []entry
	skills    []entry
	research  []entry

	// Where each repository file lands. A link to any other file goes to GitHub.
	pages map[string]page
	// The files with a copy under raw/, and the profiles whose house opinions each one holds.
	copied map[string][]string
	roster rosterPages
	// README.md up to its layout section, and the anchors of the headings in it.
	overview        string
	overviewAnchors map[string]bool

	files    map[page]file
	findings []string
}

// Build stages the site into out/kubernetes/. If it returns findings, or an error, it leaves
// the last output as it was. An opinion's age is counted to today.
func Build(fsys fs.FS, out string, today time.Time) (findings []string, err error) {
	s := &site{
		fsys:   fsys,
		today:  today,
		text:   map[string]string{},
		pages:  map[string]page{},
		copied: map[string][]string{},
		files:  map[page]file{},
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	s.mapPages()
	s.cutOverview()
	s.splitRoster()

	s.renderDiagrams()
	s.renderRoster()
	s.renderOverview()
	s.renderHouseOpinions()
	s.renderOpinions()
	s.renderTemplates()
	s.renderResearch()
	s.renderSkills()
	s.renderCopies()
	s.renderLLMs()
	s.renderNav()
	s.renderSources()

	if len(s.findings) > 0 {
		return s.findings, nil
	}
	return nil, publish(out, s.files)
}

func (s *site) report(format string, args ...any) {
	s.findings = append(s.findings, fmt.Sprintf(format, args...))
}

// write stages a page made from source. Two sources that land on one page are a finding, because
// the second would replace the first.
func (s *site) write(p page, source, content string) {
	if other, ok := s.files[p]; ok {
		s.report("%s and %s both land on %s; rename one of them", other.source, source, p)
		return
	}
	s.files[p] = file{source, content}
}

// load reads every file the site is made from.
func (s *site) load() error {
	var err error
	if s.opinions, err = repo.Opinions(s.fsys); err != nil {
		return err
	}
	if s.templates, err = repo.Templates(s.fsys); err != nil {
		return err
	}
	slices.SortFunc(s.templates, byLowerCase)
	if s.diagrams, err = repo.FilesIn(s.fsys, repo.DiagramsDir, ".svg"); err != nil {
		return err
	}
	// The skills come from README.md's table, so this only checks that skills/ is there.
	if _, err := repo.Skills(s.fsys); err != nil {
		return err
	}
	research, err := repo.Research(s.fsys)
	if err != nil {
		return err
	}
	agents, err := repo.FilesIn(s.fsys, repo.AgentsDir, ".md")
	if err != nil {
		return err
	}
	if err := s.read(repo.Readme, repo.HouseOpinions, repo.AgentInstructions); err != nil {
		return err
	}
	if err := s.read(slices.Concat(s.opinions, s.templates, s.diagrams, research, agents)...); err != nil {
		return err
	}
	if repo.IsFile(s.fsys, repo.Roster) {
		if err := s.read(repo.Roster); err != nil {
			return err
		}
		s.copied[repo.Roster] = nil
	}

	for _, match := range scopeBullet.FindAllStringSubmatch(s.text[repo.Readme], -1) {
		s.scope = append(s.scope, entry{path: match[2], title: match[1], summary: strings.TrimSpace(match[3])})
	}
	for _, match := range skillRow.FindAllStringSubmatch(s.text[repo.Readme], -1) {
		skill := entry{path: path.Join(repo.SkillsDir, match[1], "SKILL.md"), title: match[1], summary: match[2]}
		if !repo.IsFile(s.fsys, skill.path) {
			s.report("%s: the skills table lists %s, but %s doesn't exist", repo.Readme, skill.title, skill.path)
			continue
		}
		if err := s.read(skill.path); err != nil {
			return err
		}
		s.skills = append(s.skills, skill)
		s.copied[skill.path] = nil
	}
	s.loadResearch(research)

	for _, name := range slices.Concat(agents, []string{repo.HouseOpinions, repo.AgentInstructions}) {
		s.copied[name] = nil
	}
	for _, name := range slices.Concat(s.opinions, s.templates) {
		profiles, findings := house.Profiles(name, s.text[name])
		s.copied[name] = profiles
		s.findings = append(s.findings, findings...)
	}
	return nil
}

func (s *site) read(names ...string) error {
	for _, name := range names {
		text, err := repo.Read(s.fsys, name)
		if err != nil {
			return err
		}
		s.text[name] = text
	}
	return nil
}

// loadResearch lists the topics by title. Resolving a topic deletes it, so every one is open.
func (s *site) loadResearch(names []string) {
	for _, name := range names {
		match := title.FindStringSubmatch(s.text[name])
		if match == nil {
			s.report("%s: no '# ' title", name)
			continue
		}
		s.research = append(s.research, entry{path: name, title: match[1]})
	}
	slices.SortFunc(s.research, func(a, b entry) int { return byLowerCase(a.title, b.title) })
}

func (s *site) mapPages() {
	s.pages[repo.Readme] = "index.md"
	s.pages[repo.HouseOpinions] = "house-opinions.md"
	if _, ok := s.text[repo.Roster]; ok {
		s.pages[repo.Roster] = rosterOverview
	}
	for _, name := range s.diagrams {
		s.pages[name] = page(name)
	}
	for _, name := range s.opinions {
		s.pages[repo.OpinionsDir] = "opinions/index.md"
		s.pages[name] = page(name)
	}
	for _, name := range s.templates {
		s.pages[repo.TemplatesDir] = "templates/index.md"
		s.pages[name] = templatePage(name)
	}
	for _, topic := range s.research {
		s.pages[repo.ResearchDir] = "research/index.md"
		s.pages[topic.path] = page(topic.path)
	}
	for _, skill := range s.skills {
		p := page("skills/" + skill.title + ".md")
		s.pages[repo.SkillsDir] = "skills/index.md"
		s.pages[skill.path] = p
		s.pages[path.Dir(skill.path)] = p
	}
}

func byLowerCase(a, b string) int {
	return cmp.Compare(strings.ToLower(a), strings.ToLower(b))
}
