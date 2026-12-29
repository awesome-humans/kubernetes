package repo

import (
	"slices"
	"testing"
	"testing/fstest"
)

func TestReadNormalisesLineEndings(t *testing.T) {
	fsys := fstest.MapFS{"README.md": {Data: []byte("a\r\nb\n")}}
	got, err := Read(fsys, "README.md")
	if err != nil {
		t.Fatalf("Read() error: %v", err)
	}
	if want := "a\nb\n"; got != want {
		t.Errorf("Read() = %q, want %q", got, want)
	}
}

func TestWithHeaderLeavesOutJSON(t *testing.T) {
	templates := []string{"templates/deployment.yaml", "templates/schema.JSON"}
	if got, want := WithHeader(templates), []string{"templates/deployment.yaml"}; !slices.Equal(got, want) {
		t.Errorf("WithHeader(%q) = %q, want %q", templates, got, want)
	}
}

func TestListsSkipWhatIsNotAResource(t *testing.T) {
	fsys := fstest.MapFS{
		"opinions/security.md":            {},
		"opinions/ci.md":                  {},
		"opinions/notes.txt":              {},
		"opinions/drafts/x.md":            {},
		"research/.gitkeep":               {},
		"skills/README.md":                {},
		"skills/vet-source/SKILL.md":      {},
		"templates/deployment.yaml":       {},
		"templates/base/.kube-linter.yml": {},
		"templates/schema.json":           {},
	}
	tests := []struct {
		name string
		list func() ([]string, error)
		want []string
	}{
		{"Opinions", func() ([]string, error) { return Opinions(fsys) }, []string{"opinions/ci.md", "opinions/security.md"}},
		{"Research", func() ([]string, error) { return Research(fsys) }, nil},
		{"Skills", func() ([]string, error) { return Skills(fsys) }, []string{"vet-source"}},
		{"Templates", func() ([]string, error) { return Templates(fsys) }, []string{"templates/base/.kube-linter.yml", "templates/deployment.yaml", "templates/schema.json"}},
	}
	for _, test := range tests {
		got, err := test.list()
		if err != nil || !slices.Equal(got, test.want) {
			t.Errorf("%s() = %q, %v, want %q", test.name, got, err, test.want)
		}
	}
}
