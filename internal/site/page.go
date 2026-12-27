package site

import (
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/awesome-humans/kubernetes/internal/repo"
)

// A page is a staged file, by its path under kubernetes/.
type page string

// from returns the relative link to the page from another one.
func (p page) from(other page) string {
	// Rel fails only when one path is absolute, and no page is.
	rel, _ := filepath.Rel(path.Dir(string(other)), string(p))
	return filepath.ToSlash(rel)
}

// url returns the address the site serves the page at: a directory for each Markdown page, and
// the directory itself for an index.
func (p page) url() string {
	address := siteURL + ecosystem + "/" + string(p)
	if stem, ok := strings.CutSuffix(address, ".md"); ok {
		return strings.TrimSuffix(stem, "/index") + "/"
	}
	return address
}

// withoutDots drops the leading dot from each part of a path, because Zensical skips dotfiles.
func withoutDots(name string) string {
	return strings.ReplaceAll(name, "/.", "/")
}

func templatePage(name string) page {
	return page(withoutDots(name) + ".md")
}

// rawCopy returns where a file's copy for a profile lands, or its copy with no house opinions
// for "". A Markdown copy ends in .md.txt, because the site renders every .md file as a page.
func rawCopy(name, profile string) page {
	if isMarkdown(name) {
		name += ".txt"
	}
	return page(path.Join("raw", profileDir(profile), withoutDots(name)))
}

// citationFreeCopy returns where an opinion's citation-free copy lands, beside its cited one.
func citationFreeCopy(name, profile string) page {
	return page(path.Join("raw", profileDir(profile), strings.TrimSuffix(name, ".md")+".citation-free.md.txt"))
}

func profileDir(profile string) string {
	if profile == "" {
		return "none"
	}
	return profile
}

func isMarkdown(name string) bool {
	return path.Ext(name) == ".md"
}

func isOpinion(name string) bool {
	return path.Dir(name) == repo.OpinionsDir && isMarkdown(name)
}

func isTemplate(name string) bool {
	return strings.HasPrefix(name, repo.TemplatesDir+"/")
}

// github returns the address of a file, or a directory, on GitHub.
func github(name string, isDir bool) string {
	kind := "blob"
	if isDir {
		kind = "tree"
	}
	return "https://github.com/" + repository + "/" + kind + "/main/" + name
}

var notInSlug = regexp.MustCompile(`[^\p{L}\p{Nd}\p{Pc} -]`)

// slug returns GitHub's anchor for a heading, which the rest of the repository links by.
func slug(heading string) string {
	return strings.ReplaceAll(notInSlug.ReplaceAllString(strings.ToLower(heading), ""), " ", "-")
}

// language returns the language of a code block that shows a template.
func language(name string) string {
	switch path.Ext(name) {
	case ".yaml", ".yml":
		return "yaml"
	case ".json":
		return "json"
	case ".toml":
		return "toml"
	default:
		return "text"
	}
}
