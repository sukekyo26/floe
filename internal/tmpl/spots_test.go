package tmpl_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"floe/internal/ask"
	"floe/internal/files"
	"floe/internal/tmpl"
)

// spotted draws src, the data file d.yaml, with k, asking for its places, and returns the page and them.
func spotted(t *testing.T, src string, o tmpl.Options) ([]byte, []ask.Spot) {
	t.Helper()
	var spots []ask.Spot
	o.Spots = func(s []ask.Spot) { spots = s }
	page, _, err := tmpl.Draw(floeKit(t), "d.yaml", []byte(src), o)
	if err != nil {
		t.Fatal(told(err))
	}
	return page, spots
}

// parsed reads page as a browser does.
func parsed(t *testing.T, page []byte) *html.Node {
	t.Helper()
	tree, err := html.Parse(strings.NewReader(string(page)))
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

// attr is the value of n's attribute key, "" for none.
func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// hasAttr reports whether n has the attribute key.
func hasAttr(n *html.Node, key string) bool {
	return slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return a.Key == key })
}

// A page drawn with its places differs from one drawn without (floe render's) by data-floe-at alone; its places are
// the pointers its elements hold, each once in the order of the page, on the box of every part of every-part but
// those of no box (script) and a part's Markdown, a part inside another holding its own.
func TestSpotsOnEveryPart(t *testing.T) {
	t.Parallel()

	const dir = "../corpus/testdata/every-part"
	src, err := os.ReadFile(filepath.Join(dir, "every-part.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	images := files.NewRoot(dir)
	t.Cleanup(func() {
		if closed := images.Close(); closed != nil {
			t.Error(closed)
		}
	})
	o := none
	o.Images = images
	plain, _, err := tmpl.Draw(floeKit(t), "d.yaml", src, o)
	if err != nil {
		t.Fatal(told(err))
	}
	page, spots := spotted(t, string(src), o)
	if strings.Contains(string(plain), "data-floe-at") {
		t.Error("a page drawn without places holds data-floe-at")
	}
	tree := parsed(t, page)
	var pointers []string
	unmarked := map[string]int{}
	nested, text := false, false
	for n := range tree.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		at := attr(n, "data-floe-at")
		if name := attr(n, "data-floe-part"); name != "" && at == "" {
			unmarked[name]++
		}
		if at == "" {
			continue
		}
		if !slices.Contains(pointers, at) {
			pointers = append(pointers, at)
		}
		text = text || hasAttr(n, "data-floe-text")
		for p := n.Parent; p != nil; p = p.Parent {
			if outer := attr(p, "data-floe-at"); outer != "" && outer != at {
				nested = true
			}
		}
	}
	for n := range tree.Descendants() {
		n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool { return a.Key == "data-floe-at" })
	}
	var b strings.Builder
	if err = html.Render(&b, tree); err != nil {
		t.Fatal(err)
	}
	var want strings.Builder
	if err = html.Render(&want, parsed(t, plain)); err != nil {
		t.Fatal(err)
	}
	if b.String() != want.String() {
		t.Error("the page drawn with places, data-floe-at taken out, is not the page drawn without")
	}
	got := make([]string, len(spots))
	for i, s := range spots {
		got[i] = s.Pointer
		if len(s.Mark) != 64 || s.Line < 1 {
			t.Errorf("place %+v: mark or line", s)
		}
	}
	if !slices.Equal(got, pointers) {
		t.Errorf("places\n%v\nthe page's pointers\n%v", got, pointers)
	}
	// The boxes of no item: a cell's is a pill's inside a table's; the table of a part's Markdown, chart's details and
	// table are drawn by a part.html inside its own box.
	if names := slices.Sorted(maps.Keys(unmarked)); !slices.Equal(names, []string{"cell", "details", "table"}) {
		t.Errorf("boxes of no place by part: %v", unmarked)
	}
	if !nested || !text {
		t.Errorf("a place in another's: %v; a part's Markdown placed: %v", nested, text)
	}
}

