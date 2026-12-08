package store_test

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"floe/internal/ask"
	"floe/internal/store"
)

// textsPage is a report of one text part for each of texts, in order.
func textsPage(texts ...string) string {
	src := "lang: en\ntemplate: report\ntitle: T\nsections:\n  - parts:\n"
	for _, text := range texts {
		src += "      - text: " + text + "\n"
	}
	return src
}

// A comment is kept on a place of the page's table alone, with the head of its value, and answered with the answers;
// a reply goes to it, and one deleted leaves its id given. A publish moves a comment whose value went to one other
// place, tells one whose value changed stale and one whose place went lost, and leaves the confirming as it is.
func TestComments(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := floeDrawing(t)
	publish(t, s, dw, "c.yaml", textsPage("alpha", "beta"), nil, store.Options{Slug: new("c")})
	const first, second = "#/sections/0/parts/0/text", "#/sections/0/parts/1/text"
	got, err := s.Comment("c", second, "  Is beta right?  ", 1)
	if err != nil {
		t.Fatal(told(err, root))
	}
	if got.ID != "c.1" || got.Head != "beta" || got.Text != "Is beta right?" || got.Line != 7 || got.Stale || got.Lost {
		t.Errorf("comment %+v", got)
	}
	for _, c := range []struct {
		name, pointer, text string
		version             int
	}{
		{"a place of no table", "#/sections/0", "x", 1},
		{"no words", first, " ", 1},
		{"an old version", first, "x", 2},
	} {
		if _, err = s.Comment("c", c.pointer, c.text, c.version); err == nil {
			t.Errorf("%s: kept", c.name)
		}
	}
	if _, err = s.Comment("c", first, "Alpha?", 1); err != nil {
		t.Fatal(told(err, root))
	}
	if _, err = s.ReplyComment("c", "c.1", "Yes.", 1); err != nil {
		t.Fatal(told(err, root))
	}
	if _, err = s.ReplyComment("c", "c.9", "Yes.", 1); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a reply to no comment: %v", err)
	}
	if err = s.Uncomment("c", "c.2", 1); err != nil {
		t.Fatal(err)
	}
	if got, err = s.Comment("c", first, "Alpha, again?", 1); err != nil || got.ID != "c.3" {
		t.Errorf("after c.2 deleted: %+v, %v", got, err)
	}

	comments := func(step string, want ...string) {
		t.Helper()
		page, unread := s.Answers("c")
		if unread != nil {
			t.Fatal(told(unread, root))
		}
		shown := make([]string, len(page.Comments))
		for i, c := range page.Comments {
			shown[i] = c.ID + " " + c.Pointer + " " + strconv.Itoa(c.Line) + " " + c.Reply
			if c.Stale {
				shown[i] += " stale"
			}
			if c.Lost {
				shown[i] += " lost"
			}
		}
		if strings.Join(shown, "; ") != strings.Join(want, "; ") || page.Commentable != ask.CommentYes {
			t.Errorf("%s: %q, %s; want %q", step, shown, page.Commentable, want)
		}
	}
	comments("commented", "c.1 "+second+" 7 Yes.", "c.3 "+first+" 6 ")

	publish(t, s, dw, "c.yaml", textsPage("new", "alpha", "beta"), nil, store.Options{Slug: new("c")})
	comments("an item put before", "c.1 #/sections/0/parts/2/text 8 Yes.", "c.3 #/sections/0/parts/1/text 7 ")
	publish(t, s, dw, "c.yaml", textsPage("new", "alpha", "gamma"), nil, store.Options{Slug: new("c")})
	comments("beta changed", "c.1 #/sections/0/parts/2/text 8 Yes. stale", "c.3 #/sections/0/parts/1/text 7 ")
	publish(t, s, dw, "c.yaml", textsPage("beta", "alpha"), nil, store.Options{Slug: new("c")})
	comments("beta back, before: stale before, so not moved", "c.1 #/sections/0/parts/2/text 0 Yes. lost",
		"c.3 #/sections/0/parts/1/text 7 ")

	// Another page of the slug: no comment of the one before, and no id given twice.
	publish(t, s, dw, "other.yaml", textsPage("alpha"), nil, store.Options{Slug: new("c"), Force: true})
	comments("another page")
	if got, err = s.Comment("c", first, "New page?", s.ReadMeta("c").LastNumber()); err != nil || got.ID != "c.4" {
		t.Errorf("on another page: %+v, %v", got, err)
	}

	// A page drawn before tables were kept takes comments once drawn again.
	m := s.ReadMeta("c")
	if err = os.Remove(filepath.Join(root, "c", m.Source, "items.json")); err != nil {
		t.Fatal(err)
	}
	if page, err := s.Answers("c"); err != nil || page.Commentable != ask.CommentRedraw || page.Comments[0].Lost != true {
		t.Errorf("no items.json: %s %+v %v", page.Commentable, page.Comments, err)
	}
}

