package tmpl_test

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"floe/internal/ask"
	"floe/internal/tmpl"
)

// The page's questions are the items of asks with an id, the part used in any section, numbered as the page numbers
// them, through the page, a question without an id counted; each li of one is named ask:<id>. The options of cards are their titles; the one recommended
// is the one written as recommend, none for a recommend that is no option.
func TestDrawAsked(t *testing.T) {
	t.Parallel()

	src := "template: report\nlang: en\ntitle: x\nsections:\n" +
		"  - parts:\n" +
		"      - asks:\n" +
		"          - {id: copy, question: 'Copy in **one** go?', options: [One go, 'By `space`'], many: true, recommend: One go}\n" +
		"          - {question: 'No id'}\n" +
		"          - {id: look, question: Look?, cards: [{title: '**Tiles**', parts: [{code: {text: x}}]}, {title: Rows}, {title: List}], recommend: '**Tiles**'}\n" +
		"          - {id: none, question: None?, cards: [{title: A}, {title: B}], recommend: C}\n" +
		"          - {id: one, question: One?, cards: [{title: A}, {title: B}], recommend: B, decided: A}\n" +
		"  - parts:\n" +
		"      - asks: [{id: day, question: Which day?, recommend: Monday, decided: Sunday}]\n"
	var got []ask.Question
	page, _, err := tmpl.Draw(floeKit(t), "r.yaml", []byte(src), tmpl.Options{Asked: func(qs []ask.Question) { got = qs }})
	if err != nil {
		t.Fatal(told(err))
	}
	want := []ask.Question{
		{
			ID: "copy", Number: 1, Question: "Copy in **one** go?", Options: []string{"One go", "By `space`"}, Many: true, Recommend: "One go",
			Decided: "",
			Shown:   ask.Shown{Question: "Copy in one go?", Options: []string{"One go", "By space"}},
		},
		{
			ID: "look", Number: 3, Question: "Look?", Options: []string{"**Tiles**", "Rows", "List"}, Many: false,
			Recommend: "**Tiles**", Decided: "",
			Shown: ask.Shown{Question: "Look?", Options: []string{"Tiles", "Rows", "List"}},
		},
		{
			ID: "none", Number: 4, Question: "None?", Options: []string{"A", "B"}, Many: false, Recommend: "",
			Decided: "", Shown: ask.Shown{Question: "None?", Options: []string{"A", "B"}},
		},
		{
			ID: "one", Number: 5, Question: "One?", Options: []string{"A", "B"}, Many: false, Recommend: "B",
			Decided: "A", Shown: ask.Shown{Question: "One?", Options: []string{"A", "B"}},
		},
		{
			ID: "day", Number: 6, Question: "Which day?", Options: []string{}, Many: false, Recommend: "",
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
// with cards, a recommend or a decided on a card of a question and a card's title written twice, in a question
// without an id too.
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
		{"  - parts: [{asks: [{question: x, cards: [{title: p, recommend: true}, {title: q}]}]}]\n", "r.yaml:5:21: write the card recommended as recommend"},
		{"  - parts: [{asks: [{question: x, cards: [{title: p}, {title: q, decided: true}]}]}]\n", "r.yaml:5:21: write the card recommended as recommend"},
		{"  - parts: [{asks: [{question: x}, {question: y, cards: [{title: p}, {title: p}]}]}]\n", "r.yaml:5:36: give each card its own title"},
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
// draws asks first and more last, and numbers them in that order, a question without an id counted. An id written twice is refused at the one written later.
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
	if strings.Join(got, " ") != "a1 b3" {
		t.Errorf("questions %v, want a1 b3", got)
	}
	_, _, err = tmpl.Draw(floeKit(t), "h.yaml", []byte(head+strings.Replace(more, "id: b", "id: a", 1)+asks), tmpl.Options{})
	if want := `h.yaml:9:10: the id "a" is on another question of this page already`; !strings.Contains(told(err), want) {
		t.Errorf("%s, want %s", told(err), want)
	}
}

// A question is numbered through the page in the order it shows them, in a tab hidden and in a details closed too,
// and the number its li shows is the one the question is told by; the mark the number goes after is taken away.
func TestAskNumbers(t *testing.T) {
	t.Parallel()

	src := "template: report\nlang: en\ntitle: x\nsections:\n" +
		"  - parts:\n      - asks: [{id: a, question: A?}, {question: No id}, {id: b, question: B?, decided: Yes}]\n" +
		"  - parts:\n" +
		"      - asks: [{id: c, question: C?}]\n" +
		"      - tabs:\n" +
		"          - {title: One, parts: [{asks: [{id: d, question: D?}]}]}\n" +
		"          - {title: Two, parts: [{asks: [{id: e, question: E?}]}]}\n" +
		"      - details: {title: Folded, parts: [{asks: [{id: f, question: F?}]}]}\n"
	var got []string
	page, _, err := tmpl.Draw(floeKit(t), "r.yaml", []byte(src), tmpl.Options{Asked: func(qs []ask.Question) {
		for _, q := range qs {
			got = append(got, q.ID+strconv.Itoa(q.Number))
		}
	}})
	if err != nil {
		t.Fatal(told(err))
	}
	if want := "a1 b3 c4 d5 e6 f7"; strings.Join(got, " ") != want {
		t.Errorf("questions %v, want %s", got, want)
	}
	shown := regexp.MustCompile(`<span class="no">Q(\d+)</span>`).FindAllStringSubmatch(string(page), -1)
	numbers := make([]string, 0, len(shown))
	for _, m := range shown {
		numbers = append(numbers, m[1])
	}
	if want := "1 2 3 4 5 6 7"; strings.Join(numbers, " ") != want {
		t.Errorf("numbers shown %v, want %s", numbers, want)
	}
	if !strings.Contains(string(page), `id="ask:e"`) || !regexp.MustCompile(`id="ask:e"[^>]*>.{0,200}?<span class="no">Q6<`).Match(page) {
		t.Error("the li of e shows no Q6")
	}
	if strings.Contains(string(page), "data-floe-ask-no") {
		t.Error("the mark of the number is left in the page")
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

// A question's recommend and decided mark the card of that title as options' recommend and decided do: the one
// recommended its pill alone, the one decided ringed with its pill and the others quiet, the recommended keeping its
// pill. A title none of the cards has is on a line, the cards as written; options outside a question are as written.
// An option of a question recommended has its pill and no ring.
func TestAskCardsMarked(t *testing.T) {
	t.Parallel()

	cards := "cards: [{title: A}, {title: B}, {title: C}]"
	src := "template: report\nlang: en\ntitle: x\nsections:\n  - parts:\n      - asks:\n" +
		"          - {id: before, question: q, " + cards + ", recommend: A}\n" +
		"          - {id: after, question: q, " + cards + ", recommend: A, decided: B}\n" +
		"          - {id: same, question: q, " + cards + ", recommend: A, decided: A}\n" +
		"          - {id: none, question: q, " + cards + ", recommend: D}\n" +
		"          - {id: words, question: q, options: [A, B], recommend: A}\n" +
		"      - options: [{title: A, recommend: true}, {title: B, decided: true}]\n"
	page, _, err := tmpl.Draw(floeKit(t), "r.yaml", []byte(src), tmpl.Options{})
	if err != nil {
		t.Fatal(told(err))
	}
	got := string(page)
	of := func(id string) string {
		_, rest, _ := strings.Cut(got, `id="ask:`+id+`"`)
		q, _, _ := strings.Cut(rest, `id="ask:`)
		return q
	}
	pill := func(tone, word string) string {
		if tone == "" {
			return `<span data-floe-part="cell">` + word + `</span>`
		}
		return `<span data-floe-part="cell" data-floe-tone="` + tone + `">` + word + `</span>`
	}
	card := func(class string) string {
		return `<div class="card option` + class + `"`
	}
	for _, tt := range []struct {
		id    string
		want  []string
		never []string
	}{
		{"before", []string{card(" recommend") + ` data-floe-look="panel"><div class="title">A ` + pill("accent", "Recommended"), card("") + ` data-floe-look="panel"><div class="title">B</div>`}, []string{"option decided", "option other", "Recommended:"}},
		{"after", []string{card(" other recommend") + ` data-floe-look="panel"><div class="title">A ` + pill("accent", "Recommended"), card(" decided") + ` data-floe-tone="good" data-floe-look="panel"><div class="title">B ` + pill("good", "Decided"), card(" other") + ` data-floe-look="panel"><div class="title">C</div>`, "Answered"}, []string{"Decision:"}},
		{"same", []string{"A " + pill("good", "Decided") + " " + pill("accent", "Recommended")}, nil},
		{"none", []string{"Recommended:</b> D"}, []string{pill("accent", "Recommended"), "option recommend"}},
		{"words", []string{`<li><span>A</span><span data-floe-tone="accent" data-floe-part="cell">Recommended</span></li>`}, []string{"marked"}},
	} {
		q := of(tt.id)
		for _, w := range tt.want {
			if !strings.Contains(q, w) {
				t.Errorf("%s: no %s in\n%s", tt.id, w, q)
			}
		}
		for _, n := range tt.never {
			if strings.Contains(q, n) {
				t.Errorf("%s: %s in\n%s", tt.id, n, q)
			}
		}
	}
	_, alone, _ := strings.Cut(of("words"), "</li>")
	if !strings.Contains(alone, card(" decided")) || !strings.Contains(alone, card(" other recommend")) ||
		!strings.Contains(alone, "A "+pill("accent", "Recommended")) {
		t.Errorf("options alone, decided on one:\n%s", alone)
	}
}

// A card marked is drawn again from what was drawn of it: a question and a diagram in its parts are there once.
func TestAskCardsMarkedOnce(t *testing.T) {
	t.Parallel()

	src := "template: report\nlang: en\ntitle: x\nsections:\n  - parts:\n      - asks:\n" +
		"          - id: outer\n            question: q\n            recommend: A\n            decided: A\n            cards:\n" +
		"              - {title: A, parts: [{asks: [{id: inner, question: i}]}, {diagram: {width: 300, height: 100, title: p, parts: [{box: {x: 20, y: 20, w: 120, h: 50, rows: [pic]}}]}}]}\n" +
		"              - {title: B}\n"
	var got []string
	page, _, err := tmpl.Draw(floeKit(t), "r.yaml", []byte(src), tmpl.Options{Asked: func(qs []ask.Question) {
		for _, q := range qs {
			got = append(got, q.ID)
		}
	}})
	if err != nil {
		t.Fatal(told(err))
	}
	if strings.Join(got, " ") != "outer inner" || strings.Count(string(page), `id="ask:inner"`) != 1 ||
		strings.Count(string(page), `<div data-floe-part="diagram">`) != 1 || !strings.Contains(string(page), `class="card option decided`) {
		t.Errorf("questions %v, want outer inner once, a diagram once and A decided:\n%s", got, page)
	}
}
