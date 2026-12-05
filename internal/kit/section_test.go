package kit_test

import (
	"strings"
	"testing"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"

	"floe/docs"
	"floe/internal/kit"
)

// A section goes from its heading's line to the next heading of its level or a higher one, read from the Markdown's
// tree: not cut at a deeper heading, a line of fenced code like a heading, or a heading in a quote or list; a setext
// heading of one or more lines is found by its first line, and CRLF lines are kept as they are. A section of no such
// heading is floe's failure.
func TestWithoutSection(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ name, md, want string }{
		{"middle", "# D\n\n## A\n\na\n\n## Tasks\n\nt\n\n### Sub\n\ns\n\n```\n## Fake\n```\n\n## B\n\nb\n", "# D\n\n## A\n\na\n\n## B\n\nb\n"},
		{"last", "## A\n\na\n\n## Tasks\n\nt\n", "## A\n\na\n\n"},
		{"to a level 1", "## Tasks\n\nt\n\n# Next\n", "# Next\n"},
		{"setext", "A\n-\n\nTasks\n---\n\nt\n\nB\n-\n", "A\n-\n\nB\n-\n"},
		{"setext ends it", "## Tasks\n\nt\n\nTwo\nlines\n---\n", "Two\nlines\n---\n"},
		{"crlf", "## A\r\n\r\n## Tasks\r\n\r\nt\r\n\r\n## B\r\n", "## A\r\n\r\n## B\r\n"},
		{"not in a quote or list", "## Tasks\n\n> ## Q\n\n- ## L\n\nt\n\n## B\n", "## B\n"},
		{"level 3 to a level 3", "## A\n\n### Tasks\n\nt\n\n#### Deeper\n\nd\n\n### C\n", "## A\n\n### C\n"},
		{"level 3 to a level 2", "## A\n\n### Tasks\n\nt\n\n## B\n", "## A\n\n## B\n"},
		{"level 3 to a level 1", "### Tasks\n\nt\n\n# One\n", "# One\n"},
		{"level 3, the last", "## A\n\na\n\n### Tasks\n\nt\n", "## A\n\na\n\n"},
	} {
		got, err := kit.WithoutSection([]byte(c.md), "Tasks")
		if err != nil || string(got) != c.want {
			t.Errorf("%s: %q, %v; want %q", c.name, got, err, c.want)
		}
	}
	for _, md := range []string{"## A\n", "#### Tasks of mine\n", "> ## Tasks\n", "```\n## Tasks\n```\n", "## Tasks of mine\n"} {
		if got, err := kit.WithoutSection([]byte(md), "Tasks"); err == nil {
			t.Errorf("%q: %q, want no section", md, got)
		}
	}
}

// floe guide without its Tasks section's Ask after publishing, as the task mode off prints it, and floe answers guide
// without Wait for answers or The user tells you, as the setting of Waiting for answers prints it, keep the section
// above, and name the one left out nowhere: no emphasis or link to it is left to point at nothing, and no line of it is
// left.
func TestGuideWithoutAsk(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		doc                  []byte
		heading, above, gone string
	}{
		{docs.Guide, "Ask after publishing", "\n## Tasks\n", "`floe task --slug <slug>"},
		{docs.AnswersGuide, "Wait for answers", "\n## The user tells you\n", "--wait"},
		{docs.AnswersGuide, "The user tells you", "\n## Act on the answers\n", "to tell you when they have"},
	} {
		off, err := kit.WithoutSection(c.doc, c.heading)
		if err != nil {
			t.Fatal(err)
		}
		words := string(off)
		if len(off) >= len(c.doc) || !strings.Contains(words, c.above) || strings.Contains(words, c.heading) || strings.Contains(words, c.gone) {
			t.Fatalf("the doc without %s is %d bytes of %d:\n%s", c.heading, len(off), len(c.doc), words)
		}
		anchor := "#" + strings.ReplaceAll(strings.ToLower(c.heading), " ", "-")
		err = ast.Walk(kit.PageMarkdown.Parser().Parse(text.NewReader(off)), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
			if !entering {
				return ast.WalkContinue, nil
			}
			if e, ok := n.(*ast.Emphasis); ok && plainText(e, off) == c.heading {
				t.Errorf("the guide without %s names *%[1]s*", c.heading)
			}
			if l, ok := n.(*ast.Link); ok && strings.EqualFold(string(l.Destination), anchor) {
				t.Errorf("the guide without %s links %s", c.heading, anchor)
			}
			return ast.WalkContinue, nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
