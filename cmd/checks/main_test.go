package main

import (
	"io"
	"io/fs"
	"testing"
	"testing/fstest"
)

// CI and the skills read these exit codes (agents/checks.md: Scripts).
func TestRunExitCodes(t *testing.T) {
	root := func(readme string) fstest.MapFS {
		return fstest.MapFS{
			"AGENTS.md":            {},
			"go.mod":               {},
			"README.md":            {Data: []byte(readme)},
			"opinions/security.md": {},
			"skills/vet-source":    {Mode: fs.ModeDir},
		}
	}
	indexed := "## Scope\n\n- **[Security](opinions/security.md):** contexts\n\n## Repository layout\n\n├── opinions/\n│   └── security.md\n\n## Maintenance via skills\n\n| `vet-source` | Vet |\n"
	unreadable := root(indexed)
	delete(unreadable, "README.md")
	noSkills := root(indexed)
	delete(noSkills, "skills/vet-source")

	tests := []struct {
		name string
		args []string
		fsys fstest.MapFS
		want int
	}{
		{"clean", []string{"validate-readme-index"}, root(indexed), 0},
		{"findings", []string{"validate-readme-index"}, root(""), 1},
		{"unreadable file", []string{"validate-readme-index"}, unreadable, 1},
		{"missing directory", []string{"validate-readme-index"}, noSkills, 1},
		{"wrong directory", []string{"validate-readme-index"}, fstest.MapFS{}, 2},
		{"unknown check", []string{"validate-everything"}, root(indexed), 2},
		{"no arguments", nil, root(indexed), 2},
		{"extra argument", []string{"validate-sources", "x"}, root(indexed), 2},
		{"site with no directory", []string{"build-site"}, root(indexed), 2},
		{"snapshot with one file", []string{"snapshot-releases", "stable.txt"}, root(indexed), 2},
		{"snapshot it can't read", []string{"snapshot-releases", "missing.txt", "missing.yaml"}, root(indexed), 1},
		{"site it can't read", []string{"build-site", t.TempDir()}, unreadable, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := run(test.args, test.fsys, io.Discard, io.Discard); got != test.want {
				t.Errorf("run(%q) = %d, want %d", test.args, got, test.want)
			}
		})
	}
}
