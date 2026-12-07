package store

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"

	"floe/internal/ask"
	"floe/internal/files"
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
// page's taking comments (ask.Commentable's values): nil but for CommentYes.
func (s *Store) placesOf(slug string, m *Meta) (map[string]ask.Spot, string, error) {
	dir, ok := s.copyDir(slug, m)
	if !ok || m.Template == "" {
		return nil, ask.CommentNo, nil
	}
	file := filepath.Join(dir, spotsName)
	b, _, err := files.Read(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ask.CommentRedraw, nil
	}
	if err != nil {
		return nil, "", usererr.CannotRead(file, err) //nolint:wrapcheck // the system's words, at the file
	}
	var got spotsFile
	if err = readStrict(b, &got); err != nil {
		return nil, "", usererr.NewAt(file, 0, 0, "store_answers_broken", err.Error())
	}
	if got.Over {
		return nil, ask.CommentLarge, nil
	}
	places := make(map[string]ask.Spot, len(got.Spots))
	for _, spot := range got.Spots {
		places[spot.Pointer] = spot
	}
	return places, ask.CommentYes, nil
}

// placesBefore is the table of places of the page m of slug before a save, by pointer: nil for none (no page, or a
// table not kept).
func (s *Store) placesBefore(slug string, m *Meta) (map[string]ask.Spot, error) {
	if m == nil {
		return nil, nil //nolint:nilnil // no page before, no table
	}
	places, _, err := s.placesOf(slug, m)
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
	places, _, err := s.placesOf(slug, m)
	if err != nil {
		return ask.Place{}, err
	}
	spot, ok := places[pointer]
	if !ok {
		return ask.Place{}, ErrNotFound
	}
	return ask.Place{Head: spot.Head, Line: spot.Line}, nil
}

// Comment keeps text, trimmed, as the reader's comment on the place pointer of the page slug, on its version version,
// its last, and answers it: refused for a place its table has not (a link, a page drawn before tables, an author's
// own pointer), and past commentMax. A comment leaves the confirming as it is.
func (s *Store) Comment(slug, pointer, text string, version int) (ask.Comment, error) {
	text, err := wordsOf(text)
	if err != nil {
		return ask.Comment{}, err
	}
	var kept ask.Comment
	err = s.withAnswers(slug, version, func(m *Meta, got *answers) error {
		places, _, unread := s.placesOf(slug, m)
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

// Uncomment removes the comment id of the page slug, on its version version, its last: none is nothing to remove.
func (s *Store) Uncomment(slug, id string, version int) error {
	return s.withAnswers(slug, version, func(_ *Meta, got *answers) error {
		for i, c := range got.Comments {
			if c.ID == id {
				got.Comments = append(got.Comments[:i], got.Comments[i+1:]...)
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
	err = s.withAnswers(slug, version, func(m *Meta, got *answers) error {
		for i, c := range got.Comments {
			if c.ID != id {
				continue
			}
			c.Reply = text
			places, _, unread := s.placesOf(slug, m)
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
func moveComments(got *answers, before map[string]ask.Spot, now []ask.Spot) {
	if before == nil || now == nil {
		return
	}
	for _, c := range got.Comments {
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
