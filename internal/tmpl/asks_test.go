package tmpl_test

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"floe/internal/ask"
	"floe/internal/tmpl"
)

// The page's questions are the items of asks with an id, the part used in any section, numbered as the page numbers
// them, from 1 in each part; each li of one is named ask:<id>.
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
			ID: "copy", Number: 1, Question: "Copy in **one** go?", Options: []string{"One go", "By `space`"}, Many: true, Decided: "",
			Shown: ask.Shown{Question: "Copy in one go?", Options: []string{"One go", "By space"}},
		},
		{
			ID: "day", Number: 1, Question: "Which day?", Options: []string{}, Many: false, Decided: "Sunday",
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

// The questions go in the order the page shows them, which the template's keys decide, not the order written: handoff
// draws asks first and more last. An id written twice is refused at the one written later.
func TestAskedInPageOrder(t *testing.T) {
	t.Parallel()

	head := "template: handoff\nlang: en\ndate: d\n"
	more := "more:\n  - heading: h\n    parts:\n      - asks: [{question: x}, {id: b, question: later}]\n"
	asks := "asks:\n  - {id: a, question: first}\n"
	var got []string
	_, _, err := tmpl.Draw(floeKit(t), "h.yaml", []byte(head+more+asks), tmpl.Options{Asked: func(qs []ask.Question) {
		for _, q := range qs {
			got = append(got, q.ID+strconv.Itoa(q.Number))
		}
	}})
	if err != nil {
		t.Fatal(told(err))
	}
	if strings.Join(got, " ") != "a1 b2" {
		t.Errorf("questions %v, want a1 b2", got)
	}
	_, _, err = tmpl.Draw(floeKit(t), "h.yaml", []byte(head+strings.Replace(more, "id: b", "id: a", 1)+asks), tmpl.Options{})
	if want := `h.yaml:9:10: the id "a" is on another question of this page already`; !strings.Contains(told(err), want) {
		t.Errorf("%s, want %s", told(err), want)
	}
}
