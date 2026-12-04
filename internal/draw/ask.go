package draw

import (
	"cmp"
	"maps"
	"slices"
	"strconv"

	"golang.org/x/net/html"

	"floe/internal/ask"
	"floe/internal/doc"
	"floe/internal/kit"
	"floe/internal/schema"
	"floe/internal/usererr"
	"floe/internal/yamlpos"
)

// askPart is the part whose items with an id are the page's questions (ask.Question).
const askPart = "asks"

// cardsPart is the part of a question's cards, drawn again by markCards with its recommend and decision marked.
const cardsPart = "options"

// askID is what the part asks names the li of a question by, before its id.
const askID = "ask:"

// asked is a question of the page, where its id is written.
type asked struct {
	q  ask.Question
	at []string
}

// noteAsks keeps the questions of it, a value of the part asks as written, which its schema checked: each item with
// an id, numbered as the part numbers it, from 1 in each.
func (s *items) noteAsks(it schema.Item) {
	list, ok := it.Value.([]any)
	if !ok {
		return
	}
	for i, v := range list {
		item, ok := v.(map[string]any)
		if !ok || text(item["id"]) == "" {
			continue
		}
		q := ask.Question{
			ID: text(item["id"]), Number: i + 1, Question: text(item["question"]), Options: []string{},
			Many: item["many"] == true, Recommended: "", Decided: text(item["decided"]),
			Shown: ask.Shown{Question: kit.PlainLine(text(item["question"])), Options: []string{}},
		}
		for _, o := range array(item["options"]) {
			q.Options = append(q.Options, text(o))
		}
		for _, c := range array(item["cards"]) {
			q.Options = append(q.Options, titleOf(c))
		}
		if slices.Contains(q.Options, text(item["recommend"])) {
			q.Recommended = text(item["recommend"])
		}
		for _, o := range q.Options {
			q.Shown.Options = append(q.Shown.Options, kit.PlainLine(o))
		}
		s.asked = append(s.asked, asked{q: q, at: append(append([]string{}, it.At...), strconv.Itoa(i), "id")})
	}
}

// array is v, a value the schema holds to an array, nil for none.
func array(v any) []any {
	if l, ok := v.([]any); ok {
		return l
	}
	return nil
}

// text is v, a value the schema holds to a string, "" for none.
func text(v any) string {
	if t, ok := v.(string); ok {
		return t
	}
	return ""
}

// questions returns the page's questions, in the order written in d, telling found of an id written twice, wherever
// on the page, at the one written later: an answer is kept by its id, and two questions of one would leave one of
// them unanswerable. Walk goes by the keys' names, not the order written.
func (s *items) questions(d *doc.Data, found *usererr.List) []ask.Question {
	written := slices.Clone(s.asked)
	slices.SortStableFunc(written, func(a, b asked) int {
		at, bt := d.PosOf(a.at), d.PosOf(b.at)
		return cmp.Or(cmp.Compare(at.Line, bt.Line), cmp.Compare(at.Column, bt.Column))
	})
	seen := map[string]bool{}
	qs := make([]ask.Question, 0, len(written))
	for _, a := range written {
		if seen[a.q.ID] {
			*found = append(*found, yamlpos.New(d.File, d.PosOf(a.at), "answer_id_twice", a.q.ID))
			continue
		}
		seen[a.q.ID] = true
		qs = append(qs, a.q)
	}
	return qs
}

// inPageOrder sorts qs, the page's questions in the order written, in the order the page drawn as tree shows them,
// by the li the part asks names each by: as the reader reads them, which the template's order of its keys decides. A
// question the template does not draw goes last, in the order written.
// LIMIT: an item of format html that writes id="ask:<id>" before the question's li puts the question there. Name the
// questions with a mark of floe's own if that comes to mislead a page.
func inPageOrder(tree *html.Node, qs []ask.Question) {
	at := map[string]int{}
	for n := range tree.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		for _, a := range n.Attr {
			if a.Namespace == "" && a.Key == "id" && len(a.Val) > len(askID) && a.Val[:len(askID)] == askID {
				if _, ok := at[a.Val[len(askID):]]; !ok {
					at[a.Val[len(askID):]] = len(at)
				}
			}
		}
	}
	place := func(q ask.Question) int {
		if i, ok := at[q.ID]; ok {
			return i
		}
		return len(at)
	}
	slices.SortStableFunc(qs, func(a, b ask.Question) int { return cmp.Compare(place(a), place(b)) })
}

