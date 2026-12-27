// Package metadata parses the fields each resource records, in either syntax that
// agents/metadata.md defines: YAML frontmatter in opinions/ and research/, and a first-line
// comment header in templates/. Both parse to the same type, so one check covers both.
package metadata

import (
	"errors"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Marker is the literal that every template header opens with, inside its comment.
const Marker = "awesome-humans/kubernetes template"

// Fields holds a resource's metadata by field name.
type Fields map[string]Value

// Kind says what a Value holds.
type Kind int

// The kinds of value. Other is one that no field allows, such as a mapping.
const (
	Null Kind = iota
	Text
	List
	Other
)

// Value is one field's value, as it's written. A date or a number stays as text.
type Value struct {
	Kind  Kind
	Text  string
	Items []string
}

// IsEmpty reports whether the value holds nothing. A field that's present but empty is as much
// a gap as a missing one.
func (v Value) IsEmpty() bool {
	switch v.Kind {
	case Null:
		return true
	case Text:
		return v.Text == ""
	case List:
		return len(v.Items) == 0
	default:
		return false
	}
}

// IDs returns a list's items, or the comma-separated items in a header's text. Each is trimmed,
// and a blank one is kept, so a check can report it.
func (v Value) IDs() []string {
	items := v.Items
	if v.Kind == Text && v.Text != "" {
		items = strings.Split(v.Text, ",")
	}
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = strings.TrimSpace(item)
	}
	return ids
}

// ParseFrontmatter parses a Markdown file's YAML frontmatter.
func ParseFrontmatter(text string) (Fields, error) {
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return nil, errors.New("missing frontmatter block")
	}
	body, _, ok := strings.Cut(rest, "\n---")
	if !ok {
		return nil, errors.New("unterminated frontmatter block")
	}

	var document yaml.Node
	// The body starts on line 2 of the file. The newline keeps the parser's line numbers in
	// step with the file's.
	if err := yaml.Unmarshal([]byte("\n"+body), &document); err != nil {
		return nil, fmt.Errorf("frontmatter isn't valid YAML: %w", err)
	}
	if len(document.Content) != 1 || document.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("frontmatter isn't a YAML mapping")
	}

	fields := Fields{}
	// A mapping node holds its keys and values in turn.
	pairs := document.Content[0].Content
	for i := 0; i+1 < len(pairs); i += 2 {
		key := pairs[i].Value
		if _, ok := fields[key]; ok {
			return nil, fmt.Errorf("frontmatter repeats the field '%s'", key)
		}
		fields[key] = valueOf(pairs[i+1])
	}
	return fields, nil
}

func valueOf(node *yaml.Node) Value {
	switch node.Kind {
	case yaml.ScalarNode:
		if node.ShortTag() == "!!null" {
			return Value{Kind: Null}
		}
		return Value{Kind: Text, Text: node.Value}
	case yaml.SequenceNode:
		items := make([]string, len(node.Content))
		for i, item := range node.Content {
			items[i] = valueOf(item).Text
		}
		return Value{Kind: List, Items: items}
	default:
		return Value{Kind: Other}
	}
}

// ParseHeader parses the comment on a template's first line:
//
//	# awesome-humans/kubernetes template | targets: kubernetes-1.38 | last-reviewed: … | …
func ParseHeader(text string) (Fields, error) {
	line, _, _ := strings.Cut(strings.TrimPrefix(text, "\ufeff"), "\n")
	body, ok := strings.CutPrefix(strings.TrimSpace(line), "#")
	if !ok {
		return nil, errors.New("first line has no comment header")
	}
	segments, ok := strings.CutPrefix(strings.TrimSpace(body), Marker)
	if !ok {
		return nil, fmt.Errorf("header doesn't open with '%s'", Marker)
	}

	fields := Fields{}
	for segment := range strings.SplitSeq(segments, "|") {
		segment = strings.TrimSpace(segment)
		if segment == "" {
			continue
		}
		key, value, ok := strings.Cut(segment, ":")
		if !ok {
			return nil, fmt.Errorf("header segment '%s' isn't 'key: value'", segment)
		}
		key = strings.TrimSpace(key)
		if _, ok := fields[key]; ok {
			return nil, fmt.Errorf("header repeats the field '%s'", key)
		}
		fields[key] = Value{Kind: Text, Text: strings.TrimSpace(value)}
	}
	return fields, nil
}
