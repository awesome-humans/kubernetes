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

func TestCopy(t *testing.T) {
	const (
		blocks  = "\n# Title\n\nSourced.\n\n/// house | alice\n\n**House:** Alice's.\n\n///\n\n/// house | bob\n\n**House:** Bob's.\n\n///\n\nMore.\n"
		opinion = "---\nsources: [house:alice, house:bob, kubernetes-docs]\n---\n" + blocks
		header  = "# awesome-humans/kubernetes template | sources: house:alice, kubernetes-docs | targets: kubernetes-1.38\n"
		region  = "spec:\n  # house:alice begin\n  # **House:** x\n  replicas: 3\n  # house:alice end\n"
	)
	tests := []struct{ name, file, text, profile, want string }{
		{
			"opinion with no profile", "opinions/x.md", opinion, "",
			"---\nsources: [kubernetes-docs]\n---\n\n# Title\n\nSourced.\n\nMore.\n",
		},
		{
			"opinion for a profile", "opinions/x.md", opinion, "bob",
			"---\nsources: [house:bob, kubernetes-docs]\n---\n\n# Title\n\nSourced.\n\n/// house | bob\n\n**House:** Bob's.\n\n///\n\nMore.\n",
		},
		{
			"wrapped list", "opinions/x.md",
			"---\nsources:\n  [\n    house:alice,\n    house:bob,\n    kubernetes-docs,\n  ]\ntargets: [kubernetes-1.38]\n---\n" + blocks, "",
			"---\nsources: [kubernetes-docs]\ntargets: [kubernetes-1.38]\n---\n\n# Title\n\nSourced.\n\nMore.\n",
		},
		{
			"block list", "opinions/x.md",
			"---\ntargets: [kubernetes-1.38]\nsources:\n- house:alice\n- house:bob\n- kubernetes-docs\n---\n" + blocks, "",
			"---\ntargets: [kubernetes-1.38]\nsources: [kubernetes-docs]\n---\n\n# Title\n\nSourced.\n\nMore.\n",
		},
		{
			"template with no profile", "templates/x.yaml", header + region, "",
			"# awesome-humans/kubernetes template | sources: kubernetes-docs | targets: kubernetes-1.38\nspec:\n",
		},
		{
			"template for a profile", "templates/x.yaml", header + region, "alice",
			header + "spec:\n  # **House:** x\n  replicas: 3\n",
		},
		{
			"header that names only the profile", "templates/x.yaml",
			"# awesome-humans/kubernetes template | sources: house:alice\n" + region, "",
			"# awesome-humans/kubernetes template | sources:\nspec:\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Copy(test.file, test.text, test.profile); got != test.want {
				t.Errorf("got  %q\nwant %q", got, test.want)
			}
		})
	}
}

func TestProfiles(t *testing.T) {
	text := "# house:bob begin\n# house:bob end\n# house:../.. begin\n# house:../.. end\n# house:alice begin\n# house:alice end\n# house:bob begin\n# house:bob end\n"
	profiles, findings := Profiles("templates/x.yaml", text)
	if want := []string{"alice", "bob"}; !slices.Equal(profiles, want) {
		t.Errorf("profiles = %q, want %q", profiles, want)
	}
	if len(findings) != 1 {
		t.Errorf("findings = %q, want one for ../..", findings)
	}
}
