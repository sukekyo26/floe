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
// them, from 1 in each part; each li of one is named ask:<id>. The options of cards are their titles, those with
// recommend: true recommended; of text, the one written as recommend, none for a recommend that is no option.
func TestDrawAsked(t *testing.T) {
	t.Parallel()

	src := "template: report\nlang: en\ntitle: x\nsections:\n" +
		"  - parts:\n" +
		"      - asks:\n" +
		"          - {id: copy, question: 'Copy in **one** go?', options: [One go, 'By `space`'], many: true, recommend: One go}\n" +
		"          - {question: 'No id'}\n" +
		"          - {id: look, question: Look?, cards: [{title: '**Tiles**', recommend: true, parts: [{code: {text: x}}]}, {title: Rows}, {title: List, recommend: true}]}\n" +
		"          - {id: none, question: None?, cards: [{title: A}, {title: B}]}\n" +
		"          - {id: one, question: One?, cards: [{title: A}, {title: B, recommend: true}]}\n" +
		"  - parts:\n" +
		"      - asks: [{id: day, question: Which day?, recommend: Monday, decided: Sunday}]\n"
	var got []ask.Question
	page, _, err := tmpl.Draw(floeKit(t), "r.yaml", []byte(src), tmpl.Options{Asked: func(qs []ask.Question) { got = qs }})
	if err != nil {
		t.Fatal(told(err))
	}
	want := []ask.Question{
		{
			ID: "copy", Number: 1, Question: "Copy in **one** go?", Options: []string{"One go", "By `space`"}, Many: true, Recommended: []string{"One go"},
			Decided: "",
			Shown:   ask.Shown{Question: "Copy in one go?", Options: []string{"One go", "By space"}},
		},
		{
			ID: "look", Number: 3, Question: "Look?", Options: []string{"**Tiles**", "Rows", "List"}, Many: false,
			Recommended: []string{"**Tiles**", "List"}, Decided: "",
			Shown: ask.Shown{Question: "Look?", Options: []string{"Tiles", "Rows", "List"}},
		},
		{
			ID: "none", Number: 4, Question: "None?", Options: []string{"A", "B"}, Many: false, Recommended: []string{},
			Decided: "", Shown: ask.Shown{Question: "None?", Options: []string{"A", "B"}},
		},
		{
			ID: "one", Number: 5, Question: "One?", Options: []string{"A", "B"}, Many: false, Recommended: []string{"B"},
			Decided: "", Shown: ask.Shown{Question: "One?", Options: []string{"A", "B"}},
		},
		{
			ID: "day", Number: 1, Question: "Which day?", Options: []string{}, Many: false, Recommended: []string{},
			Decided: "Sunday",
			Shown:   ask.Shown{Question: "Which day?", Options: []string{}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("asked\n%+v\nwant\n%+v", got, want)
	}
	if n := strings.Count(string(page), `id="ask:`); n != 5 || !strings.Contains(string(page), `id="ask:copy"`) {
		t.Errorf("%d items named ask:", n)
	}
}

// An id written twice on a page is refused at the second, in another section too, and nothing is told asked; the
// schema refuses a bad id, an option written twice and one card, and the part's checks many without options, options
// with cards, recommend with cards and a card's title written twice, in a question without an id too.
func TestAskedRefused(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct{ data, want string }{
		{
			"  - parts: [{asks: [{id: a, question: x}]}]\n  - parts: [{asks: [{id: b, question: y}, {id: a, question: z}]}]\n",
			`r.yaml:6:48: the id "a" is on another question of this page already`,
		},
		{"  - parts: [{asks: [{id: A, question: x}]}]\n", "r.yaml:5:26: 'A' does not match pattern"},
		{"  - parts: [{asks: [{many: true, question: x}]}]\n", "r.yaml:5:21: write many only with options: a question of cards picks one"},
		{"  - parts: [{asks: [{question: x, options: [p, p]}]}]\n", "r.yaml:5:35: items at 0 and 1 are equal"},
		{"  - parts: [{asks: [{question: x, cards: [{title: p}]}]}]\n", "r.yaml:5:35: minItems: got 1, want 2"},
		{"  - parts: [{asks: [{question: x, options: [p, q], cards: [{title: p}, {title: q}]}]}]\n", "r.yaml:5:21: write options or cards, not both"},
		{"  - parts: [{asks: [{question: x, many: true, cards: [{title: p}, {title: q}]}]}]\n", "r.yaml:5:21: write many only with options"},
		{"  - parts: [{asks: [{question: x, recommend: p, cards: [{title: p}, {title: q}]}]}]\n", "r.yaml:5:21: mark the card to recommend with recommend: true on the card"},
		{"  - parts: [{asks: [{question: x}, {question: y, cards: [{title: p}, {title: p, recommend: true}]}]}]\n", "r.yaml:5:36: give each card its own title"},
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

// A question to answer has an empty placeholder for the button the management page's frame has floe's script make, its
// words the page's language's: a page drawn (render, a download) holds no button. A question decided and one without an
// id have none.
func TestAskPlaceholder(t *testing.T) {
	t.Parallel()

	for lang, words := range map[string]string{"en": "Answer →", "ja": "回答する →"} {
		src := "template: report\nlang: " + lang + "\ntitle: x\nsections:\n  - parts:\n      - asks:\n" +
			"          - {id: copy, question: Copy?, options: [A, B]}\n" +
			"          - {id: day, question: Day?, decided: Sunday}\n" +
			"          - {question: No id?}\n"
		page, _, err := tmpl.Draw(floeKit(t), "r.yaml", []byte(src), tmpl.Options{})
		if err != nil {
			t.Fatal(told(err))
		}
		got := string(page)
		want := `<span data-floe-ask-open="copy" data-floe-ask-label="` + words + `" data-floe-tone="accent"></span>`
		if !strings.Contains(got, want) || strings.Count(got, "data-floe-ask-open=") != 1 || strings.Contains(got, "<button") {
			t.Errorf("%s: placeholders of\n%s", lang, got)
		}
	}
}
