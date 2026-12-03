package draw

import (
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"floe/internal/page"
)

// headingIDsOf returns the ids withHeadingIDs leaves on the headings of body, in order ("" for none).
func headingIDsOf(t *testing.T, body string) []string {
	t.Helper()
	tree, err := html.Parse(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	withHeadingIDs(tree)
	found, _ := headingsOf(tree)
	ids := make([]string, 0, len(found))
	for _, n := range found {
		id, _ := page.Attr(n, "id")
		ids = append(ids, id)
	}
	return ids
}

// The headings of one text take -1, -2 and on, past every id and name of the page, those after them too, and
// past the ids given before them.
func TestHeadingIDNumbers(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		body string
		want []string
	}{
		{"<h2>概要</h2><h2>概要</h2><h2>概要</h2>", []string{"概要", "概要-1", "概要-2"}},
		{`<a id="概要-2"></a><h2>概要</h2><h2>概要</h2><h2>概要</h2><h2>概要</h2>`, []string{"概要", "概要-1", "概要-3", "概要-4"}},
		{`<a name="概要-1"></a><h2>概要</h2><h2>概要</h2><h2>概要</h2>`, []string{"概要", "概要-2", "概要-3"}},
		{"<h2>概要</h2><h2>概要-1</h2><h2>概要</h2><h2>概要</h2>", []string{"概要", "概要-1", "概要-2", "概要-3"}},
		{"<h2>概要</h2><h2>概要</h2><h2>概要-1</h2><h2>概要-1</h2>", []string{"概要", "概要-1", "概要-1-1", "概要-1-2"}},
		{"<h2>概要-1</h2><h2>概要</h2><h2>概要</h2>", []string{"概要-1", "概要", "概要-2"}},
		{`<h2>概要</h2><h2>概要</h2><h2 id="概要-2">x</h2><h2>概要</h2>`, []string{"概要", "概要-1", "概要-2", "概要-3"}},
		{"<h2>a</h2><h2>a</h2><h2>a-1</h2><h2>a-1</h2><h2>a</h2><h2>a-1-1</h2>", []string{"a", "a-1", "a-1-1", "a-1-2", "a-2", "a-1-1-1"}},
		{`<p id="a-1">x</p><h2>a</h2><h2>a</h2><p id="a-3"></p><h2>a</h2><h2>a</h2>`, []string{"a", "a-2", "a-4", "a-5"}},
		{`<h2>a</h2><h2>a</h2><h2>a</h2><p id="a-2"></p>`, []string{"a", "a-1", "a-3"}},
		{"<h2>A</h2><h2>a</h2><h2>a 1</h2><h2>a</h2>", []string{"a", "a-1", "a-1-1", "a-2"}},
		{
			strings.Repeat("<h2>a</h2>", 11) + "<h2>a-10</h2><h2>a-1-0</h2>",
			[]string{"a", "a-1", "a-2", "a-3", "a-4", "a-5", "a-6", "a-7", "a-8", "a-9", "a-10", "a-10-1", "a-1-0"},
		},
		{`<h2 id="">a</h2><h2>a</h2><h2>!!</h2><h2>a</h2>`, []string{"a", "a-1", "", "a-2"}},
	} {
		if got := headingIDsOf(t, c.body); !slices.Equal(got, c.want) {
			t.Errorf("%s: ids %q, want %q", c.body, got, c.want)
		}
	}
}

// Headings of one text are given their ids in time growing with their number, not its square: twice the
// headings make about twice the allocations (the id tried for each number is a new string).
func TestHeadingIDsLinear(t *testing.T) { //nolint:paralleltest // AllocsPerRun counts the whole process's allocations
	allocs := func(n int) float64 {
		body := strings.Repeat("<h2>概要</h2>", n)
		return testing.AllocsPerRun(1, func() {
			tree, err := html.Parse(strings.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			withHeadingIDs(tree)
		})
	}
	if few, many := allocs(2000), allocs(4000); many/few >= 3 {
		t.Errorf("2000 headings of one text made %v allocations, 4000 made %v: more than linear", few, many)
	}
}
