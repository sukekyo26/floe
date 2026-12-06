package store_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"floe/internal/ask"
	"floe/internal/store"
)

// What the reader asks back on a question stands in place of its answer: it leaves the question unanswered, an answer
// takes it away and it takes an answer away, with its reply. A reply is kept on a query alone and changes nothing the
// pane tells of the answers. A file of the answers that never held a query is written as builds before queries wrote
// it, and its mark is theirs; a query of another page of the slug, of a question taken off the page or of one decided
// is none; one no write makes is refused, and not written over.
func TestQueries(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := floeDrawing(t)
	src := func(questions ...string) string {
		return "lang: en\ntemplate: report\ntitle: T\nsections:\n  - parts:\n      - asks:\n" + strings.Join(questions, "")
	}
	const pick = "          - {id: pick, question: Pick?, options: [a, b]}\n"
	const two = "          - {id: two, question: Two?, options: [c, d]}\n"
	publish(t, s, dw, "q.yaml", src(pick, two), nil, store.Options{Slug: new("q")})
	file := filepath.Join(root, "q", "answers.json")
	bytesOf := func() []byte {
		t.Helper()
		b, err := os.ReadFile(file) //nolint:gosec // G304: the test's own store
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	page := func() ask.Page {
		t.Helper()
		got, err := s.Answers("q")
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	asked := func(id string) *ask.Asked {
		t.Helper()
		for _, q := range page().Questions {
			if q.ID == id {
				return &q
			}
		}
		return nil
	}

	if _, err := s.Answer("q", "pick", []int{0}, "", 1); err != nil {
		t.Fatal(err)
	}
	before := bytesOf()
	if err := s.Unanswer("q", "two", 1); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytesOf(), before) {
		t.Error("taking away an answer where there was none wrote the answers")
	}
	// The mark as builds before queries made it, of the same answers
	sum := sha256.New()
	if err := json.NewEncoder(sum).Encode(struct {
		ID     string   `json:"id"`
		Picked []string `json:"picked"`
		Text   string   `json:"text"`
	}{ID: "pick", Picked: []string{"a"}, Text: ""}); err != nil {
		t.Fatal(err)
	}
	if got, want := page().Seen, hex.EncodeToString(sum.Sum(nil)); got != want {
		t.Errorf("the mark of answers without a query is %s, not the one before queries, %s", got, want)
	}
	if _, err := s.Query("q", "two", "  What is c?  ", 1); err != nil {
		t.Fatal(err)
	}
	if q := asked("two").Query; q == nil || q.Text != "What is c?" || q.Reply != "" {
		t.Errorf("a query kept as %+v", q)
	}
	if err := s.Unquery("q", "two", 1); err != nil {
		t.Fatal(err)
	}
	if after := bytesOf(); !bytes.Equal(after, before) {
		t.Errorf("a query written and taken away left the file\n%s\nnot as it was\n%s", after, before)
	}

	if _, err := s.Query("q", "pick", "Why a?", 1); err != nil {
		t.Fatal(err)
	}
	if q := asked("pick"); q.Answer != nil || q.Query == nil {
		t.Errorf("a query on an answered question: answer %+v, query %+v", q.Answer, q.Query)
	}
	if page().Answered {
		t.Error("a question asked back counts as answered")
	}
	seen, read := page().Seen, page().Read
	if _, err := s.Reply("q", "pick", "Because a is first.\nThat is all.", 1); err != nil {
		t.Fatal(err)
	}
	if q := asked("pick").Query; q == nil || q.Reply != "Because a is first.\nThat is all." || q.Text != "Why a?" {
		t.Errorf("a reply kept as %+v", q)
	}
	if now := page(); now.Seen != seen || now.Read != read {
		t.Errorf("a reply changed the mark %s to %s, the read %q to %q", seen, now.Seen, read, now.Read)
	}
	if _, err := s.Query("q", "pick", "And b?", 1); err != nil {
		t.Fatal(err)
	}
	if q := asked("pick").Query; q == nil || q.Reply != "" {
		t.Errorf("a query again kept the reply to the one before: %+v", q)
	}
	if _, err := s.Answer("q", "pick", []int{1}, "", 1); err != nil {
		t.Fatal(err)
	}
	if q := asked("pick"); q.Query != nil || q.Answer == nil {
		t.Errorf("an answer left the query %+v", q.Query)
	}
	for _, c := range []struct{ what, id, text, key string }{
		{"a reply to no query", "two", "So.", "answer_no_query"},
		{"a reply of no words", "pick", " ", "answer_words_none"},
		{"a reply too long", "pick", strings.Repeat("x", ask.TextMax+1), "answer_text_long"},
	} {
		if _, err := s.Reply("q", c.id, c.text, 1); keyOf(err) != c.key {
			t.Errorf("%s: %v, want %s", c.what, err, c.key)
		}
	}
	if _, err := s.Query("q", "two", "", 1); keyOf(err) != "answer_words_none" {
		t.Errorf("a query of no words: %v", err)
	}
	if _, err := s.Query("q", "nope", "Why?", 1); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a query on no question: %v", err)
	}

	if _, err := s.Answer("q", "two", []int{0}, "", 1); err != nil {
		t.Fatal(err)
	}
	waitOn := true
	if _, err := s.SetSettings(store.SettingsEdit{Theme: nil, TaskMode: nil, WaitAnswers: &waitOn}); err != nil {
		t.Fatal(err)
	}
	if err := s.Confirm("q", 1); err != nil {
		t.Fatal(err)
	}
	confirmed := bytesOf()
	if err := s.Unquery("q", "two", 1); err != nil {
		t.Fatal(err)
	}
	if !page().Confirmed {
		t.Error("taking away a query where there was none took the confirming away")
	}
	if !bytes.Equal(bytesOf(), confirmed) {
		t.Error("taking away a query where there was none wrote the answers")
	}
	if _, err := s.Query("q", "two", "What is c?", 1); err != nil {
		t.Fatal(err)
	}
	if page().Confirmed {
		t.Error("a query left the answers confirmed")
	}
	publish(t, s, dw, "q.yaml", src(pick), nil, store.Options{Slug: new("q")})
	if q := asked("two"); q != nil {
		t.Errorf("a question taken off the page is asked: %+v", q)
	}
	publish(t, s, dw, "q.yaml", src(pick, two), nil, store.Options{Slug: new("q")})
	if q := asked("two"); q == nil || q.Query == nil {
		t.Error("the query did not come back with its question")
	}
	publish(t, s, dw, "q.yaml", src(pick, "          - {id: two, question: Two?, options: [c, d], decided: c}\n"), nil,
		store.Options{Slug: new("q")})
	if q := asked("two"); q == nil || q.Query != nil {
		t.Error("a question decided shows its query")
	}
	if _, err := s.Query("q", "two", "Why c?", 4); keyOf(err) != "answer_decided" {
		t.Errorf("a query on a question decided: %v", err)
	}
	if _, err := s.Reply("q", "two", "So.", 4); keyOf(err) != "answer_decided" {
		t.Errorf("a reply on a question decided: %v", err)
	}
	if _, err := s.Reply("q", "nope", "So.", 4); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a reply on no question: %v", err)
	}
	publish(t, s, dw, "q.yaml", src(pick, two), nil, store.Options{Slug: new("q")})
	good := bytesOf()
	other := strings.Replace(string(good), `"page": "`, `"page": "x`, 1)
	if err := os.WriteFile(file, []byte(other), 0o600); err != nil { //nolint:gosec // G703: the test's own store
		t.Fatal(err)
	}
	if q := asked("two"); q.Query != nil {
		t.Error("the query of another page of the slug is shown")
	}

	for _, c := range []struct{ what, from, to, says string }{
		{"no words", `"text": "What is c?"`, `"text": ""`, "the query on two has no words"},
		{"words untrimmed", `"text": "What is c?"`, `"text": " What is c?"`, "the query on two has words with blanks"},
		{"a reply untrimmed", `"reply": ""`, `"reply": "x "`, "the query on two has words with blanks"},
		{
			"both", `"queries": {`, `"queries": {"pick": {"text": "Why?", "at": "2026-01-02T15:04:05Z", "reply": ""},`,
			"both an answer to pick and a query on it",
		},
	} {
		broken := strings.Replace(string(good), c.from, c.to, 1)
		if broken == string(good) {
			t.Fatalf("%s: %s not in %s", c.what, c.from, good)
		}
		if err := os.WriteFile(file, []byte(broken), 0o600); err != nil { //nolint:gosec // G703: the test's own store
			t.Fatal(err)
		}
		if _, err := s.Answers("q"); keyOf(err) != "store_answers_broken" || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", c.what, err)
		}
		if _, err := s.Query("q", "two", "Again?", 5); keyOf(err) != "store_answers_broken" {
			t.Errorf("%s: a query written over it: %v", c.what, err)
		}
		if now := bytesOf(); string(now) != broken {
			t.Errorf("%s: the file written over", c.what)
		}
	}
}
