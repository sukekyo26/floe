// Package ask holds the questions a page asks, an item of the part asks each that has an id, as its page declares
// them when it is drawn. A person answers them on the management page, beside the page; an agent reads the answers
// with floe answers. It is the one shape of a question that the drawing, the store, the server and the CLI share.
package ask

import "slices"

// Question is a question of a page: its id, its number as the page shows it (Q1, from 1 in each part asks), its
// question and options as the data file writes them (Markdown, a card's title for a question of cards), whether any
// number of the options may be picked, the option recommended (recommend when it is one of the options, "" for none),
// what was decided ("" for nothing yet), and the words the management page shows of it.
type Question struct {
	ID          string   `json:"id"`
	Number      int      `json:"number"`
	Question    string   `json:"question"`
	Options     []string `json:"options"` // none for a question answered by OK
	Many        bool     `json:"many"`
	Recommended string   `json:"recommended"`
	Decided     string   `json:"decided,omitzero"`
	Shown       Shown    `json:"shown,omitzero"` // left out of floe answers
}

// Shown is a question's words as text, its Markdown's marks left out: what the management page shows, as text.
type Shown struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
}

// Page is a page's questions with their answers, as GET /api/pages/{slug}/answers answers: the version they are of,
// the page's last (0 for a link, which asks none).
type Page struct {
	Version   int     `json:"version"`
	Questions []Asked `json:"questions"`
}

// Asked is a question with its answer, nil for none yet.
type Asked struct {
	Question
	Answer *Answer `json:"answer"`
}

// Answer is what the reader answered a question: the options picked, as written (none for a question answered by
// OK), when, on which version of the page, and whether the question has changed since (stale).
type Answer struct {
	Picked  []string `json:"picked"`
	At      string   `json:"at"`
	Version int      `json:"version"`
	Stale   bool     `json:"stale"`
}

// Words are the words a question was answered on, as written: whether an answer is stale is told by them alone.
type Words struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
	Many     bool     `json:"many"`
}

// Words returns the words q is answered on.
func (q Question) Words() Words {
	return Words{Question: q.Question, Options: q.Options, Many: q.Many}
}

// Kept is an answer as the store keeps it: the options picked, as written, when, on which version of the page, and
// the words of the question it answered.
type Kept struct {
	Picked  []string `json:"picked"`
	At      string   `json:"at"`
	Version int      `json:"version"`
	Asked   Words    `json:"asked"`
}

// Stale reports whether q, as the page asks it now, is not what asked answered: its question, an option or many
// written otherwise.
func Stale(asked Words, q Question) bool {
	now := q.Words()
	return asked.Question != now.Question || asked.Many != now.Many || !slices.Equal(asked.Options, now.Options)
}

// Fault is what makes options picked no answer to a question.
type Fault int

// The faults Check tells.
const (
	Fits        Fault = iota // an answer
	NotAnOption              // a text that is none of the options
	Twice                    // an option picked twice
	NotOne                   // other than one option, of a question that takes one
	NotNone                  // an option, of a question answered by OK
)

// Check tells what makes picked, the options picked as written, no answer to a question of w, Fits for none: each
// is one of its options, once; one for a question of options, any number with many, none for one answered by OK.
func Check(w Words, picked []string) Fault {
	if len(w.Options) == 0 && len(picked) > 0 {
		return NotNone
	}
	for i, p := range picked {
		if !slices.Contains(w.Options, p) {
			return NotAnOption
		}
		if slices.Contains(picked[:i], p) {
			return Twice
		}
	}
	if len(w.Options) > 0 && !w.Many && len(picked) != 1 {
		return NotOne
	}
	return Fits
}