// No page keeps more than 100 comments, and answers.json of a comment no write makes is refused.
func TestCommentsBounded(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := floeDrawing(t)
	publish(t, s, dw, "c.yaml", textsPage("alpha"), nil, store.Options{Slug: new("c")})
	for i := range 100 {
		if _, err := s.Comment("c", "#/sections/0/parts/0/text", "n"+strconv.Itoa(i), 1); err != nil {
			t.Fatal(told(err, root))
		}
	}
	if _, err := s.Comment("c", "#/sections/0/parts/0/text", "one more", 1); err == nil {
		t.Error("a comment past 100 kept")
	}
	file := filepath.Join(root, "c", "answers.json")
	b, err := os.ReadFile(file) //nolint:gosec // G304: the test's own store
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(file, []byte(strings.Replace( //nolint:gosec // G703: the test's own store
		string(b), `"lastComment": 100`, `"lastComment": 99`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Answers("c"); err == nil || !strings.Contains(err.Error(), "past lastComment") {
		t.Errorf("an id past lastComment: %v", err)
	}
}

// A comment moves to a value's one other place alone: one whose value is at two places, or whose table before is not
// kept, stays, told stale. A table that does not read is no table: the page takes no comment and publishes, and a
// rebuild writes it again.
func TestCommentsStay(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := floeDrawing(t)
	const first = "#/sections/0/parts/0/text"
	shown := func(slug string) (string, ask.Comment) {
		t.Helper()
		page, err := s.Answers(slug)
		if err != nil {
			t.Fatal(told(err, root))
		}
		return page.Commentable, page.Comments[0]
	}
	comment := func(slug, pointer string) {
		t.Helper()
		if _, err := s.Comment(slug, pointer, "Why?", s.ReadMeta(slug).LastNumber()); err != nil {
			t.Fatal(told(err, root))
		}
	}

	publish(t, s, dw, "two.yaml", textsPage("x", "y"), nil, store.Options{Slug: new("two")})
	comment("two", first)
	publish(t, s, dw, "two.yaml", textsPage("new", "x", "x"), nil, store.Options{Slug: new("two")})
	if _, c := shown("two"); c.Pointer != first || !c.Stale {
		t.Errorf("a value at two places: %+v", c)
	}

	publish(t, s, dw, "none.yaml", textsPage("x"), nil, store.Options{Slug: new("none")})
	comment("none", first)
	table := filepath.Join(root, "none", s.ReadMeta("none").Source, "items.json")
	if err := os.WriteFile(table, []byte("{bad"), 0o600); err != nil {
		t.Fatal(err)
	}
	if commentable, c := shown("none"); commentable != ask.CommentRedraw || !c.Lost {
		t.Errorf("a table that does not read: %s %+v", commentable, c)
	}
	if _, err := s.Comment("none", first, "Again?", 1); err == nil {
		t.Error("a comment kept on a table that does not read")
	}
	if _, err := s.Rebuild(t.Context(), dw); err != nil {
		t.Fatal(told(err, root))
	}
	if commentable, c := shown("none"); commentable != ask.CommentYes || c.Lost {
		t.Errorf("rebuilt: %s %+v", commentable, c)
	}
	table = filepath.Join(root, "none", s.ReadMeta("none").Source, "items.json")
	if err := os.Remove(table); err != nil {
		t.Fatal(err)
	}
	publish(t, s, dw, "none.yaml", textsPage("new", "x"), nil, store.Options{Slug: new("none")})
	if _, c := shown("none"); c.Pointer != first || !c.Stale {
		t.Errorf("no table before: %+v", c)
	}
}

// A comment on an item of a list a template draws itself (handoff's next) goes with the item to its new place.
func TestCommentsOnFieldsMove(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := floeDrawing(t)
	page := func(next string) string {
		return "lang: en\ntemplate: handoff\ntitle: T\ndate: 2026-12-08\nnext: [" + next + "]\n"
	}
	publish(t, s, dw, "h.yaml", page("alpha, beta"), nil, store.Options{Slug: new("h")})
	if _, err := s.Comment("h", "#/next/1", "Why?", s.ReadMeta("h").LastNumber()); err != nil {
		t.Fatal(told(err, root))
	}
	publish(t, s, dw, "h.yaml", page("beta, alpha"), nil, store.Options{Slug: new("h")})
	got, err := s.Answers("h")
	if err != nil {
		t.Fatal(told(err, root))
	}
	if c := got.Comments[0]; c.Pointer != "#/next/0" || c.Stale || c.Lost || c.Head != "beta" {
		t.Errorf("moved: %+v", c)
	}
}
