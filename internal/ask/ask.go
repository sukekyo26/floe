// Package ask holds the questions a page asks, an item of the part asks each that has an id, as its page declares
// them when it is drawn. A person answers them on the management page, beside the page; an agent reads the answers
// with floe answers. It is the one shape of a question that the drawing, the store, the server and the CLI share.
package ask

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// Question is a question of a page: its id, its number as the page shows it (Q1, from 1 through the page, a question
// without an id counted), its question and options as the data file writes them (Markdown, a card's title for a
// question of cards), whether any number of the options may be picked, the option recommended (recommend when it is
// one of the options, "" for none), what was decided ("" for nothing yet), and the words the management page shows of
// it.
type Question struct {
	ID        string   `json:"id"`
	Number    int      `json:"number"`
	Question  string   `json:"question"`
	Options   []string `json:"options"` // none for a question answered by OK
	Many      bool     `json:"many"`
	Recommend string   `json:"recommend"`
	Decided   string   `json:"decided,omitzero"`
	Shown     Shown    `json:"shown,omitzero"` // left out of floe answers
}

// Shown is a question's words as text, its Markdown's marks left out: what the management page shows, as text.
type Shown struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
}

// Read and Changed are a Page's Read: the answers read as they are, or changed since.
const (
	Read    = "read"
	Changed = "changed"
)

// Page is a page's questions with their answers, as GET /api/pages/{slug}/answers answers: the version they are of,
// the page's last (0 for a link, which asks none), and whether the reader confirmed the answers on it.
type Page struct {
	Version   int  `json:"version"`
	Confirmed bool `json:"confirmed"`
	// ConfirmedAt is when the reader confirmed the answers, "" while they are not
	ConfirmedAt string `json:"confirmedAt,omitzero"`
	// Read is what the management page tells of floe answers' read of the answers: Read, Changed, or "" for none
	Read string `json:"read,omitzero"`
	// ReadAt is when floe answers read them, "" while Read is
	ReadAt string `json:"readAt,omitzero"`
	// WaitAnswers is the setting of the same name, for the management page to show the button to confirm by
	WaitAnswers bool `json:"waitAnswers,omitzero"`
	// Answered is whether every question left to answer, one at least, has an answer to it as it is: the answers may be
	// confirmed then, and only then
	Answered bool `json:"answered,omitzero"`
	// Seen is the mark of the answers as they are, which floe answers sends back once it printed them
	Seen      string  `json:"seen,omitzero"`
	Questions []Asked `json:"questions"`
	// Comments are the reader's comments on places of the page, oldest first, none for none
	Comments []Comment `json:"comments"`
	// Commentable says whether the page takes comments: CommentYes, CommentRedraw, CommentLarge or CommentNo
	Commentable string `json:"commentable"`
}

// What Page's Commentable says: the page takes comments; it would once published again or rebuilt, being drawn
// before its places were kept; it has too many places to keep; it takes none (a link, a page published as HTML).
const (
	CommentYes    = "yes"
	CommentRedraw = "redraw"
	CommentLarge  = "large"
	CommentNo     = "no"
)

// Place is a place of the page a reader may comment on, as the management page shows it before a comment is sent:
// the head of its value and its line in the data file of the last version.
type Place struct {
	Head string `json:"head"`
	Line int    `json:"line"`
}

// IsCommentID is whether id names a comment, not a question: a question's id holds no dot.
func IsCommentID(id string) bool {
	return strings.Contains(id, ".")
}

// Comment is a reader's comment on a place of the page, as floe answers prints it: its id (c.<n>), the place's
// pointer, its line in the data file of the last version (0 when lost), the head of the value commented on, the
// words, when (UTC), the version commented on, the agent's reply ("" until it replies), whether the value has changed
// since (stale), and whether the last version has the place no more (lost).
type Comment struct {
	ID      string `json:"id"`
	Pointer string `json:"pointer"`
	Line    int    `json:"line"`
	Head    string `json:"head"`
	Text    string `json:"text"`
	At      string `json:"at"`
	Version int    `json:"version"`
	Reply   string `json:"reply"`
	Stale   bool   `json:"stale"`
	Lost    bool   `json:"lost"`
}

