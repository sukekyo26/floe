package store_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	floepublish "floe/internal/publish"
	"floe/internal/store"
	"floe/internal/usererr"
)

// The reader's confirming holds on the version it was given on, while agents wait for answers, and is taken only once
// every question left to answer has an answer to it as it is: an answer written or taken away takes it away, and so
// does a version published since, not a publish of the same; with the setting off it reads as none. A page with no
// question left to answer, a link's, has nothing to confirm, and keeps reading.
func TestConfirm(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := floeDrawing(t)
	src := func(q string) string {
		return "lang: en\ntemplate: report\ntitle: T\nsections:\n  - parts:\n      - asks:\n" +
			"          - {id: pick, question: " + q + ", options: [a, b]}\n" +
			"          - {id: day, question: Which day?, decided: Sunday}\n"
	}
	wait := func(on bool) {
		t.Helper()
		if _, err := s.SetSettings(store.SettingsEdit{Theme: nil, TaskMode: nil, WaitAnswers: &on}); err != nil {
			t.Fatal(err)
		}
	}
	// read says whether the answers are answered and confirmed, as Answers tells
	read := func(what, want string) {
		t.Helper()
		got, err := s.Answers("q")
		if err != nil {
			t.Fatal(err)
		}
		if now := fmt.Sprintf("answered %t, confirmed %t, read %t", got.Answered, got.Confirmed, got.Read); now != want {
			t.Errorf("%s: %s, want %s", what, now, want)
		}
	}
	confirm := func(version int) string {
		t.Helper()
		if err := s.Confirm("q", version); err != nil {
			if e, ok := errors.AsType[*usererr.Error](err); ok {
				return e.Key
			}
			t.Fatal(err)
		}
		return "confirmed"
	}
	readBy := func(version int) {
		t.Helper()
		if err := s.ConfirmRead("q", version); err != nil {
			t.Fatal(err)
		}
	}
	answer := func() {
		t.Helper()
		if _, err := s.Answer("q", "pick", []int{0}, "", 1); err != nil {
			t.Fatal(err)
		}
	}

	wait(true)
	publish(t, s, dw, "q.yaml", src("Pick?"), nil, store.Options{Slug: new("q")})
	read("none yet", "answered false, confirmed false, read false")
	if got := confirm(1); got != "answer_unanswered" {
		t.Errorf("confirmed with no answer: %s", got)
	}
	answer()
	read("answered", "answered true, confirmed false, read false")
	wait(false)
	if got := confirm(1); got != "answer_not_waiting" {
		t.Errorf("confirmed while agents wait not: %s", got)
	}
	wait(true)
	file := filepath.Join(root, "q", "answers.json")
	// kept is the file as it is, its time set back first by was: a write of the same words still moves the time
	old := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	kept := func() string {
		t.Helper()
		b, err := os.ReadFile(file) //nolint:gosec // G304: the test's own store
		if err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(file)
		if err != nil {
			t.Fatal(err)
		}
		return info.ModTime().UTC().String() + "\n" + string(b)
	}
	setBack := func() string {
		t.Helper()
		if err := os.Chtimes(file, old, old); err != nil {
			t.Fatal(err)
		}
		return kept()
	}
	was := setBack()
	readBy(1)
	read("read before a confirming", "answered true, confirmed false, read false")
	if kept() != was {
		t.Error("a read of answers not confirmed wrote them")
	}
	confirm(1)
	read("confirmed", "answered true, confirmed true, read false")
	readBy(1)
	read("read by the agent", "answered true, confirmed true, read true")
	was = setBack()
	readBy(1)
	if kept() != was {
		t.Error("a second read wrote the answers again, its time in place of the first")
	}
	wait(false)
	read("the setting off", "answered true, confirmed false, read false")
	wait(true)
	read("the setting on again", "answered true, confirmed true, read true")
	answer()
	read("an answer written", "answered true, confirmed false, read false")
	confirm(1)
	if err := s.Unanswer("q", "pick", 1); err != nil {
		t.Fatal(err)
	}
	read("an answer taken away", "answered false, confirmed false, read false")
	answer()
	confirm(1)
	publish(t, s, dw, "q.yaml", src("Pick?"), nil, store.Options{Slug: new("q")})
	read("published the same", "answered true, confirmed true, read false")
	publish(t, s, dw, "q.yaml", src("Pick one?"), nil, store.Options{Slug: new("q")})
	read("a version since, the answer stale", "answered false, confirmed false, read false")
	readBy(1)
	read("read as of the version before", "answered false, confirmed false, read false")
	if got := confirm(2); got != "answer_unanswered" {
		t.Errorf("confirmed with a stale answer: %s", got)
	}

	home := filepath.Dir(root)
	dir := filepath.Join(home, "proj")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	html := filepath.Join(dir, "l.html")
	if err := os.WriteFile(html, []byte("<title>l</title>"), 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := floepublish.PrepareLink(t.Context(), s, dw, html, store.Options{Slug: new("l")}, "", home)
	if err != nil {
		t.Fatal(told(err, root))
	}
	if err = s.Save(e); err != nil {
		t.Fatal(err)
	}
	if err = s.Confirm("l", 0); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a link's page confirmed: %v, want not found", err)
	}
	if _, err = s.Answers("l"); err != nil {
		t.Errorf("a link's page after a confirm: %v", err)
	}
}
