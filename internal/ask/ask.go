// Package ask holds the questions a page asks, an item of the part asks each that has an id, as its page declares
// them when it is drawn. A person answers them on the management page, beside the page; an agent reads the answers
// with floe answers. It is the one shape of a question that the drawing, the store, the server and the CLI share.
package ask

// Question is a question of a page: its id, its question and options as the data file writes them (Markdown), whether
// any number of the options may be picked, what was decided ("" for nothing yet), and the words the management page
// shows of it.
type Question struct {
	ID       string   `json:"id"`
	Question string   `json:"question"`
	Options  []string `json:"options"` // none for a question answered by OK
	Many     bool     `json:"many"`
	Decided  string   `json:"decided,omitzero"`
	Shown    Shown    `json:"shown"`
}

// Shown is a question's words as text, its Markdown's marks left out: what the management page shows, as text.
type Shown struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
}