// Asked is a question with its answer, nil for none yet, and what the reader asked back on it in place of an answer,
// nil for nothing: a question has one of the two at most.
type Asked struct {
	Question
	Answer *Answer `json:"answer"`
	Query  *Query  `json:"query,omitzero"`
}

// Query is what the reader asked back on a question in place of answering it: their words, when (UTC), and the
// agent's reply, "" until it replies. It is kept apart from Answer, as it answers nothing.
type Query struct {
	Text  string `json:"text"`
	At    string `json:"at"`
	Reply string `json:"reply"`
}

// Answer is what the reader answered a question: the options picked, as written (none for a question answered by
// OK), the words written under Another answer ("" for none), when, on which version of the page, and whether the
// question has changed since (stale).
type Answer struct {
	Picked  []string `json:"picked"`
	Text    string   `json:"text"`
	At      string   `json:"at"`
	Version int      `json:"version"`
	Stale   bool     `json:"stale"`
}

// Words are the words a question was answered on, as written: whether an answer is stale is told by them alone.
// The answer pane keeps a card's edits while they stay (answer-pane.tsx, its key): a field added here goes there too.
type Words struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
	Many     bool     `json:"many"`
}

// Words returns the words q is answered on.
func (q Question) Words() Words {
	return Words{Question: q.Question, Options: q.Options, Many: q.Many}
}

// Kept is an answer as the store keeps it: the options picked, as written, the words written under Another answer,
// when, on which version of the page, and the words of the question it answered. A file kept before the words has
// none, read as "".
type Kept struct {
	Picked  []string `json:"picked"`
	Text    string   `json:"text"`
	At      string   `json:"at"`
	Version int      `json:"version"`
	Asked   Words    `json:"asked"`
}

// Answer is k as an answer told, stale or not.
func (k Kept) Answer(stale bool) Answer {
	return Answer{Picked: k.Picked, Text: k.Text, At: k.At, Version: k.Version, Stale: stale}
}

// Stale reports whether q, as the page asks it now, is not what asked answered: its question, an option or many
// written otherwise.
func Stale(asked Words, q Question) bool {
	now := q.Words()
	return asked.Question != now.Question || asked.Many != now.Many || !slices.Equal(asked.Options, now.Options)
}

// TextMax is the most characters the words of an answer hold: the size of one answer, which the agent reads whole.
const TextMax = 2000

// Fault is what makes options picked, with words written, no answer to a question.
type Fault int

// The faults Check tells.
const (
	Fits        Fault = iota // an answer
	NotAnOption              // a text that is none of the options
	Twice                    // an option picked twice
	NotOne                   // other than one option or the words in place of them, of a question that takes one
	NotNone                  // an option, of a question answered by OK
	TooLong                  // words of more than TextMax characters
	Untrimmed                // words with blanks before or after them, which a write takes off
)

// Check tells what makes picked, the options picked as written, with text, the words written under Another answer, no
// answer to a question of w, Fits for none. Each option is one of its options, once; a question of options takes one,
// or the words in place of them; one of many takes any number beside the words; one answered by OK none, the words in
// place of OK. The words are trimmed, and TextMax characters at most.
func Check(w Words, picked []string, text string) Fault {
	if f := CheckText(text); f != Fits {
		return f
	}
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
	if len(w.Options) > 0 && !w.Many && Count(picked, text) != 1 {
		return NotOne
	}
	return Fits
}

// CheckText tells what makes text no words floe keeps, an answer's, a query's or a reply's: TooLong, Untrimmed, or
// Fits.
func CheckText(text string) Fault {
	if utf8.RuneCountInString(text) > TextMax {
		return TooLong
	}
	if text != strings.TrimSpace(text) {
		return Untrimmed
	}
	return Fits
}

// Count is how many answers picked with text holds: the options, and the words as one more.
func Count(picked []string, text string) int {
	if text == "" {
		return len(picked)
	}
	return len(picked) + 1
}

// Spot is a place of a page a reader may comment on: an item floe drew in a box of its own, or a field page.html named
// by place (data-floe-at), by its JSON pointer in the data file, the mark of its value (Mark), its line in the data
// file drawn, and the head of its first text, which the management page names it by.
type Spot struct {
	Pointer string `json:"pointer"`
	Mark    string `json:"mark"`
	Line    int    `json:"line"`
	Head    string `json:"head"`
}
