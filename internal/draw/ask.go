package draw

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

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
// an id, numbered once the page is drawn (numberAsks).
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
			ID: text(item["id"]), Number: 0, Question: text(item["question"]), Options: []string{},
			Many: item["many"] == true, Recommend: "", Decided: text(item["decided"]),
			Shown: ask.Shown{Question: kit.PlainLine(text(item["question"])), Options: []string{}},
		}
		for _, o := range array(item["options"]) {
			q.Options = append(q.Options, text(o))
		}
		for _, c := range array(item["cards"]) {
			q.Options = append(q.Options, titleOf(c))
		}
		if slices.Contains(q.Options, text(item["recommend"])) {
			q.Recommend = text(item["recommend"])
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

// askNumber is the mark part asks puts on the element its question's number is written after.
const askNumber = "data-floe-ask-no"

// numberAsks numbers the questions of the page drawn as tree, from 1 through the page in the order it shows them, and
// sorts qs, the page's questions in the order written, in that order: each element marked askNumber, whether its
// question has an id or not, takes the next number after its words, and the mark is taken away. A question is
// numbered by the mark within its li, which the part asks names ask:<id>. A question the template does not draw goes
// last, in the order written, numbered on.
// LIMIT: an item of format html, or a template's or a part's own HTML, that writes id="ask:<id>" or the mark puts a
// question or a number there, and the numbers after it move on (HTML in Markdown is escaped, and writes neither). Name
// them with a mark the writer cannot reach if that comes to mislead.
func numberAsks(tree *html.Node, qs []ask.Question) {
	number := map[string]int{}
	n := 0
	var marked []*html.Node
	for e := range tree.Descendants() {
		if e.Type == html.ElementNode && slices.ContainsFunc(e.Attr, isAskNumber) {
			marked = append(marked, e)
		}
	}
	for _, e := range marked {
		n++
		e.Attr = slices.DeleteFunc(e.Attr, isAskNumber)
		e.AppendChild(&html.Node{Type: html.TextNode, Data: strconv.Itoa(n)})
		if id, ok := askOf(e); ok {
			if _, seen := number[id]; !seen {
				number[id] = n
			}
		}
	}
	place := func(q ask.Question) int {
		if i, ok := number[q.ID]; ok {
			return i
		}
		return n + 1
	}
	slices.SortStableFunc(qs, func(a, b ask.Question) int { return cmp.Compare(place(a), place(b)) })
	for i := range qs {
		if got, ok := number[qs[i].ID]; ok {
			qs[i].Number = got
		} else {
			n++
			qs[i].Number = n
		}
	}
}

// isAskNumber is whether a is the mark askNumber.
func isAskNumber(a html.Attribute) bool {
	return a.Namespace == "" && a.Key == askNumber
}

// askOf is the id of the question whose li, named ask:<id>, holds e; false for none.
func askOf(e *html.Node) (string, bool) {
	for up := e.Parent; up != nil; up = up.Parent {
		if up.Type != html.ElementNode {
			continue
		}
		for _, a := range up.Attr {
			if a.Namespace == "" && a.Key == "id" && strings.HasPrefix(a.Val, askID) && len(a.Val) > len(askID) {
				return a.Val[len(askID):], true
			}
		}
	}
	return "", false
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
// is one of their titles drawn again: that card's recommend or decided set to true, as the options of a question are
// marked. What is written stays, for the schema's checks and floe answers to read.
func (s *items) markCards(k *kit.Kit, d *doc.Data, it schema.Item, ready any) (any, error) {
	list, ok := it.Value.([]any)
	drawn, isList := ready.([]any)
	if !ok || !isList {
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
		marked, ok := markedCards(cards, titles, recommend, decided)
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

// markedCards returns a copy of cards, the cards of a question as drawn ready, titles as written, with the one titled
// recommend recommended and the one titled decided decided; false for a card not a map.
func markedCards(cards, titles []any, recommend, decided string) ([]any, bool) {
	marked := make([]any, len(cards))
	for j, c := range cards {
		card, ok := c.(map[string]any)
		if !ok {
			return nil, false
		}
		card = maps.Clone(card)
		card["recommend"], card["decided"] = nil, nil
		if titleOf(titles[j]) == recommend {
			card["recommend"] = true
		}
		if titleOf(titles[j]) == decided {
			card["decided"] = true
		}
		marked[j] = card
	}
	return marked, true
}

// drawnAt is the value ready of the part options drawn at the path at, nil for none.
// LIMIT: a walk over every options of the page for each question whose card is named, questions × options; key
// s.options by path if a page of hundreds of both is drawn slowly.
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
