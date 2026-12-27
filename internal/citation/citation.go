// Package citation removes the inline citations from an opinion, for the copy that an agent
// reads to apply the rules, not to check them.
//
// A citation is a parenthesised group that opens with a link, at the end of the text it covers:
//
//	([LearnKube: Title](https://…), [Title](https://…))
//	([Title](https://…), read 2026-12-27)
//
// A back-reference to an earlier citation has no link, but the copy no longer holds what it
// names, so it goes too:
//
//	(the same post)
//	(Kubernetes: Pod Security Standards, above)
package citation

import (
	"regexp"
	"strings"

	"github.com/awesome-humans/kubernetes/internal/markdown"
)

var (
	// A link to a named thing that goes on in prose is part of the rule, not a citation:
	// ([`kubectl debug`](https://…) attaches a container).
	codeInProse = regexp.MustCompile("^\\(\\[`[^`]*`\\]\\([^)\\s]+\\)[^,;)]")
	// A source or title opens with a capital or a digit, or is an ID with a date. Any other text
	// before ", above", such as (in the same Pod, above), is prose.
	backReference = regexp.MustCompile("^\\((?:the same [a-z]+|(?:[A-Z0-9][^()\\[\\]]*|`[a-z0-9-]+`, [0-9-]{10}), above)\\)$")
)

// Strip returns the text without its citations, each removed with the space before it. Code
// stays as written.
func Strip(text string) string {
	var kept []string
	var fence markdown.Fence
	blank := false    // Whether the last line kept was blank.
	dropNext := false // Whether a blank line here would double the one before a dropped line.
	for line := range strings.SplitSeq(text, "\n") {
		stripped := line
		if !fence.Contains(line) {
			stripped = stripLine(line)
		}
		if isBlank(stripped) && !isBlank(line) {
			dropNext = blank // The line held only citations.
			continue
		}
		if isBlank(stripped) && dropNext {
			dropNext = false
			continue
		}
		dropNext = false
		blank = isBlank(stripped)
		kept = append(kept, stripped)
	}
	return strings.Join(kept, "\n")
}

func isBlank(line string) bool {
	return strings.TrimSpace(line) == ""
}

func stripLine(line string) string {
	var out strings.Builder
	rest := line
	for rest != "" {
		if rest[0] == '`' {
			end := codeSpan(rest)
			out.WriteString(rest[:end])
			rest = rest[end:]
			continue
		}
		end := citation(rest)
		if end == 0 {
			out.WriteByte(rest[0])
			rest = rest[1:]
			continue
		}

		before := strings.TrimSuffix(out.String(), " ")
		out.Reset()
		out.WriteString(before)
		rest = rest[end:]
		if before == "" {
			rest = strings.TrimPrefix(rest, " ")
		}
		// A quote that ends its own sentence, cited before the full stop, would end in two.
		if quoted := strings.TrimRight(before, `"'”*_`); quoted != "" && strings.ContainsAny(quoted[len(quoted)-1:], ".!?") {
			rest = strings.TrimPrefix(rest, ".")
		}
	}
	return out.String()
}

// citation returns the length of the citation or back-reference that text opens with, or 0.
func citation(text string) int {
	end := group(text)
	if strings.HasPrefix(text[:end], "([") && !codeInProse.MatchString(text) || backReference.MatchString(text[:end]) {
		return end
	}
	return 0
}

// group returns the length of the parenthesised group that text opens with, or 0 if it opens
// with none, or never closes it.
func group(text string) int {
	depth := 0
	for i := 0; i < len(text); {
		switch text[i] {
		case '`':
			i += codeSpan(text[i:])
			continue
		case '(':
			depth++
		case ')':
			depth--
		}
		i++
		if depth == 0 {
			if text[0] == '(' {
				return i
			}
			return 0
		}
	}
	return 0
}

// codeSpan returns the length of the code span that text opens with. One that never closes runs
// to the end.
func codeSpan(text string) int {
	run := backticks(text)
	for i := run; i < len(text); {
		if text[i] != '`' {
			i++
			continue
		}
		length := backticks(text[i:])
		i += length
		if length == run {
			return i
		}
	}
	return len(text)
}

func backticks(text string) int {
	return len(text) - len(strings.TrimLeft(text, "`"))
}
