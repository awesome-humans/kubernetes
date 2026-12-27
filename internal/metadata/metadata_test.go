package metadata

import (
	"slices"
	"strings"
	"testing"
)

func TestParseFrontmatter(t *testing.T) {
	fields, err := ParseFrontmatter("---\ntargets: [kubernetes-1.38]\nlast-reviewed: 2026-12-27 # checked\nsources:\n  - kubernetes-blog\n  - kubernetes-docs\nstatus:\n---\n# Title\n")
	if err != nil {
		t.Fatalf("ParseFrontmatter() error: %v", err)
	}
	if got, want := fields["last-reviewed"].Text, "2026-12-27"; got != want {
		t.Errorf("last-reviewed = %q, want %q", got, want)
	}
	if got, want := fields["sources"].IDs(), []string{"kubernetes-blog", "kubernetes-docs"}; !slices.Equal(got, want) {
		t.Errorf("sources = %q, want %q", got, want)
	}
	if !fields["status"].IsEmpty() {
		t.Errorf("status = %+v, want it empty", fields["status"])
	}
}

func TestParseFrontmatterErrors(t *testing.T) {
	tests := []struct {
		name, text, want string
	}{
		{"no block", "# Title\n", "missing frontmatter block"},
		{"unterminated", "---\ntargets: [kubernetes-1.38]\n", "unterminated frontmatter block"},
		{"scalar", "---\njust text\n---\n", "frontmatter isn't a YAML mapping"},
		{"repeated field", "---\nsources: [a]\nsources: [b]\n---\n", "frontmatter repeats the field 'sources'"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := ParseFrontmatter(test.text)
			if err == nil || err.Error() != test.want {
				t.Errorf("ParseFrontmatter(%q) error = %v, want %q", test.text, err, test.want)
			}
		})
	}
}

func TestParseFrontmatterInvalidYAML(t *testing.T) {
	_, err := ParseFrontmatter("---\ntargets: [a]\nsources: \"a\" b\n---\n")
	if err == nil || !strings.HasPrefix(err.Error(), "frontmatter isn't valid YAML: ") {
		t.Fatalf("error = %v, want a YAML error", err)
	}
	if !strings.Contains(err.Error(), "line 3") {
		t.Errorf("error = %q, want it to name line 3 of the file", err)
	}
}

func TestParseHeader(t *testing.T) {
	text := "\ufeff# " + Marker + " | targets: kubernetes-1.38 | last-reviewed: 2026-12-27 | sources: kubernetes-blog, kubernetes-docs\napiVersion: v1\n"
	fields, err := ParseHeader(text)
	if err != nil {
		t.Fatalf("ParseHeader() error: %v", err)
	}
	if got, want := fields["targets"].Text, "kubernetes-1.38"; got != want {
		t.Errorf("targets = %q, want %q", got, want)
	}
	if got, want := fields["sources"].IDs(), []string{"kubernetes-blog", "kubernetes-docs"}; !slices.Equal(got, want) {
		t.Errorf("sources = %q, want %q", got, want)
	}
}

func TestParseHeaderErrors(t *testing.T) {
	tests := []struct {
		name, text, want string
	}{
		{"no comment", "apiVersion: v1\n", "first line has no comment header"},
		{"another marker", "# awesome-humans/rust template | targets: rust-1.99\n", "header doesn't open with '" + Marker + "'"},
		{"no colon", "# " + Marker + " | targets\n", "header segment 'targets' isn't 'key: value'"},
		{"repeated field", "# " + Marker + " | sources: a | sources: b\n", "header repeats the field 'sources'"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := ParseHeader(test.text)
			if err == nil || err.Error() != test.want {
				t.Errorf("ParseHeader(%q) error = %v, want %q", test.text, err, test.want)
			}
		})
	}
}
