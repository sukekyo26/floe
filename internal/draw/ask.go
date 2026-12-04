package draw

import (
	"cmp"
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
			Many: item["many"] == true, Recommended: []string{}, Decided: text(item["decided"]),
			Shown: ask.Shown{Question: kit.PlainLine(text(item["question"])), Options: []string{}},
		}
		for _, o := range array(item["options"]) {
			q.Options = append(q.Options, text(o))
			if text(o) == text(item["recommend"]) {
				q.Recommended = append(q.Recommended, text(o))
			}
		}
		// LIMIT: a pick moved to the card decided, decided not written, is told recommended: the page words it decided,
		// the management page recommended and still asks. floe reads not what a pick says.
		for _, c := range array(item["cards"]) {
			card, ok := c.(map[string]any)
			if !ok {
				continue
			}
			q.Options = append(q.Options, text(card["title"]))
			if card["pick"] != nil {
				q.Recommended = append(q.Recommended, text(card["title"]))
			}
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
