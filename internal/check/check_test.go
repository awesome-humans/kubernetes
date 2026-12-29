package check

import (
	"errors"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	validOpinion  = "---\ntargets: [kubernetes-1.38]\nlast-reviewed: 2026-12-27\nsources: [bea, kubernetes-docs]\n---\n# Security\n"
	validTemplate = "# awesome-humans/kubernetes template | targets: kubernetes-1.38 | last-reviewed: 2026-12-27 | sources: kubernetes-docs\napiVersion: v1\n"
	validRoster   = "## Citable\n\nThe table lists 4 sources: 3 people and 1 publications.\n\n" +
		"| `ada` | person | Ada | Security | 2014 |\n" +
		"| `bea` | person | Bea | Networking | 2017 |\n" +
		"| `cal` | person | Cal | Links | 2017 |\n" +
		"| `kubernetes-docs` | publication | Docs | All | 2015 |\n\n" +
		"## Watch list\n\n| `newcomer` | person | New | GitOps | 2025 |\n\n" +
		"## Opted out\n\n| `zed` | person | Zed | CI | 2015 |\n\n" +
		"## Source notes\n\n### `ada`: Citable, **Corroborate.**\n\n### `cal`: Citable, **Discovery-only.**\n"
	validReadme = "# Awesome Humans of Kubernetes\n\n## Scope\n\n" +
		"- **[Resources](opinions/resources.md):** requests\n" +
		"- **[Security](opinions/security.md):** contexts\n" +
		"- **Clusters:** covered above\n\n" +
		"## Repository layout\n\n```text\n├── README.md\n├── opinions/\n│   ├── resources.md\n│   └── security.md\n└── skills/\n```\n\n" +
		"## Maintenance via skills\n\n| Skill | Purpose |\n| --- | --- |\n" +
		"| [`audit-freshness`](skills/audit-freshness/SKILL.md) | Report |\n" +
		"| `vet-source` | Vet |\n"
)

type files map[string]string

// with returns a copy of f with more files, for a test to break.
func (f files) with(more files) files {
	merged := maps.Clone(f)
	maps.Copy(merged, more)
	return merged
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

func expect(t *testing.T, run func(fs.FS) (Report, error), content files, want ...string) {
	t.Helper()
	report, err := run(content.fs())
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !slices.Equal(report.Findings, want) {
		t.Errorf("findings:\n  %s\nwant:\n  %s", strings.Join(report.Findings, "\n  "), strings.Join(want, "\n  "))
	}
}

// complete has every directory that the checks read, and nothing in them.
var complete = files{"README.md": validReadme, "AWESOME-HUMANS.md": validRoster, "opinions/": "", "research/": "", "skills/": "", "templates/": ""}

func TestMissingDirectoryIsAnError(t *testing.T) {
	checks := []struct {
		name string
		run  func(fs.FS) (Report, error)
		dirs []string
	}{
		{"Metadata", Metadata, []string{"opinions", "research", "templates"}},
		{"Sources", Sources, []string{"opinions", "templates"}},
		{"ReadmeIndex", ReadmeIndex, []string{"opinions", "skills"}},
	}
	for _, check := range checks {
		if _, err := check.run(complete.fs()); err != nil {
			t.Errorf("%s with every directory: %v", check.name, err)
		}
		for _, dir := range check.dirs {
			fsys := complete.fs()
			delete(fsys, dir)
			if _, err := check.run(fsys); !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "can't list "+dir+"/") {
				t.Errorf("%s without %s/: error = %v, want it to name the directory", check.name, dir, err)
			}
		}
	}
}

