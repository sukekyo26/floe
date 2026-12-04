// Package ask holds the questions a page asks, an item of the part asks each that has an id, as its page declares
// them when it is drawn. A person answers them on the management page, beside the page; an agent reads the answers
// with floe answers. It is the one shape of a question that the drawing, the store, the server and the CLI share.
package ask

// Question is a question of a page: its id, its number as the page shows it (Q1, from 1 in each part asks), its
// question and options as the data file writes them (Markdown), whether any number of the options may be picked, what
// was decided ("" for nothing yet), and the words the management page shows of it.
type Question struct {
	ID       string   `json:"id"`
	Number   int      `json:"number"`
	Question string   `json:"question"`
	Options  []string `json:"options"` // none for a question answered by OK
	Many     bool     `json:"many"`
	Decided  string   `json:"decided,omitzero"`
	Shown    Shown    `json:"shown,omitzero"` // left out of floe answers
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
