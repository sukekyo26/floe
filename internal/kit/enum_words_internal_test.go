package kit

import (
	"maps"
	"slices"
	"testing"
	"text/template/parse"

	"floe/internal/schema"
)

// valueWord is a word of floe's that a page.html or part.html picks by a value, not by a constant: the file and the
// call as parse writes it, how many times the file calls it, and where its values come from.
type valueWord struct {
	file, call string
	times      int
	prefix     string   // put before each value to make the word, for word (printf "<prefix>%s" …)
	enum       string   // the JSON pointer of the enum the values are, in the file's own schema
	goValues   []string // the values Go writes, where no enum holds them
	byTest     string   // the test that sees to the words, where this one does not
}

// valueWords are every word of floe's picked by a value. LIMIT: the values Go writes (goValues) are copied here, not
// read: change both. prd's lanes are the values of computed.yaml's list, taken here as the priority enum they copy.
var valueWords = []valueWord{
	{
		file: "templates/adr/page.html", call: `word (printf "status_%s" .Data.status)`, times: 1, prefix: "status_",
		enum: "/properties/status",
	},
	{
		file: "templates/handoff/page.html", call: `word (printf "state_%s" .)`, times: 1, prefix: "state_",
		enum: "/properties/doing/items/properties/state",
	},
	{
		file: "templates/prd/page.html", call: `word (printf "kind_%s" .kind)`, times: 1, prefix: "kind_",
		enum: "/properties/nonfunctional/items/properties/kind",
	},
	{file: "templates/prd/page.html", call: `word $p`, times: 2, enum: "/properties/functional/items/properties/priority"},
	{
		file: "templates/postmortem/page.html", call: `word (printf "severity_%s" .)`, times: 1, prefix: "severity_",
		enum: "/properties/severity",
	},
	{
		file: "templates/postmortem/page.html", call: `word (printf "state_%s" .)`, times: 1, prefix: "state_",
		enum: "/properties/actions/items/properties/state",
	},
	{file: "parts/checks/part.html", call: `word .result`, times: 1, enum: "/items/properties/result"},
	{file: "parts/tree/part.html", call: `word .`, times: 1, enum: "/items/properties/change"},
	{file: "parts/chart/part.html", call: `word $c.Kind`, times: 1, enum: "/properties/kind"},
	// linkTo's kinds but web, which the part draws as a name (partfuncs.go's linkTo).
	{file: "parts/links/part.html", call: `word $to.Kind`, times: 1, goValues: []string{"here", "mail"}},
	// stats' ways (stats.go's change).
	{file: "parts/stats/part.html", call: `word .Way`, times: 1, goValues: []string{"better", "worse", "same"}},
	{file: "parts/note/part.html", call: `word (or .tone "accent")`, times: 1, byTest: "TestNoteToneWords"},
}

// Every word of floe's templates and parts picked by a value has a word for each value it may take, in every language
// of its words.yaml: the checks reach only the values the examples write. A word picked by a value this test does not
// list, or no longer called as listed, fails it.
func TestFloeEnumWords(t *testing.T) {
	t.Parallel()

	k, err := Floe()
	if err != nil {
		t.Fatal(err)
	}
	type source struct {
		src    []byte
		words  words
		schema *schema.Compiled
	}
	files := map[string]source{}
	for name, tm := range k.templates {
		files["templates/"+name+"/page.html"] = source{tm.pageSrc, tm.words, tm.schema}
	}
	for name, p := range k.parts {
		files["parts/"+name+"/part.html"] = source{p.pageSrc, p.words, p.schema}
	}
	found := map[[2]string]int{}
	for _, file := range slices.Sorted(maps.Keys(files)) {
		for _, call := range valueCalls(t, file, files[file].src) {
			found[[2]string{file, call}]++
		}
	}
	for _, w := range valueWords {
		key := [2]string{w.file, w.call}
		if found[key] != w.times {
			t.Errorf("%s calls %s %d times, want %d", w.file, w.call, found[key], w.times)
		}
		delete(found, key)
		if w.byTest != "" {
			continue
		}
		f := files[w.file]
		values := w.goValues
		if w.enum != "" {
			values = f.schema.EnumAt(f.schema.Root.Location + w.enum)
			if len(values) == 0 {
				t.Errorf("%s: no enum at %s", w.file, w.enum)
			}
		}
		for lang, ws := range f.words {
			for _, v := range values {
				if _, ok := ws[w.prefix+v]; !ok {
					t.Errorf("%s: %s has no word %q for the value %q of %s", w.file, lang, w.prefix+v, v, w.call)
				}
			}
		}
	}
	for key, n := range found {
		t.Errorf("%s calls %s %d times: a word picked by a value this test does not read; list it in valueWords",
			key[0], key[1], n)
	}
}

// valueCalls is every word src calls with an argument other than a constant text, as parse writes the call, in
// every template it defines too.
func valueCalls(t *testing.T, file string, src []byte) []string {
	t.Helper()

	tree := parse.New(file)
	tree.Mode = parse.SkipFuncCheck
	trees := map[string]*parse.Tree{}
	if _, err := tree.Parse(string(src), "{{", "}}", trees); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	var calls []string
	var walk func(n parse.Node)
	walk = func(n parse.Node) {
		switch n := n.(type) {
		case *parse.ListNode:
			if n == nil {
				return
			}
			for _, c := range n.Nodes {
				walk(c)
			}
		case *parse.ActionNode:
			walk(n.Pipe)
		case *parse.PipeNode:
			if n == nil {
				return
			}
			for _, c := range n.Cmds {
				walk(c)
			}
		case *parse.CommandNode:
			if id, ok := n.Args[0].(*parse.IdentifierNode); ok && id.Ident == "word" {
				if len(n.Args) != 2 || n.Args[1].Type() != parse.NodeString {
					calls = append(calls, n.String())
				}
			}
			for _, a := range n.Args {
				walk(a)
			}
		case *parse.IfNode:
			walk(n.Pipe)
			walk(n.List)
			walk(n.ElseList)
		case *parse.RangeNode:
			walk(n.Pipe)
			walk(n.List)
			walk(n.ElseList)
		case *parse.WithNode:
			walk(n.Pipe)
			walk(n.List)
			walk(n.ElseList)
		case *parse.TemplateNode:
			walk(n.Pipe)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(trees)) {
		walk(trees[name].Root)
	}
	return calls
}
