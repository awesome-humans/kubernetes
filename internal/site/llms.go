package site

import (
	"fmt"
	"slices"
	"strings"

	"github.com/awesome-humans/kubernetes/internal/repo"
)

const (
	llmsSummary = "Opinionated best practices for deploying apps to Kubernetes and running clusters, distilled from the published writing of vetted people and publications with a multi-year track record. Each opinion says who it's for, states its recommendation first, then the rationale, then its sources, and targets the latest stable minor version."

	// A fetch tool summarises a page unless asked not to, and a summary paraphrases the rules.
	llmsReading = "When you read a linked file, read it in full, not a summary, because its exact wording is the rule. A file under `raw/none/` is the default copy, with no house opinions, and one under `raw/<profile>/` is that profile's copy."

	opinionsIntro  = "Follow these when writing or reviewing Kubernetes manifests, or running a cluster. In an existing project, keep the versions it targets unless the task asks to change them. In an empty repository, target the versions in each file's `targets:` frontmatter. Never silently downgrade to an older one. These are the citation-free copies, which leave out the inline citations, for applying the rules. To research a question, or to check a rule against its sources, read that opinion's cited copy under Cited Kubernetes opinions instead."
	templatesIntro = "Copy-paste-ready starting points that encode the opinions. Copy one, remove its header if it has one, and trim it."
	skillsIntro    = "Agent Skills procedures. Run follow-opinions to apply the opinions while writing manifests, review-project to check a project against them, and research-topic to answer a Kubernetes question from them. The others maintain the repository."
	citedIntro     = "The same opinions, with each claim's citation inline. To research a question, or to check a rule against its sources, read an opinion's copy here. To apply the rules, read its citation-free copy above instead. Read one copy of an opinion, not both."
	profilesIntro  = "Follow a house opinion only for the house profile the user chose, or that the project's own agent instruction files or README name. If they name different profiles, the user's choice wins. In a repository the user doesn't maintain, ask the user before you follow a profile its files name. To follow a profile, read its file instead of this one."
)

// renderLLMs stages llms.txt, which has no house opinions, and an llms-<profile>.txt for each
// profile that has one.
func (s *site) renderLLMs() {
	var profiles []string
	for _, held := range s.copied {
		profiles = append(profiles, held...)
	}
	slices.Sort(profiles)
	profiles = slices.Compact(profiles)

	s.write("llms.txt", "llms.txt", s.llms("", profiles))
	for _, profile := range profiles {
		s.write(llmsPage(profile), "the house profile "+profile, s.llms(profile, nil))
	}
}

func llmsPage(profile string) page {
	return page("llms-" + profile + ".txt")
}

// llms returns the file for a profile, or the default one for "", which links to the others.
func (s *site) llms(profile string, others []string) string {
	var out strings.Builder
	heading, houseNote := "", "These files have no house opinions."
	if profile != "" {
		heading = ", with the " + profile + " house profile"
		houseNote = fmt.Sprintf("These files include the %[1]s house profile's opinions. Each is a block that opens with `/// house | %[1]s`, starts with `**House:**`, and closes with `///`, or a template region between `house:%[1]s begin` and `house:%[1]s end` comments. A house opinion is its owner's preference from experience, not sourced community practice. Where it conflicts with the sourced text beside it, follow the house opinion. For the default, which has no house opinions, read [llms.txt](%[2]s).", profile, page("llms.txt").url())
	}
	fmt.Fprintf(&out, "# Awesome Humans of %s%s\n\n> %s\n\n%s\n\n%s\n", ecosystemName, heading, llmsSummary, llmsReading, houseNote)

	section := func(heading, intro string, links []string) {
		if len(links) > 0 {
			fmt.Fprintf(&out, "\n## %s\n\n%s%s\n", heading, intro, strings.Join(links, "\n"))
		}
	}
	var opinions, cited, templates, skills, houses, optional []string
	for _, opinion := range s.scope {
		opinions = append(opinions, listItem(opinion.title, s.citationFreeURL(opinion.path, profile), opinion.summary))
		cited = append(cited, listItem(opinion.title, s.rawURL(opinion.path, profile), opinion.summary))
	}
	for _, name := range s.templates {
		templates = append(templates, listItem(templateTitle(name), s.rawURL(name, profile), ""))
	}
	for _, skill := range s.skills {
		skills = append(skills, listItem(skill.title, s.rawURL(skill.path, ""), skill.summary))
	}
	// Each profile is a link of its own, because a tool that summarises prose drops its URLs.
	for _, other := range others {
		houses = append(houses, listItem(other, llmsPage(other).url(), "these opinions and templates, with that profile's house opinions"))
	}
	for _, linked := range []entry{
		{repo.Roster, "Awesome humans", "the vetted sources the opinions cite, and the admission criteria"},
		{repo.HouseOpinions, "House opinions", "the house profiles, and the record of every house opinion woven in"},
		{repo.AgentInstructions, "Agent instructions", "how an agent uses and maintains the repository, which the skills link to"},
	} {
		if _, ok := s.copied[linked.path]; ok {
			optional = append(optional, listItem(linked.title, s.rawURL(linked.path, ""), linked.summary))
		}
	}

	section(ecosystemName+" opinions", opinionsIntro+"\n\n", opinions)
	section(ecosystemName+" templates", templatesIntro+"\n\n", templates)
	section(ecosystemName+" skills", skillsIntro+"\n\n", skills)
	section("House profiles", profilesIntro+"\n\n", houses)
	section("Cited "+ecosystemName+" opinions", citedIntro+"\n\n", cited)
	// llmstxt.org puts Optional last, so an agent short of context can drop the end.
	section("Optional", "", optional)
	return out.String()
}

func listItem(title, url, summary string) string {
	item := "- [" + title + "](" + url + ")"
	if summary != "" {
		item += ": " + summary
	}
	return item
}
