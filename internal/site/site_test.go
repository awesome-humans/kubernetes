package site

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

const (
	readme = "# Awesome Humans of Kubernetes\n\nSee [house opinions](HOUSE-OPINIONS.md), [scope](#scope), [layout](#repository-layout), and [the roster](AWESOME-HUMANS.md).\n\n" +
		"## Scope\n\n- **[Networking](opinions/networking.md):** services\n- **[Security](opinions/security.md):** contexts\n\n" +
		"## Repository layout\n\n[Licence](LICENSE)\n\n" +
		"## Maintenance via skills\n\n| Skill | Purpose |\n| --- | --- |\n| [`vet-source`](skills/vet-source/SKILL.md) | Vet a source |\n"

	rosterText = "# Awesome humans\n\n## Admission criteria\n\nTwo years.\n\n" +
		"## Citable: quotable in opinions and templates\n\n| ID | Kind | Source | Focus | Since |\n| --- | --- | --- | --- | --- |\n" +
		"| `bea` | person | [Bea Example: Blog](https://bea.example/) | Security | ~2017 (old blog) |\n" +
		"| `kubernetes-docs` | publication | [Kubernetes: Docs](https://kubernetes.io/docs/) | All | — |\n\n" +
		"## Watch list\n\n| ID | Kind | Source | Focus | Since |\n| --- | --- | --- | --- | --- |\n| `ada` | person | [Ada's blog](https://ada.example/) | GitOps | 2025 |\n\n" +
		"## Named references\n\nKEPs.\n\n## Opted out\n\n| ID | Kind | Source | Focus | Since |\n| --- | --- | --- | --- | --- |\n\n" +
		"## Source notes\n\nEach source's notes.\n\n### `ada`: Citable\n\n**Discovery-only.** Links to others.\n\n### Archive\n\nDated.\n\n### `bea`: Citable, **Corroborate.**\n\nWrites about security.\n\n" +
		"## Decision log\n\n- 2026-12-27: admitted both.\n"

	security = "---\ntargets: [kubernetes-1.38]\nlast-reviewed: 2026-12-01\nsources: [house:alice, bea, kubernetes-docs]\n---\n\n# Security\n\n" +
		"Run as non-root ([Bea](../AWESOME-HUMANS.md#bea-citable-corroborate)), as [the Deployment](../templates/app/deployment.yaml) does.\n\n" +
		"/// house | alice\n\n**House:** Set a CPU limit.\n\n///\n\nMore.\n"

	networking = "---\ntargets: [kubernetes-1.38]\nlast-reviewed: 2026-06-01\nsources: [bea]\n---\n\n# Networking\n\n" +
		"Deny by default ([Bea](../AWESOME-HUMANS.md#bea-citable-corroborate)), as [security.md](security.md#security) says.\n"

	deployment = "# awesome-humans/kubernetes template | sources: house:alice, kubernetes-docs\nkind: Deployment\n" +
		"# house:alice begin\n# **House:** Set a CPU limit.\ncpu: 1\n# house:alice end\n"
)

var today = time.Date(2026, 12, 27, 9, 0, 0, 0, time.UTC)

type files map[string]string

// bare is a repository whose content directories are all empty.
var bare = files{
	"README.md":         "# Kubernetes\n\nSee [the plan](PLAN.md).\n\n## Repository layout\n",
	"PLAN.md":           "# Plan\n",
	"HOUSE-OPINIONS.md": "# House opinions\n",
	"AGENTS.md":         "# Agents\n",
	"agents/":           "",
	"assets/diagrams/":  "",
	"opinions/":         "",
	"research/":         "",
	"skills/":           "",
	"templates/":        "",
}

var full = bare.with(files{
	"README.md":                           readme,
	"LICENSE":                             "Apache",
	"AGENTS.md":                           "# Agents\n\nSee [checks](agents/checks.md).\n",
	"agents/checks.md":                    "# Checks\n\nSee [scope](../README.md#scope) and [layout](../README.md#repository-layout). A bullet reads `[Title](opinions/<file>.md)`. See [the skills](../skills) and [Writing style](https://github.com/awesome-humans/website/blob/main/pages/conventions/writing-style.md#voice).\n",
	"HOUSE-OPINIONS.md":                   "# House opinions\n\n/// house | alice\n\n**House:** An example.\n\n///\n",
	"AWESOME-HUMANS.md":                   rosterText,
	"opinions/networking.md":              networking,
	"opinions/security.md":                security,
	"research/upgrades.md":                "---\ntargets: [kubernetes-1.38]\nlast-reviewed: 2026-12-02\nsources: [bea]\n---\n\n# `kubeadm` upgrades in Kubernetes: order\n\nEvidence.\n",
	"skills/vet-source/SKILL.md":          "---\nname: vet-source\n---\n\n# Vet a source\n\nSee [the topic](../../research/upgrades.md) and [the licence](../../LICENSE).\n",
	"templates/app/deployment.yaml":       deployment,
	"assets/diagrams/source-standing.svg": "<svg/>",
})

