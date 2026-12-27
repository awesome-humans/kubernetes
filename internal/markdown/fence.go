// Package markdown holds the Markdown parsing that more than one check needs.
package markdown

import (
	"regexp"
	"strings"
)

var fenceOpening = regexp.MustCompile("^\\s*(`{3,}|~{3,})")

// Fence follows a file's lines through its fenced code blocks. The zero value starts outside
// one.
type Fence struct {
	open string // The marker that opened the current block, or "" outside one.
}

// Contains reports whether the next line is in a fenced code block, or opens or closes one.
func (f *Fence) Contains(line string) bool {
	match := fenceOpening.FindStringSubmatch(line)
	if match == nil {
		return f.open != ""
	}
	marker := match[1]
	if f.open == "" {
		f.open = marker
	} else if marker[0] == f.open[0] && len(marker) >= len(f.open) && strings.TrimSpace(line) == marker {
		// A block closes on a line of its own, with the same character, at least as long as
		// it opened.
		f.open = ""
	}
	return true
}
