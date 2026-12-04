package tmpl_test

import (
	"reflect"
	"strings"
	"testing"

	"floe/internal/ask"
	"floe/internal/tmpl"
)

// The page's questions are the items of asks with an id, in the order written, the part used in any section; each
// li of one is named ask:<id>.
func TestDrawAsked(t *testing.T) {
	t.Parallel()

	src := "template: report\nlang: en\ntitle: x\nsections:\n" +
		"  - parts:\n" +
		"      - asks:\n" +
		"          - {id: copy, question: 'Copy in **one** go?', options: [One go, 'By `space`'], many: true}\n" +
		"          - {question: 'No id'}\n" +
		"  - parts:\n" +
		"      - asks: [{id: day, question: Which day?, decided: Sunday}]\n"
	var got []ask.Question
	page, _, err := tmpl.Draw(floeKit(t), "r.yaml", []byte(src), tmpl.Options{Asked: func(qs []ask.Question) { got = qs }})
	if err != nil {
		t.Fatal(told(err))
	}
	want := []ask.Question{
		{
			ID: "copy", Question: "Copy in **one** go?", Options: []string{"One go", "By `space`"}, Many: true, Decided: "",
			Shown: ask.Shown{Question: "Copy in one go?", Options: []string{"One go", "By space"}},
		},
		{
			ID: "day", Question: "Which day?", Options: []string{}, Many: false, Decided: "Sunday",
			Shown: ask.Shown{Question: "Which day?", Options: []string{}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("asked\n%+v\nwant\n%+v", got, want)
	}
	if n := strings.Count(string(page), `id="ask:`); n != 2 || !strings.Contains(string(page), `id="ask:copy"`) {
		t.Errorf("%d items named ask:", n)
	}
}

// An id written twice on a page is refused at the second, in another section too, and nothing is told asked; the
// schema refuses a bad id, many without options, and an option written twice, in a question without an id too.
func TestAskedRefused(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct{ data, want string }{
		{
			"  - parts: [{asks: [{id: a, question: x}]}]\n  - parts: [{asks: [{id: b, question: y}, {id: a, question: z}]}]\n",
			`r.yaml:6:48: the id "a" is on another question of this page already`,
		},
		{"  - parts: [{asks: [{id: A, question: x}]}]\n", "r.yaml:5:26: 'A' does not match pattern"},
		{"  - parts: [{asks: [{many: true, question: x}]}]\n", "r.yaml:5:21: properties 'options' required, if 'many' exists"},
		{"  - parts: [{asks: [{question: x, options: [p, p]}]}]\n", "r.yaml:5:35: items at 0 and 1 are equal"},
	} {
		asked := false
		_, _, err := tmpl.Draw(floeKit(t), "r.yaml", []byte("template: report\nlang: en\ntitle: x\nsections:\n"+tt.data),
			tmpl.Options{Asked: func([]ask.Question) { asked = true }})
		if got := told(err); !strings.Contains(got, tt.want) || asked {
			t.Errorf("%q: %s (asked %v), want %s", tt.data, got, asked, tt.want)
		}
	}
}