// with returns a copy of f with more files.
func (f files) with(more files) files {
	merged := maps.Clone(f)
	maps.Copy(merged, more)
	return merged
}

// build stages the files into out, and returns the findings.
func (f files) build(t *testing.T, out string) []string {
	t.Helper()
	findings, err := Build(f.fs(), out, today)
	if err != nil {
		t.Fatal(err)
	}
	return findings
}

func (f files) fs() fstest.MapFS {
	fsys := fstest.MapFS{}
	for name, text := range f {
		if dir, ok := strings.CutSuffix(name, "/"); ok {
			fsys[dir] = &fstest.MapFile{Mode: fs.ModeDir}
			continue
		}
		fsys[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return fsys
}

// staged builds the files, and returns every staged file by its path under kubernetes/.
func (f files) staged(t *testing.T) files {
	t.Helper()
	out := t.TempDir()
	if findings := f.build(t, out); len(findings) > 0 {
		t.Fatalf("findings: %q", findings)
	}
	return read(t, out)
}

func read(t *testing.T, out string) files {
	t.Helper()
	root := filepath.Join(out, "kubernetes")
	got := files{}
	err := filepath.WalkDir(root, func(name string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		text, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, name)
		got[filepath.ToSlash(rel)] = string(text)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestPages(t *testing.T) {
	const site = "https://awesome-humans.net/kubernetes/"
	got := full.staged(t)
	tests := []struct {
		page     string
		contains []string
		excludes []string
	}{
		{
			"index.md",
			[]string{"[house opinions](house-opinions.md)", "[scope](#scope)", "[layout](https://github.com/awesome-humans/kubernetes/blob/main/README.md#repository-layout)", "[the roster](awesome-humans/index.md)"},
			[]string{"Licence"},
		},
		{
			"opinions/security.md",
			[]string{
				"# Security\n\n<span class=\"ah-meta__item\"><span class=\"ah-label\">Targets</span> `kubernetes-1.38`</span>",
				`2026-12-01 <span class="ah-chip ah-chip--fresh ah-chip--dot">fresh</span>`,
				`[house:alice](../house-opinions.md){ .ah-chip data-house="alice" }`,
				"[bea](../awesome-humans/citable.md#bea-citable-corroborate){ .ah-chip }",
				// A source with no notes links to the table.
				"[kubernetes-docs](../awesome-humans/citable.md){ .ah-chip }",
				"([Bea](../awesome-humans/citable.md#bea-citable-corroborate))",
				"[the Deployment](../templates/app/deployment.yaml.md)",
				"/// house | alice",
			},
			nil,
		},
		{"opinions/networking.md", []string{"ah-chip--stale"}, nil},
		{"opinions/index.md", []string{"- **[Networking](networking.md):** services\n- **[Security](security.md):** contexts\n"}, nil},
		{
			"awesome-humans/index.md",
			[]string{"## Admission criteria", "## Named references", "## Opted out"},
			[]string{"## Citable", "## Decision log"},
		},
		{
			"awesome-humans/citable.md",
			[]string{
				"# Citable: quotable in opinions and templates\n",
				"| [`bea`](#bea-citable-corroborate) |",
				"| `kubernetes-docs` |",
				"<details id=\"bea-citable-corroborate\" markdown=\"1\">\n<summary><code>bea</code>: Citable, <strong>Corroborate.</strong></summary>\n\nWrites about security.\n\n</details>\n",
			},
			nil,
		},
		// The notes go with the source's table, whatever their heading says.
		{"awesome-humans/watch-list.md", []string{"| [`ada`](#ada-citable) |", "Links to others.\n\n### Archive\n\nDated.\n\n</details>"}, nil},
		{"awesome-humans/decision-log.md", []string{"# Decision log\n"}, nil},
		{
			"research/upgrades.md",
			[]string{"{ .ah-meta }\n\n**Unresolved research.**", "[opinions](../opinions/index.md)"},
			[]string{"ah-chip--dot"},
		},
		{
			"templates/app/deployment.yaml.md",
			[]string{
				"# `app/deployment.yaml`\n",
				"[Raw](../../raw/none/templates/app/deployment.yaml)",
				"```yaml\n# awesome-humans/kubernetes template | sources: kubernetes-docs\nkind: Deployment\n```\n",
				"/// house | alice\n\n**House:** With this house profile, the file reads:\n\n```yaml\n",
			},
			nil,
		},
		{"templates/index.md", []string{"## `templates/app/`\n\n- [`deployment.yaml`](app/deployment.yaml.md)\n"}, nil},
		{
			"skills/vet-source.md",
			[]string{"# Vet a source\n\n[View on GitHub](https://github.com/awesome-humans/kubernetes/blob/main/skills/vet-source/SKILL.md) · [Raw](../raw/none/skills/vet-source/SKILL.md.txt)\n"},
			[]string{"name: vet-source"},
		},
		{"assets/diagrams/source-standing.svg", []string{"<svg/>"}, nil},

		{
			"raw/none/opinions/security.md.txt",
			[]string{
				"sources: [bea, kubernetes-docs]",
				"([Bea](" + site + "raw/none/AWESOME-HUMANS.md.txt#bea-citable-corroborate))",
				"[the Deployment](" + site + "raw/none/templates/app/deployment.yaml)",
			},
			[]string{"House"},
		},
		{"raw/alice/opinions/security.md.txt", []string{"**House:**", site + "raw/alice/templates/app/deployment.yaml"}, nil},
		{"raw/none/opinions/security.citation-free.md.txt", []string{"Run as non-root, as [the Deployment]"}, nil},
		{
			"raw/none/opinions/networking.citation-free.md.txt",
			[]string{"Deny by default, as [security.md](" + site + "raw/none/opinions/security.citation-free.md.txt#security) says."},
			nil,
		},
		{"raw/none/opinions/networking.md.txt", []string{"[security.md](" + site + "raw/none/opinions/security.md.txt#security)"}, nil},
		// The file shows a house block as an example, so its copy keeps it.
		{"raw/none/HOUSE-OPINIONS.md.txt", []string{"/// house | alice"}, nil},
		{
			"raw/none/agents/checks.md.txt",
			[]string{
				"`[Title](opinions/<file>.md)`",
				"[the skills](" + site + "skills/)",
				"[scope](" + site + "#scope)",
				"[layout](https://github.com/awesome-humans/kubernetes/blob/main/README.md#repository-layout)",
				"[Writing style](https://awesome-humans.net/raw/none/conventions/writing-style.md.txt#voice)",
			},
			nil,
		},
		{
			"raw/none/skills/vet-source/SKILL.md.txt",
			[]string{
				"---\nname: vet-source\n---\n",
				"[the topic](" + site + "research/upgrades/)",
				"[the licence](https://raw.githubusercontent.com/awesome-humans/kubernetes/main/LICENSE)",
			},
			nil,
		},

		{
			"llms.txt",
			[]string{
				"- [Security](" + site + "raw/none/opinions/security.citation-free.md.txt): contexts\n",
				"- [Security](" + site + "raw/none/opinions/security.md.txt): contexts\n",
				"- [app/deployment.yaml](" + site + "raw/none/templates/app/deployment.yaml)\n",
				"- [vet-source](" + site + "raw/none/skills/vet-source/SKILL.md.txt): Vet a source\n",
				"- [alice](" + site + "llms-alice.txt): ",
				"- [Awesome humans](" + site + "raw/none/AWESOME-HUMANS.md.txt): ",
			},
			[]string{"raw/alice/"},
		},
		{
			"llms-alice.txt",
			[]string{
				site + "raw/alice/opinions/security.citation-free.md.txt",
				// It has no house opinions, so there's only the default copy.
				site + "raw/none/opinions/networking.citation-free.md.txt",
			},
			[]string{"## House profiles"},
		},
	}
	for _, test := range tests {
		t.Run(test.page, func(t *testing.T) {
			text, ok := got[test.page]
			if !ok {
				t.Fatalf("not staged; got %q", slices.Sorted(maps.Keys(got)))
			}
			for _, want := range test.contains {
				if !strings.Contains(text, want) {
					t.Errorf("no %q in:\n%s", want, text)
				}
			}
			for _, unwanted := range test.excludes {
				if strings.Contains(text, unwanted) {
					t.Errorf("has %q in:\n%s", unwanted, text)
				}
			}
		})
	}

	sections := []string{"\n## House profiles\n", "\n## Cited Kubernetes opinions\n", "\n## Optional\n"}
	if !slices.IsSortedFunc(sections, func(a, b string) int {
		return strings.Index(got["llms.txt"], a) - strings.Index(got["llms.txt"], b)
	}) {
		t.Errorf("llms.txt doesn't end with %q, in order", sections)
	}
}

func TestExports(t *testing.T) {
	got := full.staged(t)
	tests := []struct{ page, key, want string }{
		{"nav.json", "nav", `[
			{"Overview": "index.md"},
			{"Awesome humans": [
				{"Overview": "awesome-humans/index.md"},
				{"Citable": "awesome-humans/citable.md"},
				{"Watch list": "awesome-humans/watch-list.md"},
				{"Decision log": "awesome-humans/decision-log.md"}
			]},
			{"Opinions": [{"Overview": "opinions/index.md"}, {"Networking": "opinions/networking.md"}, {"Security": "opinions/security.md"}]},
			{"Templates": [{"Overview": "templates/index.md"}, {"app/deployment.yaml": "templates/app/deployment.yaml.md"}]},
			{"Research": [{"Overview": "research/index.md"}, {"kubeadm upgrades": "research/upgrades.md"}]},
			{"Skills": [{"Overview": "skills/index.md"}, {"vet-source": "skills/vet-source.md"}]},
			{"House opinions": "house-opinions.md"}
		]`},
		{"sources.json", "sources", `[
			{"id": "ada", "name": "Ada", "kind": "person", "url": "https://ada.example/", "standing": "watch-list", "marking": "discovery-only", "focus": "GitOps", "since": "2025"},
			{"id": "bea", "name": "Bea Example", "kind": "person", "url": "https://bea.example/", "standing": "citable", "marking": "corroborate", "focus": "Security", "since": "~2017"},
			{"id": "kubernetes-docs", "name": "Kubernetes: Docs", "kind": "publication", "url": "https://kubernetes.io/docs/", "standing": "citable", "focus": "All", "since": null}
		]`},
	}
	for _, test := range tests {
		var document map[string]any
		if err := json.Unmarshal([]byte(got[test.page]), &document); err != nil {
			t.Fatalf("%s: %v", test.page, err)
		}
		var want any
		if err := json.Unmarshal([]byte(test.want), &want); err != nil {
			t.Fatal(err)
		}
		// Marshalling a map sorts its keys, so equal values give equal text.
		gotText, _ := json.MarshalIndent(document[test.key], "", " ")
		wantText, _ := json.MarshalIndent(want, "", " ")
		if string(gotText) != string(wantText) {
			t.Errorf("%s: got %s\nwant %s", test.page, gotText, wantText)
		}
	}
}

func TestMissingDirectoryIsAnError(t *testing.T) {
	for _, dir := range []string{"agents", "assets/diagrams", "opinions", "research", "skills", "templates"} {
		fsys := bare.fs()
		delete(fsys, dir)
		_, err := Build(fsys, t.TempDir(), today)
		if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "can't list "+dir+"/") {
			t.Errorf("without %s/: error = %v, want it to name the directory", dir, err)
		}
	}
}

// The site links to nothing that isn't there.
func TestEmptyPartsGetNoPage(t *testing.T) {
	got := bare.staged(t)
	want := []string{"house-opinions.md", "index.md", "llms.txt", "nav.json", "raw/none/AGENTS.md.txt", "raw/none/HOUSE-OPINIONS.md.txt", "sources.json"}
	if pages := slices.Sorted(maps.Keys(got)); !slices.Equal(pages, want) {
		t.Errorf("staged %q, want %q", pages, want)
	}
	if !strings.Contains(got["sources.json"], `"sources": []`) {
		t.Errorf("sources.json has no empty list:\n%s", got["sources.json"])
	}
	if strings.Contains(got["llms.txt"], "AWESOME-HUMANS") {
		t.Errorf("llms.txt links the missing roster:\n%s", got["llms.txt"])
	}

	early := bare.with(files{"AWESOME-HUMANS.md": rosterText, "research/upgrades.md": full["research/upgrades.md"]}).staged(t)
	if strings.Contains(early["research/upgrades.md"], "opinions/index.md") {
		t.Errorf("a topic links the empty opinions overview:\n%s", early["research/upgrades.md"])
	}
}

func TestFindings(t *testing.T) {
	const meta = "---\ntargets: [x]\nlast-reviewed: 2026-12-01\nsources: []\n---\n\n"
	scope := func(names ...string) string {
		text := "# Kubernetes\n\n"
		for _, name := range names {
			text += "- **[X](opinions/" + name + "):** x\n"
		}
		return text + "\n## Repository layout\n"
	}
	tests := []struct {
		name  string
		files files
		want  string
	}{
		{
			"broken link", files{"README.md": "See [nothing](missing.md).\n\n## Repository layout\n"},
			"README.md: link to missing.md resolves to missing.md, which doesn't exist",
		},
		{
			"link out of the repository", files{"README.md": "See [nothing](../x.md).\n\n## Repository layout\n"},
			"README.md: link to ../x.md resolves to ../x.md, which doesn't exist",
		},
		{
			"no layout section", files{"README.md": "# Kubernetes\n"},
			"README.md: no '## Repository layout' section to end the overview at",
		},
		{
			"link to no roster heading",
			files{"AWESOME-HUMANS.md": rosterText, "HOUSE-OPINIONS.md": "See [x](AWESOME-HUMANS.md#nobody).\n"},
			"HOUSE-OPINIONS.md: link to AWESOME-HUMANS.md#nobody names no heading in AWESOME-HUMANS.md",
		},
		{
			"unknown roster section", files{"AWESOME-HUMANS.md": rosterText + "\n## Other\n"},
			"AWESOME-HUMANS.md: no site page for the section headed ## Other; add one in internal/site/roster.go",
		},
		{
			"research topic named index", files{"research/index.md": meta + "# Index\n"},
			"research/index.md and the research overview both land on research/index.md; rename one of them",
		},
		{
			"opinion named index", files{"README.md": scope("index.md"), "opinions/index.md": meta + "# Index\n"},
			"opinions/index.md and the opinions overview both land on opinions/index.md; rename one of them",
		},
		{
			"opinion named as a citation-free copy",
			files{
				"README.md":                   scope("x.citation-free.md", "x.md"),
				"opinions/x.citation-free.md": meta + "# X\n",
				"opinions/x.md":               meta + "# X\n",
			},
			"opinions/x.citation-free.md and the citation-free copy of opinions/x.md both land on raw/none/opinions/x.citation-free.md.txt; rename one of them",
		},
		{
			"skill that doesn't exist", files{"README.md": "# K\n\n## Repository layout\n\n| [`x`](skills/x/SKILL.md) | X |\n"},
			"README.md: the skills table lists x, but skills/x/SKILL.md doesn't exist",
		},
		{
			"templates that share a copy", files{"templates/.app/a.yaml": "a: 1\n", "templates/app/a.yaml": "a: 1\n"},
			"templates/.app/a.yaml and templates/app/a.yaml both land on templates/app/a.yaml.md; rename one of them\n" +
				"templates/.app/a.yaml and templates/app/a.yaml both land on raw/none/templates/app/a.yaml; rename one of them",
		},
		{
			"profile that names a path", files{"templates/a.yaml": "# house:../../x begin\n# house:../../x end\n"},
			"templates/a.yaml:1: '../../x' isn't a profile id: use lowercase words joined by hyphens, other than none",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			if got := strings.Join(bare.with(test.files).build(t, out), "\n"); got != test.want {
				t.Errorf("findings = %q, want %q", got, test.want)
			}
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Error("a run with findings wrote to the output directory")
			}
		})
	}
}

func TestBuildReplacesOnlyItsOwnOutput(t *testing.T) {
	out := t.TempDir()
	if err := os.Mkdir(filepath.Join(out, "rust"), 0o755); err != nil {
		t.Fatal(err)
	}
	version := func(text string) files {
		return bare.with(files{"README.md": text + "\n\n## Repository layout\n"})
	}

	version("First.").with(files{"templates/a.yaml": "a: 1\n"}).build(t, out)
	version("Broken [link](missing.md).").build(t, out)
	if got := read(t, out)["index.md"]; !strings.Contains(got, "First.") {
		t.Errorf("a failed run changed the output: %q", got)
	}

	version("Second.").build(t, out)
	got := read(t, out)
	if !strings.Contains(got["index.md"], "Second.") {
		t.Errorf("index.md = %q, want the second run's", got["index.md"])
	}
	if _, ok := got["templates/a.yaml.md"]; ok {
		t.Error("the second run kept a page from the first")
	}
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if want := []string{"kubernetes", "rust"}; !slices.Equal(names, want) {
		t.Errorf("the output directory holds %q, want %q", names, want)
	}
}