// noteParts keeps what asks and options tell of it, an item of a part, and returns ready, with the cards of a part asks
// marked (markCards).
func (s *items) noteParts(k *kit.Kit, d *doc.Data, it schema.Item, ready any) (any, error) {
	switch it.Part {
	case askPart:
		s.noteAsks(it)
		return s.markCards(k, d, it, ready)
	case cardsPart:
		s.options = append(s.options, drawnPart{at: it.At, ready: ready})
	default:
	}
	return ready, nil
}

// markCards returns ready, the value of it, a part asks, with the cards of each question whose recommend or decided
// is one of their titles drawn again: that card's badge and decided set to the part's words for them, as the options
// of a question are marked; a badge, not a pick, which a theme draws on a ground of its own. What is written stays, for
// the schema's checks and floe answers to read.
func (s *items) markCards(k *kit.Kit, d *doc.Data, it schema.Item, ready any) (any, error) {
	list, ok := it.Value.([]any)
	drawn, isList := ready.([]any)
	if !ok || !isList {
		return ready, nil
	}
	asks, ok := k.Part(askPart)
	if !ok {
		return ready, nil
	}
	drawn = slices.Clone(drawn)
	for i, v := range list {
		item, ok := v.(map[string]any)
		if !ok {
			continue
		}
		recommend, decided := text(item["recommend"]), text(item["decided"])
		titles := array(item["cards"])
		named := func(c any) bool { return titleOf(c) == recommend || titleOf(c) == decided }
		at := append(append([]string{}, it.At...), strconv.Itoa(i), "cards")
		cards, isList := s.drawnAt(at).([]any)
		q, isMap := drawn[i].(map[string]any)
		if !isList || !isMap || len(cards) != len(titles) || !slices.ContainsFunc(titles, named) {
			continue
		}
		marked, ok := markedCards(cards, titles, mark{recommend, asks.Word(d.Lang, "recommend")},
			mark{decided, asks.Word(d.Lang, "decided")})
		if !ok {
			continue
		}
		again := schema.Item{At: at, Part: cardsPart, Format: "", InPart: false, Value: item["cards"]}
		html, err := drawPart(k, d, again, marked, s)
		if err != nil {
			return nil, err
		}
		q = maps.Clone(q)
		q["cards"] = html
		drawn[i] = q
	}
	return drawn, nil
}

// mark is the title of the card a question marks, and the word it marks it with.
type mark struct{ title, word string }

// markedCards returns a copy of cards, the cards of a question as drawn ready, titles as written: the one titled as
// recommend with its word as a badge and the one titled as decided with its word as decided; false for a card not a
// map.
func markedCards(cards, titles []any, recommend, decided mark) ([]any, bool) {
	marked := make([]any, len(cards))
	for j, c := range cards {
		card, ok := c.(map[string]any)
		if !ok {
			return nil, false
		}
		card = maps.Clone(card)
		card["pick"], card["badge"], card["decided"] = nil, nil, nil
		if titleOf(titles[j]) == recommend.title {
			card["badge"] = recommend.word
		}
		if titleOf(titles[j]) == decided.title {
			card["decided"] = decided.word
		}
		marked[j] = card
	}
	return marked, true
}

// drawnAt is the value ready of the part options drawn at the path at, nil for none.
func (s *items) drawnAt(at []string) any {
	for _, o := range s.options {
		if slices.Equal(o.at, at) {
			return o.ready
		}
	}
	return nil
}

// titleOf is the title of c, a card as written, "" for none.
func titleOf(c any) string {
	if card, ok := c.(map[string]any); ok {
		return text(card["title"])
	}
	return ""
}
