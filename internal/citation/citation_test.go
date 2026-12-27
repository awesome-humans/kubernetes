package citation

import "testing"

func TestStrip(t *testing.T) {
	tests := []struct{ name, text, want string }{
		{
			"citation",
			"Set a memory limit ([bea: Title](../AWESOME-HUMANS.md#bea)).",
			"Set a memory limit.",
		},
		{
			"several links and a note",
			"It's fine ([A: B](https://a.example/), [C](https://c.example/)), and so is this ([D: E (F)](https://d.example/), read 2026-12-27; editor's probe).",
			"It's fine, and so is this.",
		},
		{
			"quote that ends its sentence",
			`It says "set requests." ([A: B](https://a.example/)). Next.`,
			`It says "set requests." Next.`,
		},
		{
			"back-references",
			`It's "the usual choice" (the same post). It fails (Kubernetes: Pod Security Standards, above), and so does this (` + "`bea`" + `, 2026-12-01, above).`,
			`It's "the usual choice". It fails, and so does this.`,
		},
		{
			"citation that opens a line",
			"([A: B](https://a.example/)) Next.",
			"Next.",
		},
		{
			"line of citations between blank lines",
			"| a | b |\n\n([A: B](https://a.example/))\n\nNext.",
			"| a | b |\n\nNext.",
		},
		{
			"house block",
			"/// house | alice\n\n**House:** Set it ([A: B](https://a.example/)).\n\n///\n",
			"/// house | alice\n\n**House:** Set it.\n\n///\n",
		},
		{"text beyond ASCII", "Naïve — “yes” ([A](https://a.example/)) é", "Naïve — “yes” é"},
	}
	unchanged := map[string]string{
		"other parentheses":        "Use `runAsUser` (not 0), as shown above (in the table), or the same way (see below).",
		"link in the prose":        "Read [security.md](security.md#pods), as [Bea: Title](https://a.example/) shows (see [this](https://b.example/)).",
		"code":                     "Write `f([x](y))` here.\n\n```yaml\na: g([b](c))\n```\n",
		"part named above":         "Set `fsGroup` (in the same Pod's `securityContext`, above).",
		"link that opens a clause": "Attach to it ([`kubectl debug`](https://a.example/) adds a container).",
		"unclosed group":           "Unclosed ([A: B](https://a.example/), and more",
	}
	for name, text := range unchanged {
		tests = append(tests, struct{ name, text, want string }{name, text, text})
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Strip(test.text); got != test.want {
				t.Errorf("got  %q\nwant %q", got, test.want)
			}
		})
	}
}
