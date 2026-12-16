package store

import (
	"fmt"
	"strconv"
	"strings"

	"floe/internal/ask"
	"floe/internal/usererr"
)

// commentMax is how many comments a page keeps at most: a write from the browser, bounded as one of the trust
// boundary.
const commentMax = 100

// comment is a reader's comment as answers.json keeps it: the place's pointer, the mark and head of its value when
// commented on (of the table, not the value), the words, when, the version commented on, and the agent's reply.
type comment struct {
	ID      string `json:"id"`
	Pointer string `json:"pointer"`
	Mark    string `json:"mark"`
	Head    string `json:"head"`
	Text    string `json:"text"`
	At      string `json:"at"`
	Version int    `json:"version"`
	Reply   string `json:"reply"`
}

// placesOf is the table of places of the last version of the page m of slug, by pointer, and what it says of the
// page's taking comments (ask.Commentable's values): nil but for CommentYes, and nil with whole false, which reads
// no more of the table than tells its state (tableOf).
func (s *Store) placesOf(slug string, m *Meta, whole bool) (map[string]ask.Spot, string, error) {
	dir, ok := s.copyDir(slug, m)
	if !ok || m.Template == "" {
		return nil, ask.CommentNo, nil
	}
	return tableOf(dir, whole)
}

// placesBefore is the table of places of the page m of slug before a save, by pointer, when was, its answers, hold
// comments to move: nil for none (no page, no comment, or a table not kept).
func (s *Store) placesBefore(slug string, m *Meta, was *answers) (map[string]ask.Spot, error) {
	if m == nil || was == nil || was.Page != m.ID || len(was.Comments) == 0 {
		return nil, nil //nolint:nilnil // nothing to move
	}
	places, _, err := s.placesOf(slug, m, true)
	return places, err
}

// commentsOf is the comments got holds on the page m, as floe answers prints them by places, the table of its last
// version: none for those of another page.
func commentsOf(got *answers, m *Meta, places map[string]ask.Spot) []ask.Comment {
	shown := []ask.Comment{}
	if got == nil || got.Page != m.ID {
		return shown
	}
	for _, c := range got.Comments {
		spot, ok := places[c.Pointer]
		shown = append(shown, ask.Comment{
			ID: c.ID, Pointer: c.Pointer, Line: spot.Line, Head: c.Head, Text: c.Text, At: c.At, Version: c.Version,
			Reply: c.Reply, Stale: ok && spot.Mark != c.Mark, Lost: !ok,
		})
	}
	return shown
}

// uncommented says what of the comments of got no write may hold, "" for nothing.
func uncommented(got *answers) string {
	if len(got.Comments) > commentMax {
		return fmt.Sprintf("more than %d comments", commentMax)
	}
	ids := map[string]bool{}
	for _, c := range got.Comments {
		switch n, ok := commentNumber(c.ID); {
		case !ok || n > got.LastComment:
			return fmt.Sprintf("a comment of the id %q, past lastComment %d", c.ID, got.LastComment)
		case ids[c.ID]:
			return fmt.Sprintf("the comment %s twice", c.ID)
		case !strings.HasPrefix(c.Pointer, "#") || !isSeen(c.Mark):
			return fmt.Sprintf("the comment %s has the pointer %q and the mark %q", c.ID, c.Pointer, c.Mark)
		case timeOf(c.At).IsZero():
			return fmt.Sprintf("the comment %s has %s", c.ID, badTime(c.At))
		case c.Version < 1:
			return fmt.Sprintf("the comment %s has the version %d", c.ID, c.Version)
		case c.Text == "":
			return fmt.Sprintf("the comment %s has no words", c.ID)
		}
		ids[c.ID] = true
		for _, words := range []string{c.Text, c.Reply} {
			if f := ask.CheckText(words); f == ask.TooLong || f == ask.Untrimmed {
				return fmt.Sprintf("the comment %s has %s", c.ID, wordsFault(f))
			}
		}
	}
	return ""
}

// commentNumber is n of the id c.<n>, n from 1 as written by Comment; false for an id of another form.
func commentNumber(id string) (int, bool) {
	digits, ok := strings.CutPrefix(id, "c.")
	n, err := strconv.Atoi(digits)
	return n, ok && err == nil && n >= 1 && strconv.Itoa(n) == digits
}

// Place is the place pointer of the last version of the page slug: not found for no page, or a place its table has
// not (a link, a page of no table, or of too many places).
func (s *Store) Place(slug, pointer string) (ask.Place, error) {
	m := s.ReadMeta(slug)
	if m == nil {
		return ask.Place{}, ErrNotFound
	}
	places, _, err := s.placesOf(slug, m, true)
	if err != nil {
		return ask.Place{}, err
	}
	spot, ok := places[pointer]
	if !ok {
		return ask.Place{}, ErrNotFound
	}
	return ask.Place{Head: spot.Head, Line: spot.Line}, nil
}

