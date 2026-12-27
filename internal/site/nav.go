package site

import (
	"strings"

	"github.com/awesome-humans/kubernetes/internal/repo"
)

// A navItem is one title, with the page or the list of items it opens.
type navItem map[string]any

// renderNav stages the section's navigation, which the website places. The opinions follow
// README.md's Scope list, and the skills its table.
func (s *site) renderNav() {
	var opinions, templates, research, skills []navItem
	for _, opinion := range s.scope {
		if p, ok := s.pages[opinion.path]; ok {
			opinions = append(opinions, navItem{opinion.title: p})
		} else {
			s.report("%s: Scope links %s, which isn't an opinion; run just validate-readme-index", repo.Readme, opinion.path)
		}
	}
	if len(opinions) != len(s.opinions) {
		s.report("%s: Scope lists %d opinions but %s/ holds %d; run just validate-readme-index", repo.Readme, len(opinions), repo.OpinionsDir, len(s.opinions))
	}
	for _, name := range s.templates {
		templates = append(templates, navItem{templateTitle(name): s.pages[name]})
	}
	for _, topic := range s.research {
		research = append(research, navItem{navTitle(topic.title): s.pages[topic.path]})
	}
	for _, skill := range s.skills {
		skills = append(skills, navItem{skill.title: s.pages[skill.path]})
	}

	nav := []navItem{{"Overview": s.pages[repo.Readme]}}
	if p, ok := s.pages[repo.Roster]; ok {
		nav = append(nav, navItem{"Awesome humans": []navItem{
			{"Overview": p}, {"Citable": citablePage}, {"Watch list": watchListPage}, {"Decision log": decisionLogPage},
		}})
	}
	for _, section := range []struct {
		title, dir string
		items      []navItem
	}{
		{"Opinions", repo.OpinionsDir, opinions},
		{"Templates", repo.TemplatesDir, templates},
		{"Research", repo.ResearchDir, research},
		{"Skills", repo.SkillsDir, skills},
	} {
		if len(section.items) > 0 {
			overview := navItem{"Overview": s.pages[section.dir]}
			nav = append(nav, navItem{section.title: append([]navItem{overview}, section.items...)})
		}
	}
	nav = append(nav, navItem{"House opinions": s.pages[repo.HouseOpinions]})

	s.writeJSON("nav.json", struct {
		Schema  string    `json:"$schema"`
		Version int       `json:"version"`
		Nav     []navItem `json:"nav"`
	}{schemaURL + "nav.schema.json", 1, nav})
}

// navTitle shortens a research topic's title to the topic it names, without the ecosystem that
// the section already sets, or the backticks a label can't render.
func navTitle(title string) string {
	for _, end := range []string{": ", " in " + ecosystemName, " for " + ecosystemName} {
		title, _, _ = strings.Cut(title, end)
	}
	return strings.ReplaceAll(title, "`", "")
}
