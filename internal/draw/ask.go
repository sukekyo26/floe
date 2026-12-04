package draw

import (
	"strconv"

	"floe/internal/ask"
	"floe/internal/doc"
	"floe/internal/kit"
	"floe/internal/schema"
	"floe/internal/usererr"
	"floe/internal/yamlpos"
)

// askPart is the part whose items with an id are the page's questions (ask.Question).
const askPart = "asks"

// asked is a question of the page, where its id is written.
type asked struct {
	q  ask.Question
	at []string
}

// noteAsks keeps the questions of it, a value of the part asks as written, which its schema checked: each item with
// an id.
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
			ID: text(item["id"]), Question: text(item["question"]), Options: []string{}, Many: item["many"] == true,
			Decided: text(item["decided"]),
			Shown:   ask.Shown{Question: kit.PlainLine(text(item["question"])), Options: []string{}},
		}
		if options, ok := item["options"].([]any); ok {
			for _, o := range options {
				q.Options = append(q.Options, text(o))
				q.Shown.Options = append(q.Shown.Options, kit.PlainLine(text(o)))
			}
		}
		s.asked = append(s.asked, asked{q: q, at: append(append([]string{}, it.At...), strconv.Itoa(i), "id")})
	}
}

// text is v, a value the schema holds to a string, "" for none.
func text(v any) string {
	if t, ok := v.(string); ok {
		return t
	}
	return ""
}

// questions returns the page's questions, telling found of an id written twice, wherever on the page, at the second:
// an answer is kept by its id, and two questions of one would leave one of them unanswerable.
func (s *items) questions(d *doc.Data, found *usererr.List) []ask.Question {
	seen := map[string]bool{}
	qs := make([]ask.Question, 0, len(s.asked))
	for _, a := range s.asked {
		if seen[a.q.ID] {
			*found = append(*found, yamlpos.New(d.File, d.PosOf(a.at), "answer_id_twice", a.q.ID))
			continue
		}
		seen[a.q.ID] = true
		qs = append(qs, a.q)
	}
	return qs
}
