package site

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/awesome-humans/kubernetes/internal/citation"
	"github.com/awesome-humans/kubernetes/internal/house"
	"github.com/awesome-humans/kubernetes/internal/metadata"
	"github.com/awesome-humans/kubernetes/internal/repo"
)

// maxReviewAge is how many days after its last review an opinion turns stale. It's the tolerance
// that audit-freshness uses.
const maxReviewAge = 180

func (s *site) renderDiagrams() {
	for _, name := range s.diagrams {
		s.write(s.pages[name], name, s.text[name])
	}
}

// cutOverview takes README.md up to its layout section, where it turns to the repository.
func (s *site) cutOverview() {
	overview, _, ok := strings.Cut(s.text[repo.Readme], "\n## Repository layout")
	if !ok {
		s.report("%s: no '## Repository layout' section to end the overview at", repo.Readme)
	}
	s.overview = overview + "\n"
	s.overviewAnchors = map[string]bool{}
	for _, match := range anchorSource.FindAllStringSubmatch(s.overview, -1) {
		s.overviewAnchors["#"+slug(match[2])] = true
	}
}

func (s *site) renderOverview() {
	p := s.pages[repo.Readme]
	s.write(p, repo.Readme, s.rewrite(repo.Readme, s.overview, p))
}

func (s *site) renderHouseOpinions() {
	p := s.pages[repo.HouseOpinions]
	s.write(p, repo.HouseOpinions, s.rewrite(repo.HouseOpinions, s.text[repo.HouseOpinions], p))
}

func (s *site) renderOpinions() {
	if len(s.opinions) == 0 {
		return
	}
	for _, name := range s.opinions {
		s.renderWithMeta(name, true, "")
	}

	var index strings.Builder
	index.WriteString("# Opinions\n\nOne topic per page. Each opinion says whether it's for people deploying apps or people running clusters. It states its recommendation first, then the rationale, then its sources, and targets the latest stable Kubernetes minor version.\n\n")
	for _, opinion := range s.scope {
		fmt.Fprintf(&index, "- **[%s](%s):** %s\n", opinion.title, path.Base(opinion.path), opinion.summary)
	}
	s.write(s.pages[repo.OpinionsDir], "the opinions overview", index.String())
}

// renderResearch stages the open topics. llms.txt leaves them out, so agents follow only the
// opinions.
func (s *site) renderResearch() {
	if len(s.research) == 0 {
		return
	}
	lead := "**Unresolved research.** This topic is evidence that `stage-research` gathered, waiting on `resolve-research`. It isn't an opinion, and it can cite unvetted material."
	if len(s.opinions) > 0 {
		lead += " Follow the [opinions](../opinions/index.md) instead."
	}
	var index strings.Builder
	index.WriteString("# Research\n\nTopics under research: the evidence `stage-research` gathered, before `resolve-research` decides what becomes an opinion. Resolving a topic deletes it, so every topic here is still open. None of it is guidance yet.\n\n")
	for _, topic := range s.research {
		s.renderWithMeta(topic.path, false, lead)
		fmt.Fprintf(&index, "- [%s](%s)\n", topic.title, path.Base(topic.path))
	}
	s.write(s.pages[repo.ResearchDir], "the research overview", index.String())
}

// renderWithMeta stages an opinion or a research topic, with its metadata under the title in the
// form the staging contract sets, then the lead, if any.
func (s *site) renderWithMeta(name string, showFreshness bool, lead string) {
	text := s.text[name]
	fields, err := metadata.ParseFrontmatter(text)
	if err != nil {
		s.report("%s: %v", name, err)
		return
	}
	reviewed, err := time.Parse(time.DateOnly, fields["last-reviewed"].Text)
	if err != nil {
		s.report("%s: last-reviewed isn't a YYYY-MM-DD date", name)
		return
	}

	p := s.pages[name]
	staged := s.rewrite(name, text, p)
	heading := title.FindStringIndex(staged)
	if heading == nil {
		s.report("%s: no '# ' title to put the metadata under", name)
		return
	}
	date := reviewed.Format(time.DateOnly)
	if showFreshness {
		state := "fresh"
		if days := int(s.today.Sub(reviewed).Hours() / 24); days > maxReviewAge {
			state = "stale"
		}
		date += fmt.Sprintf(` <span class="ah-chip ah-chip--%[1]s ah-chip--dot">%[1]s</span>`, state)
	}
	if lead != "" {
		lead = "\n\n" + lead
	}
	s.write(p, name, staged[:heading[1]]+"\n\n"+
		metaItem("Targets", targetChips(fields["targets"].IDs()))+
		metaItem("Last reviewed", date)+
		metaItem("Sources", s.sourceChips(name, fields["sources"].IDs()))+
		"\n{ .ah-meta }"+lead+staged[heading[1]:])
}

func metaItem(label, value string) string {
	return `<span class="ah-meta__item"><span class="ah-label">` + label + `</span> ` + value + `</span>`
}

func targetChips(targets []string) string {
	chips := make([]string, len(targets))
	for i, target := range targets {
		chips[i] = "`" + target + "`"
	}
	return strings.Join(chips, " ")
}

func (s *site) sourceChips(name string, ids []string) string {
	chips := make([]string, len(ids))
	for i, id := range ids {
		attribute := ""
		// The site shows a profile's chip only with its blocks.
		if profile, ok := strings.CutPrefix(id, house.Prefix); ok {
			attribute = ` data-house="` + profile + `"`
		}
		chips[i] = s.sourceLink(name, id) + "{ .ah-chip" + attribute + " }"
	}
	return strings.Join(chips, " ")
}

