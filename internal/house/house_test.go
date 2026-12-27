package house

import (
	"slices"
	"testing"
)

func TestSpans(t *testing.T) {
	tests := []struct {
		name, file, text string
		spans            []Span
		findings         []string
	}{
		{
			name:  "blocks",
			file:  "opinions/x.md",
			text:  "/// house | alice\n\n**House:** x\n\n///\n\n/// house | bob\n\nUnmarked.\n\n///\n",
			spans: []Span{{Profile: "alice", Start: 0, End: 4, Marked: true}, {Profile: "bob", Start: 6, End: 10}},
		},
		{
			name: "markers inside a fence",
			file: "opinions/x.md",
			text: "````text\n```\n/// house | nobody\n///\n````\n",
		},
		{
			name:  "region",
			file:  "templates/deployment.yaml",
			text:  "spec:\n  # house:alice begin\n  # **House:** x\n  # house:alice end\n",
			spans: []Span{{Profile: "alice", Start: 1, End: 3, Marked: true}},
		},
		{
			name:     "never closes",
			file:     "opinions/x.md",
			text:     "/// house | alice\n\n**House:** x\n",
			findings: []string{"opinions/x.md:1: house:alice never closes"},
		},
		{
			name:     "nested",
			file:     "opinions/x.md",
			text:     "/// house | alice\n/// house | bob\n**House:** x\n///\n",
			spans:    []Span{{Profile: "alice", Start: 0, End: 3, Marked: true}},
			findings: []string{"opinions/x.md:2: house:bob opens inside house:alice, which hasn't closed"},
		},
		{
			name:     "reserved profile",
			file:     "opinions/x.md",
			text:     "/// house | none\n**House:** x\n///\n",
			spans:    []Span{{Profile: "none", Start: 0, End: 2, Marked: true}},
			findings: []string{"opinions/x.md:1: 'none' isn't a profile id: use lowercase words joined by hyphens, other than none"},
		},
		{
			name: "mismatched region end",
			file: "templates/deployment.yaml",
			text: "# house:alice begin\n# house:bob end\n",
			findings: []string{
				"templates/deployment.yaml:2: house:bob ends, but the open region is house:alice",
				"templates/deployment.yaml:1: house:alice never closes",
			},
		},
		{
			name:     "region end without a start",
			file:     "templates/deployment.yaml",
			text:     "# house:alice end\n",
			findings: []string{"templates/deployment.yaml:1: a house region closes, but none is open"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			spans, findings := Spans(test.file, test.text)
			if !slices.Equal(spans, test.spans) {
				t.Errorf("spans = %+v, want %+v", spans, test.spans)
			}
			if !slices.Equal(findings, test.findings) {
				t.Errorf("findings = %q, want %q", findings, test.findings)
			}
		})
	}
}