func TestMetadata(t *testing.T) {
	valid := files{"opinions/security.md": validOpinion, "research/": "", "templates/deployment.yaml": validTemplate, "templates/values.json": "{}"}
	replace := func(old, new string) files {
		return valid.with(files{"opinions/security.md": strings.Replace(validOpinion, old, new, 1)})
	}
	tests := []struct {
		name    string
		content files
		want    []string
	}{
		{"valid", valid, nil},
		{"empty directories", files{"opinions/": "", "research/": "", "templates/": ""}, []string{
			"no markdown files found under opinions/",
			"no files found under templates/",
		}},
		{"missing and empty fields", replace("targets: [kubernetes-1.38]\nlast-reviewed: 2026-12-27", "targets: []"), []string{
			"opinions/security.md: missing or empty metadata field 'targets'",
			"opinions/security.md: missing or empty metadata field 'last-reviewed'",
		}},
		{"targets that name nothing", valid.with(files{
			"opinions/a.md":       strings.Replace(validOpinion, "[kubernetes-1.38]", "{}", 1),
			"opinions/b.md":       strings.Replace(validOpinion, "[kubernetes-1.38]", "[null]", 1),
			"opinions/c.md":       strings.Replace(validOpinion, "[kubernetes-1.38]", `[" "]`, 1),
			"templates/cron.yaml": strings.Replace(validTemplate, "sources: ", "sources: bea, , ", 1),
			"templates/job.yaml":  strings.Replace(validTemplate, "kubernetes-1.38", ",", 1),
		}), []string{
			"opinions/a.md: 'targets' must be a list",
			"opinions/b.md: 'targets' has an empty item",
			"opinions/c.md: 'targets' has an empty item",
			"templates/cron.yaml: 'sources' has an empty item",
			"templates/job.yaml: 'targets' has an empty item",
		}},
		{"only a JSON template", files{"opinions/security.md": validOpinion, "research/": "", "templates/values.json": "{}"}, nil},
		{"relative date", replace("2026-12-27", "yesterday"), []string{"opinions/security.md: 'last-reviewed' is 'yesterday', not an ISO 8601 date (YYYY-MM-DD)"}},
		{"impossible date", replace("2026-12-27", "2026-02-30"), []string{"opinions/security.md: 'last-reviewed' is '2026-02-30', not an ISO 8601 date (YYYY-MM-DD)"}},
		{"list of dates", replace("2026-12-27", "[2026-12-27]"), []string{"opinions/security.md: 'last-reviewed' isn't a single ISO 8601 date (YYYY-MM-DD)"}},
		{"unsorted sources", replace("[bea, kubernetes-docs]", "[kubernetes-docs, house:simon-mckenna, bea]"), []string{"opinions/security.md: 'sources' isn't sorted; expected [bea, house:simon-mckenna, kubernetes-docs]"}},
		{"research with a status", valid.with(files{"research/gitops.md": strings.Replace(validOpinion, "targets", "status: open\ntargets", 1)}), []string{"research/gitops.md: field 'status' isn't allowed here"}},
		{"template without a header", valid.with(files{"templates/base/kustomization.yaml": "resources: []\n"}), []string{"templates/base/kustomization.yaml: first line has no comment header"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { expect(t, Metadata, test.content, test.want...) })
	}
}

func TestSources(t *testing.T) {
	const block = "\n/// house | simon-mckenna\n\n**House:** Set limits.\n\n///\n"
	opinion := func(sources, body string) string {
		return strings.Replace(validOpinion, "bea, kubernetes-docs", sources, 1) + body
	}
	valid := files{"AWESOME-HUMANS.md": validRoster, "opinions/security.md": validOpinion, "templates/deployment.yaml": validTemplate}
	tests := []struct {
		name    string
		content files
		want    []string
	}{
		{"valid", valid.with(files{"opinions/house.md": opinion("ada, house:simon-mckenna, kubernetes-docs", block)}), nil},
		{"roster findings", files{"opinions/": "", "templates/": "", "AWESOME-HUMANS.md": strings.Replace(validRoster, "3 people", "2 people", 1)}, []string{
			"AWESOME-HUMANS.md: '## Citable' says it lists 4 sources: 2 people and 1 publications, but the table has 4 sources: 3 people and 1 publications",
		}},
		{"not a list", valid.with(files{"opinions/a.md": strings.Replace(validOpinion, "[bea, kubernetes-docs]", "bea", 1)}), []string{"opinions/a.md: 'sources' must be a list"}},
		{"sources that can't be cited", valid.with(files{
			"opinions/a.md": opinion("newcomer, zed", ""),
			"opinions/b.md": opinion("ada", ""),
			"opinions/c.md": opinion("cal, house, unknown", ""),
		}), []string{
			"opinions/a.md: source 'newcomer' is on the watch list and may not feed opinions or templates: corroborate with a citable source or admit it via vet-source",
			"opinions/a.md: source 'zed' has opted out and may not feed opinions or templates: re-source the claim with research-topic, or cut it back to what other citable sources support",
			"opinions/b.md: every citable source here is marked '**Corroborate.**': add a citable source that isn't, or drop the claim",
			"opinions/c.md: source 'cal' is marked discovery-only and never appears in 'sources:': cite the primary source it led you to",
			"opinions/c.md: 'house' names no profile: write house:<profile>, such as house:simon-mckenna",
			"opinions/c.md: source 'unknown' isn't on the roster in AWESOME-HUMANS.md",
		}},
		{"house profiles without their blocks", valid.with(files{
			"opinions/a.md": opinion("bea, house:simon-mckenna", ""),
			"opinions/b.md": opinion("bea", block),
			"opinions/c.md": opinion("bea", "\n**House:** Loose.\n"),
		}), []string{
			"opinions/a.md: sources name house:simon-mckenna, but no house block here belongs to it",
			"opinions/b.md: a house block belongs to simon-mckenna, but sources don't name house:simon-mckenna",
			"opinions/c.md:8: '**House:**' outside a house block, so the default copy would include it",
		}},
		{"region without the marking", valid.with(files{
			"templates/quota.yaml": strings.Replace(validTemplate, "sources: ", "sources: house:simon-mckenna, ", 1) + "# house:simon-mckenna begin\nkind: LimitRange\n# house:simon-mckenna end\n",
		}), []string{"templates/quota.yaml:3: the house region for simon-mckenna doesn't contain '**House:**'"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { expect(t, Sources, test.content, test.want...) })
	}
}

func TestSourcesNeedsTheRoster(t *testing.T) {
	_, err := Sources(files{"opinions/security.md": validOpinion, "templates/": ""}.fs())
	if err == nil || !strings.HasPrefix(err.Error(), "can't read AWESOME-HUMANS.md") {
		t.Errorf("error = %v, want it to say the roster can't be read", err)
	}
}

func TestReadmeIndex(t *testing.T) {
	valid := files{
		"README.md":                       validReadme,
		"opinions/resources.md":           "",
		"opinions/security.md":            "",
		"skills/audit-freshness/SKILL.md": "",
		"skills/vet-source/SKILL.md":      "",
	}
	replace := func(old, new string) files {
		return valid.with(files{"README.md": strings.Replace(validReadme, old, new, 1)})
	}
	without := func(name string) files {
		content := maps.Clone(valid)
		delete(content, name)
		return content
	}
	tests := []struct {
		name    string
		content files
		want    []string
	}{
		{"valid", valid, nil},
		{"unlisted opinion and skill", valid.with(files{"opinions/ci.md": "", "skills/harvest-sources/SKILL.md": ""}), []string{
			"README.md: Scope has no bullet linking to opinions/ci.md: add one when adding an opinion",
			"README.md: Repository layout tree doesn't list opinions/ci.md",
			"README.md: 'Maintenance via skills' table has no row for `harvest-sources`",
		}},
		{"opinion linked only from an unused definition and a bullet's text", replace("- **[Security](opinions/security.md):** contexts\n- **Clusters:** covered above\n", "- **Clusters:** see [Security](opinions/security.md)\n\n[security]: opinions/security.md\n"), []string{
			"README.md: Scope has no bullet linking to opinions/security.md: add one when adding an opinion",
		}},
		{"title link with an anchor and a quoted title", replace("(opinions/security.md)", `(opinions/security.md#context "Security")`), nil},
		{"title link with an unquoted title", replace("(opinions/security.md)", "(opinions/security.md the contexts)"), []string{
			"README.md: Scope has no bullet linking to opinions/security.md: add one when adding an opinion",
		}},
		{"stale opinion", without("opinions/resources.md"), []string{
			"README.md: Scope links to opinions/resources.md, which no longer exists: drop or repoint the bullet",
			"README.md: Repository layout tree lists opinions/resources.md, which no longer exists",
		}},
		{"stale skill", without("skills/vet-source/SKILL.md"), []string{
			"README.md: 'Maintenance via skills' table has a row for `vet-source`, which isn't a skill directory",
		}},
		{"unsorted scope", replace("[Security]", "[A security topic]"), []string{"README.md: Scope isn't sorted by title: 'A security topic' follows 'Resources'"}},
		{"linked bullet after an unlinked one", replace("- **[Resources]", "- **Apps:** first\n- **[Resources]"), []string{
			"README.md: Scope bullet 'Resources' follows the unlinked 'Apps' bullet: unlinked bullets stay last",
			"README.md: Scope bullet 'Security' follows the unlinked 'Apps' bullet: unlinked bullets stay last",
		}},
		{"unsorted tree", replace("│   ├── resources.md\n│   └── security.md\n", "│   ├── security.md\n│   └── resources.md\n"), []string{
			"README.md: Repository layout tree isn't sorted under `opinions/`: resources.md follows security.md",
		}},
		{"tree without opinions", replace("├── opinions/\n", ""), []string{"README.md: Repository layout tree lists nothing under `opinions/`"}},
		{"unsorted skills", replace("| [`audit-freshness`](skills/audit-freshness/SKILL.md) | Report |\n| `vet-source` | Vet |\n", "| `vet-source` | Vet |\n| `audit-freshness` | Report |\n"), []string{
			"README.md: 'Maintenance via skills' table isn't sorted by skill name: `audit-freshness` follows `vet-source`",
		}},
		{"missing section", replace("## Maintenance via skills", "## Skills"), []string{"README.md: '## Maintenance via skills' section not found: its index check can't run"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { expect(t, ReadmeIndex, test.content, test.want...) })
	}
}