func (s *site) renderTemplates() {
	if len(s.templates) == 0 {
		return
	}
	// Sorted ignoring case, a directory's files can sit apart, so group them first.
	var dirs []string
	members := map[string][]string{}
	for _, name := range s.templates {
		dir := path.Dir(name)
		if members[dir] == nil {
			dirs = append(dirs, dir)
		}
		members[dir] = append(members[dir], name)
		s.renderTemplate(name)
	}

	index := s.pages[repo.TemplatesDir]
	var list strings.Builder
	list.WriteString("# Templates\n\nCopy-paste-ready files that encode the opinions. Copy one, remove its header, and trim it, instead of writing your own from scratch. Each one opens with a comment header that gives its targets, review date, and sources, except a JSON file, which can't hold a comment.\n")
	for _, dir := range dirs {
		fmt.Fprintf(&list, "\n## `%s/`\n\n", dir)
		for _, name := range members[dir] {
			fmt.Fprintf(&list, "- [`%s`](%s)\n", path.Base(name), s.pages[name].from(index))
		}
	}
	s.write(index, "the templates overview", list.String())
}

// renderTemplate stages a template's page: its copy with no house opinions, and each profile's
// copy in a house block below it.
func (s *site) renderTemplate(name string) {
	p := s.pages[name]
	text := s.text[name]
	fence := strings.Repeat("`", max(3, longestBacktickRun(text)+1))
	code := func(profile string) string {
		return fence + language(name) + "\n" + strings.TrimRight(house.Copy(name, text, profile), "\n") + "\n" + fence + "\n"
	}

	var out strings.Builder
	fmt.Fprintf(&out, "# `%s`\n\n%s\n\n%s", templateTitle(name), s.fileLinks(name), code(""))
	for _, profile := range s.copied[name] {
		fmt.Fprintf(&out, "\n/// house | %s\n\n%s With this house profile, the file reads:\n\n%s\n///\n", profile, house.Marking, code(profile))
	}
	s.write(p, name, out.String())
}

// templateTitle returns a template's path under templates/. A name alone isn't enough, because
// every Kustomize directory has a kustomization.yaml.
func templateTitle(name string) string {
	return strings.TrimPrefix(name, repo.TemplatesDir+"/")
}

// fileLinks links a page to its file on GitHub, and to its raw copy.
func (s *site) fileLinks(name string) string {
	return fmt.Sprintf("[View on GitHub](%s) · [Raw](%s)", github(name, false), rawCopy(name, "").from(s.pages[name]))
}

func longestBacktickRun(text string) int {
	longest, run := 0, 0
	for _, r := range text {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return longest
}

func (s *site) renderSkills() {
	if len(s.skills) == 0 {
		return
	}
	var index strings.Builder
	fmt.Fprintf(&index, "# Skills\n\nAgent skills that apply the opinions in a project, check a project against them, and keep them current. They follow the [Agent Skills specification](https://agentskills.io/specification), so any compliant agent can run them. To use `follow-opinions`, `research-topic`, or `review-project` in your own project, install them, as [Usage](../index.md#usage) shows. To run one of the others, clone the repository and ask your agent for the skill by name. If your agent only discovers skills in a directory of its own, see [AGENTS.md: Skills](%s#skills).\n\n", github(repo.AgentInstructions, false))
	index.WriteString("`follow-opinions` applies the opinions while your agent writes manifests in your own project, `review-project` checks that project, and `research-topic` answers a Kubernetes question from the opinions and their sources. The others maintain this repository.\n\n| Skill | Purpose |\n| --- | --- |\n")
	for _, skill := range s.skills {
		fmt.Fprintf(&index, "| [`%[1]s`](%[1]s.md) | %[2]s |\n", skill.title, skill.summary)

		_, body, ok := strings.Cut(strings.TrimPrefix(s.text[skill.path], "---\n"), "\n---\n")
		if !ok {
			s.report("%s: no frontmatter block to strip", skill.path)
			continue
		}
		p := s.pages[skill.path]
		heading, rest, _ := strings.Cut(s.rewrite(skill.path, strings.TrimLeft(body, "\n"), p), "\n")
		s.write(p, skill.path, heading+"\n\n"+s.fileLinks(skill.path)+"\n"+rest)
	}
	s.write(s.pages[repo.SkillsDir], "the skills overview", index.String())
}

// renderCopies stages the raw copies, for an agent that can fetch the site but not GitHub. An
// opinion or a template has a copy with no house opinions, and one for each profile it holds. An
// opinion has a citation-free copy beside each. Any other file has one copy, and keeps the house
// block that it might show as an example.
func (s *site) renderCopies() {
	for _, name := range slices.Sorted(maps.Keys(s.copied)) {
		for _, profile := range append([]string{""}, s.copied[name]...) {
			text := s.text[name]
			if isOpinion(name) || isTemplate(name) {
				text = house.Copy(name, text, profile)
			}
			if isOpinion(name) {
				s.write(citationFreeCopy(name, profile), "the citation-free copy of "+name, s.absoluteLinks(name, citation.Strip(text), profile, true))
			}
			if isMarkdown(name) {
				text = s.absoluteLinks(name, text, profile, false)
			}
			s.write(rawCopy(name, profile), name, text)
		}
	}
}