// A template's own Markdown takes its place; a part of no box (script), an item of format html, a pointer the data's
// HTML writes, an item page.html does not draw, and Markdown part.html draws by its function (note's text) take none.
func TestSpotsTaken(t *testing.T) {
	t.Parallel()

	page := "<!doctype html>\n<html lang=\"{{.Lang}}\"><head><title>{{.Title}}</title></head>\n<body>\n" +
		"{{.Data.text}}{{.Data.note}}{{.Data.s}}{{.Data.h}}\n</body></html>\n"
	schema := `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": {
"text": {"type": "string", "format": "markdown"}, "note": {"$ref": "floe:///parts/note.json"},
"hidden": {"$ref": "floe:///parts/note.json"}, "s": {"$ref": "floe:///parts/script.json"},
"h": {"type": "string", "format": "html"}}}`
	k := ownKit(t, nil, mine(page, schema, nil))
	src := "lang: en\ntemplate: mine\ntext: A *b*.\nnote: {text: N}\nhidden: {text: H}\n" +
		"s: {js: 'function (el) {}'}\nh: '<p data-floe-at=\"#/note\">x</p><div data-floe-part=\"note\" data-floe-at=\"#/h\">y</div>'\n"
	var spots []ask.Spot
	o := none
	o.Spots = func(s []ask.Spot) { spots = s }
	drawn, _, err := tmpl.Draw(k, "d.yaml", []byte(src), o)
	if err != nil {
		t.Fatal(told(err))
	}
	if len(spots) != 2 {
		t.Fatalf("places %+v\n%s", spots, drawn)
	}
	want := []ask.Spot{
		{Pointer: "#/text", Mark: spots[0].Mark, Line: 3, Head: "A b ."},
		{Pointer: "#/note", Mark: spots[1].Mark, Line: 4, Head: "Note: N"},
	}
	if !slices.Equal(spots, want) {
		t.Errorf("places\n%+v\nwant\n%+v", spots, want)
	}
	if !strings.Contains(string(drawn), `<div data-floe-markdown="" data-floe-at="#/text">`) {
		t.Errorf("a template's Markdown not placed:\n%s", drawn)
	}
	if !strings.Contains(string(drawn), `<div data-floe-part="note" data-floe-at="#/h">`) {
		t.Errorf("the data's HTML written over:\n%s", drawn)
	}
}

// The mark of a value is of its JSON: 1 and 1.0 alike, the keys of a map in any order alike, 1 and 2 not.
func TestSpotMarks(t *testing.T) {
	t.Parallel()

	marks := func(values string) []string {
		t.Helper()
		_, spots := spotted(t, "template: report\nlang: en\nsections:\n  - parts:\n"+values, none)
		got := make([]string, len(spots))
		for i, s := range spots {
			got[i] = s.Mark
		}
		return got
	}
	got := marks("      - bars: [{label: a, value: 1}]\n      - bars: [{value: 1.0, label: a}]\n" +
		"      - bars: [{label: a, value: 2}]\n")
	if len(got) != 3 || got[0] != got[1] || got[0] == got[2] {
		t.Errorf("marks %v: want the first two alike, the third not", got)
	}
	// Two values fmt writes alike
	if got = marks("      - keys: [{keys: [\"a b\"], text: k}]\n      - keys: [{keys: [a, b], text: k}]\n"); len(got) < 2 ||
		got[0] == got[len(got)/2] {
		t.Errorf("marks %v: want the two keys apart", got)
	}
}

// A place's head is the text its box shows, on one line, cut at 24 characters; for a box of no text (an image), the
// first text of its value as written, the keys of a map in their order in the data file. Its text is as the page shows
// it, a character reference read once.
func TestSpotHeads(t *testing.T) {
	t.Parallel()

	images := files.NewRoot("../corpus/testdata/every-part")
	t.Cleanup(func() {
		if closed := images.Close(); closed != nil {
			t.Error(closed)
		}
	})
	o := none
	o.Images = images
	_, spots := spotted(t, "template: report\nlang: en\nsections:\n  - parts:\n"+
		"      - details:\n          title: Zed first\n          parts: [{text: \"alpha  beta\\ngamma\"}]\n"+
		"      - text: abcdefghijklmnopqrstuvwxyz\n      - image: {file: shots/moved.png, alt: Zed}\n"+
		"      - text: '&amp;lt;b&amp;gt; shown'\n", o)
	got := make([]string, len(spots))
	for i, s := range spots {
		got[i] = s.Head
	}
	want := []string{
		"Zed first alpha beta gam…", "alpha beta gamma", "alpha beta gamma", "abcdefghijklmnopqrstuvwx…", "shots/moved.png",
		"&lt;b&gt; shown",
	}
	if !slices.Equal(got, want) {
		t.Errorf("heads %q, want %q", got, want)
	}
}