// LIMIT: a page removed (floe rm) takes its answers.json with it, so one made again at its slug gives c.1 again, and a
// reply sent late to the page removed goes to the new one's comment. Keep the number apart if that comes to mislead.
// Comment keeps text, trimmed, as the reader's comment on the place pointer of the page slug, on its version version,
// its last, and answers it: refused for a place its table has not (a link, a page drawn before tables, an author's
// own pointer), and past commentMax. A comment leaves the confirming as it is.
func (s *Store) Comment(slug, pointer, text string, version int) (ask.Comment, error) {
	text, err := wordsOf(text)
	if err != nil {
		return ask.Comment{}, err
	}
	var kept ask.Comment
	err = s.withComments(slug, version, func(m *Meta, got *answers) error {
		places, _, unread := s.placesOf(slug, m, true)
		if unread != nil {
			return unread
		}
		spot, ok := places[pointer]
		if !ok {
			return usererr.New("comment_no_place", pointer, slug)
		}
		if len(got.Comments) >= commentMax {
			return usererr.New("comment_many", commentMax)
		}
		got.LastComment++
		c := &comment{
			ID: "c." + strconv.Itoa(got.LastComment), Pointer: pointer, Mark: spot.Mark, Head: spot.Head, Text: text,
			At: Now(), Version: version, Reply: "",
		}
		got.Comments = append(got.Comments, c)
		kept = commentsOf(got, m, places)[len(got.Comments)-1]
		return nil
	})
	if err != nil {
		return ask.Comment{}, err
	}
	return kept, nil
}

// Uncomment removes the comment id of the page slug, on its version version, its last: none is nothing to remove. One
// the agent replied to is tidied away, and tells of no change since the agent's read.
func (s *Store) Uncomment(slug, id string, version int) error {
	return s.withComments(slug, version, func(m *Meta, got *answers) error {
		for i, c := range got.Comments {
			if c.ID == id {
				seen := seenOf(got, m)
				got.Comments = append(got.Comments[:i], got.Comments[i+1:]...)
				if c.Reply != "" {
					keepRead(got, version, seen, m)
				}
				return nil
			}
		}
		return nil
	})
}

// ReplyComment keeps text, trimmed, as the agent's reply to the comment id of the page slug, on its version version,
// its last, in place of a reply before it, and answers the comment: not found for no comment of id.
func (s *Store) ReplyComment(slug, id, text string, version int) (ask.Comment, error) {
	text, err := wordsOf(text)
	if err != nil {
		return ask.Comment{}, err
	}
	var kept ask.Comment
	err = s.withComments(slug, version, func(m *Meta, got *answers) error {
		for i, c := range got.Comments {
			if c.ID != id {
				continue
			}
			c.Reply = text
			places, _, unread := s.placesOf(slug, m, true)
			if unread != nil {
				return unread
			}
			kept = commentsOf(got, m, places)[i]
			return nil
		}
		return ErrNotFound
	})
	if err != nil {
		return ask.Comment{}, err
	}
	return kept, nil
}

// moveComments moves each comment of got whose value was as commented on in before, the table of the version before,
// to the one place of now, the table of the version saved, that holds the same value, when its own place does not:
// one changed before, or of a table not kept (nil), stays, as one whose value is at no place, or at two.
// LIMIT: a comment whose value was changed and moved in one publish stays where it was, told stale on the value now
// there. Match by more than the value if readers come to meet it.
// LIMIT: a value written twice on a page (two notes of the same text) moved by an item put before both matches two
// places, so its comment stays where it was, told stale on another part. Match by more than the value if readers come
// to meet it.
// LIMIT: an item taken out of a list brings the one after it to its pointer, where its comment stays, told stale on
// the other item's value. Match by more than the value if readers come to meet it.
func moveComments(got *answers, before map[string]ask.Spot, now []ask.Spot) {
	if now == nil || len(now) > maxSpots {
		return
	}
	for _, c := range got.Comments {
		// A table not kept before (nil) holds no place, so its comments stay
		if was, ok := before[c.Pointer]; !ok || was.Mark != c.Mark {
			continue
		}
		var same []string
		for _, spot := range now {
			if spot.Mark == c.Mark {
				same = append(same, spot.Pointer)
			}
		}
		if len(same) == 1 {
			c.Pointer = same[0]
		}
	}
}
