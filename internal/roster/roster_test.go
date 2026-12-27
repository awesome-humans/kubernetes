package roster

import (
	"slices"
	"strings"
	"testing"
)

const valid = `# Awesome humans

## Citable: quotable in opinions and templates

The table lists 3 sources: 2 people and 1 publications.

| ID | Kind | Source | Focus | Since |
| --- | --- | --- | --- | --- |
| ` + "`ada`" + ` | person | [Ada: Blog](https://example.org/a) | Security | 2014 |
| ` + "`bea`" + ` | person | [Bea: Blog](https://example.org/b) | Networking | 2017 |
| ` + "`kubernetes-docs`" + ` | publication | [Docs](https://example.org/d) | All | 2015 |

## Watch list

| ID | Kind | Source | Focus | Since |
| --- | --- | --- | --- | --- |
| ` + "`newcomer`" + ` | person | [New](https://example.org/n) | GitOps | 2025 |

## Opted out

| ID | Kind | Source | Focus | Since |
| --- | --- | --- | --- | --- |
| ` + "`zed`" + ` | person | [Zed](https://example.org/z) | CI | 2015 |

## Source notes

### ` + "`ada`" + `: Citable, **Corroborate.**

Notes.

### ` + "`bea`" + `: Citable

**Discovery-only.** Links to primary sources.

## Decision log
`

func TestParse(t *testing.T) {
	roster, findings := Parse(valid)
	if len(findings) != 0 {
		t.Fatalf("findings = %q, want none", findings)
	}
	want := map[string]Source{
		"ada":             {Standing: Citable, Corroborate: true},
		"bea":             {Standing: Citable, DiscoveryOnly: true},
		"kubernetes-docs": {Standing: Citable},
		"newcomer":        {Standing: WatchList},
		"zed":             {Standing: OptedOut},
	}
	for id, source := range want {
		if got := roster.Sources[id]; got != source {
			t.Errorf("Sources[%q] = %+v, want %+v", id, got, source)
		}
	}
	if len(roster.Sources) != len(want) || roster.Tables != 3 || roster.Notes != 2 {
		t.Errorf("got %d sources, %d tables, %d notes; want 5, 3, 2", len(roster.Sources), roster.Tables, roster.Notes)
	}
}

func TestParseFindings(t *testing.T) {
	const file = "AWESOME-HUMANS.md: "
	tests := []struct {
		name, old, new string
		want           []string
	}{
		{"no count sentence", "The table lists", "It lists", []string{"'## Citable' has no sentence of the form 'The table lists N sources: N people and N publications.'"}},
		{"wrong count", "2 people", "3 people", []string{"'## Citable' says it lists 3 sources: 3 people and 1 publications, but the table has 3 sources: 2 people and 1 publications"}},
		{"duplicate row", "| `newcomer` |", "| `ada` |", []string{"source id 'ada' appears on more than one row: ids are unique"}},
		{"unsorted table", "| `kubernetes-docs` |", "| `aaa` |", []string{"'Citable: quotable in opinions and templates' isn't sorted by id: 'aaa' follows 'bea'"}},
		{"unknown kind", "| `newcomer` | person |", "| `newcomer` | podcast |", []string{"the row for 'newcomer' has Kind 'podcast', not 'person' or 'publication'"}},
		{"short row", " | GitOps | 2025 |", " |", []string{"the row for 'newcomer' has 3 cells, not the 5 of id, Kind, Source, Focus and Since"}},
		{"orphaned notes", "### `bea`", "### `nobody`", []string{"'## Source notes' has a section for 'nobody', which is on no roster table"}},
		{"notes for an opted-out source", "### `bea`", "### `zed`", []string{"'## Source notes' has a section for 'zed', which has opted out: delete the section"}},
		{"repeated and unsorted notes", "## Decision log", "### `ada`: again\n", []string{
			"source id 'ada' has more than one notes section",
			"'## Source notes' isn't sorted by id: 'ada' follows 'bea'",
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			text := strings.Replace(valid, test.old, test.new, 1)
			if text == valid {
				t.Fatalf("the test changes nothing: %q isn't in the roster", test.old)
			}
			_, findings := Parse(text)
			var want []string
			for _, finding := range test.want {
				want = append(want, file+finding)
			}
			if !slices.Equal(findings, want) {
				t.Errorf("findings = %q, want %q", findings, want)
			}
		})
	}
}

func TestParseEmpty(t *testing.T) {
	_, findings := Parse("# Awesome humans\n")
	if want := "AWESOME-HUMANS.md: no source rows parsed: roster tables may have changed shape"; !slices.Contains(findings, want) {
		t.Errorf("findings = %q, want %q among them", findings, want)
	}
}