// Each of floe's templates names, by place, the fields page.html draws itself: its title, a line of text and each item
// of a list. Drawn with no table, a page keeps none of them.
func TestTemplatesPlaceFields(t *testing.T) {
	t.Parallel()

	want := map[string][]string{
		"adr":        {"title", "alternatives/0", "consequences/good/0", "consequences/bad/0"},
		"design":     {"title", "summary", "users/0", "flow/0", "screens/0", "colors/0", "type/0", "components/0", "copy/0", "accessibility/0", "open/0"},
		"handoff":    {"title", "summary", "done/0", "doing/0", "next/0", "notes/0"},
		"meeting":    {"title", "decided/0", "actions/0"},
		"postmortem": {"title", "summary", "lessons/good/0", "lessons/bad/0", "lessons/lucky/0", "actions/0"},
		"prd":        {"title", "summary", "goals/0", "scope/in/0", "scope/out/0", "actors/0", "functional/0", "nonfunctional/0", "constraints/0", "glossary/0", "open/0"},
		"report":     {"title", "eyebrow", "lead"},
		"runbook":    {"title", "summary", "needs/0", "caution"},
		"slides":     {"title", "subtitle"},
		"tech-spec":  {"title", "summary", "goals/0", "non_goals/0", "decided/0", "impact/0", "security/0", "testing/0", "monitoring/0", "risks/0", "open/0"},
	}
	dir := filepath.Join("..", "corpus", "testdata", "example")
	images := files.NewRoot(dir)
	t.Cleanup(func() {
		if closed := images.Close(); closed != nil {
			t.Error(closed)
		}
	})
	for name, fields := range want {
		src, err := os.ReadFile(filepath.Join(dir, name+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		o := none
		o.Images = images
		page, spots := spotted(t, string(src), o)
		tree := parsed(t, page)
		for _, field := range fields {
			pointer := "#/" + field
			if !slices.ContainsFunc(spots, func(s ask.Spot) bool { return s.Pointer == pointer && s.Head != "" }) {
				t.Errorf("%s: no place %s with a head", name, pointer)
			}
			found := false
			for n := range tree.Descendants() {
				found = found || n.Type == html.ElementNode && attr(n, "data-floe-at") == pointer
			}
			if !found {
				t.Errorf("%s: no element names %s", name, pointer)
			}
		}
		plain, _, err := tmpl.Draw(floeKit(t), "d.yaml", src, o)
		if err != nil {
			t.Fatal(told(err))
		}
		if strings.Contains(string(plain), "data-floe-at") {
			t.Errorf("%s: a page drawn with no table names a place", name)
		}
	}
}

// place names a value in its element's start tag, its pointer escaped as the attribute's value, kept by the drawing
// that keeps places alone, and headed by the element's text; it is refused, in both drawings, at its line in page.html,
// for a path to no value or a step of a key or an index of neither kind.
func TestPlace(t *testing.T) {
	t.Parallel()

	schema := `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": {
"list": {"type": "array", "items": {"type": "string"}}, "a\"b": {"type": "string"}}}`
	draw := func(body string, spots bool) ([]byte, []ask.Spot, error) {
		t.Helper()
		page := "<!doctype html>\n<html lang=\"{{.Lang}}\"><head><title>{{.Title}}</title></head>\n<body>\n" + body +
			"\n</body></html>\n"
		var got []ask.Spot
		o := none
		if spots {
			o.Spots = func(s []ask.Spot) { got = s }
		}
		drawn, _, err := tmpl.Draw(ownKit(t, nil, mine(page, schema, nil)), "d.yaml",
			[]byte("lang: en\ntemplate: mine\nlist: [one, two]\n'a\"b': <q>\n"), o)
		return drawn, got, err
	}
	body := `{{range $i, $_ := .Data.list}}<li {{place "list" $i}}><b>{{.}}</b> said</li>{{end}}<p {{place "a\"b"}}>x</p>`
	drawn, spots, err := draw(body, true)
	if err != nil {
		t.Fatal(told(err))
	}
	pointers := make([]string, len(spots))
	for i, s := range spots {
		pointers[i] = s.Pointer + " " + s.Head
	}
	if want := []string{"#/list/0 one said", "#/list/1 two said", `#/a"b x`}; !slices.Equal(pointers, want) {
		t.Errorf("places %q, want %q", pointers, want)
	}
	if !strings.Contains(string(drawn), `<p data-floe-at="#/a&#34;b">`) {
		t.Errorf("a pointer not escaped:\n%s", drawn)
	}
	if plain, _, err := draw(body, false); err != nil || strings.Contains(string(plain), "data-floe-at") ||
		!strings.Contains(string(plain), "<li><b>one</b>") {
		t.Errorf("drawn with no table:\n%s", plain)
	}
	for _, c := range []struct{ body, want string }{
		{`<p {{place "lists" 0}}>x</p>`, "templates/mine/page.html:4:6: place names #/lists/0, where the data file holds no value"},
		{`<p {{place "list" 2}}>x</p>`, "place names #/list/2, where"},
		{`<p {{place}}>x</p>`, "place takes the keys and the indexes from the data file's root to a value, as {{place \"done\" $i}} does, not nothing"},
		{`<p {{place "list" "01"}}>x</p>`, "place names #/list/01, where"},
		{`<p {{place "list" 1.5}}>x</p>`, "place takes the keys and the indexes from the data file's root to a value, as {{place \"done\" $i}} does, not float64"},
	} {
		for _, spots := range []bool{true, false} {
			if _, _, err := draw(c.body, spots); err == nil || !strings.Contains(told(err), c.want) {
				t.Errorf("%s (table %v): %v, want %q", c.body, spots, err, c.want)
			}
		}
	}
}
