package store_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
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
		if now := fmt.Sprintf("answered %t, confirmed %t, read %q", got.Answered, got.Confirmed, got.Read); now != want {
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
	// readBy reads the answers as floe answers does, and tells it read them on version
	readBy := func(version int) {
		t.Helper()
		got, err := s.Answers("q")
		if err != nil {
			t.Fatal(err)
		}
		if err = s.ReadBy("q", version, got.Seen); err != nil {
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
	read("none yet", "answered false, confirmed false, read \"\"")
	if got := confirm(1); got != "answer_unanswered" {
		t.Errorf("confirmed with no answer: %s", got)
	}
	answer()
	read("answered", "answered true, confirmed false, read \"\"")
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
	// apart puts the next write in a later millisecond than the one before it: the times are of milliseconds, and a
	// read in the millisecond of a confirming counts as after it
	apart := func() { time.Sleep(2 * time.Millisecond) }
	readBy(1)
	read("read before a confirming", "answered true, confirmed false, read \"\"")
	apart()
	confirm(1)
	read("confirmed after the read", "answered true, confirmed true, read \"\"")
	apart()
	readBy(1)
	read("read by the agent", "answered true, confirmed true, read \"read\"")
	was := setBack()
	readBy(1)
	if kept() != was {
		t.Error("a second read wrote the answers again, its time in place of the first")
	}
	wait(false)
	read("the setting off, the read as it was", "answered true, confirmed false, read \"read\"")
	wait(true)
	read("the setting on again", "answered true, confirmed true, read \"read\"")
	answer()
	read("an answer written", "answered true, confirmed false, read \"\"")
	confirm(1)
	if err := s.Unanswer("q", "pick", 1); err != nil {
		t.Fatal(err)
	}
	read("an answer taken away", "answered false, confirmed false, read \"\"")
	answer()
	apart()
	confirm(1)
	publish(t, s, dw, "q.yaml", src("Pick?"), nil, store.Options{Slug: new("q")})
	read("published the same", "answered true, confirmed true, read \"\"")
	publish(t, s, dw, "q.yaml", src("Pick one?"), nil, store.Options{Slug: new("q")})
	read("a version since, the answer stale", "answered false, confirmed false, read \"\"")
	readBy(1)
	read("read as of the version before", "answered false, confirmed false, read \"\"")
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

// While the user tells agents of the answers, the pane tells of floe answers' read of them: none before it, or of
// none; read while they are as it read them, the order of the options picked aside; changed since; none again on a
// version since. A change between floe answers' read and its record is told of, as it sends the mark it read.
func TestReadAnswers(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := floeDrawing(t)
	src := func(q string) string {
		return "lang: en\ntemplate: report\ntitle: T\nsections:\n  - parts:\n      - asks:\n" +
			"          - {id: many, question: " + q + ", options: [a, b, c], many: true}\n"
	}
	publish(t, s, dw, "q.yaml", src("Which?"), nil, store.Options{Slug: new("q")})
	page := func() (string, string) {
		t.Helper()
		got, err := s.Answers("q")
		if err != nil {
			t.Fatal(err)
		}
		return got.Read, got.Seen
	}
	read := func(what, want string) {
		t.Helper()
		if got, _ := page(); got != want {
			t.Errorf("%s: read %q, want %q", what, got, want)
		}
	}
	readBy := func(version int, seen string) {
		t.Helper()
		if err := s.ReadBy("q", version, seen); err != nil {
			t.Fatal(err)
		}
	}
	answer := func(picked ...int) {
		t.Helper()
		if _, err := s.Answer("q", "many", picked, "", 1); err != nil {
			t.Fatal(err)
		}
	}

	read("none yet", "")
	_, none := page()
	readBy(1, none)
	answer(0, 1)
	read("read of none, then answered", "")
	_, seen := page()
	readBy(1, seen)
	read("read", "read")
	answer(1, 0)
	read("the same options picked in another order", "read")
	answer(1)
	read("changed since", "changed")
	answer(0, 1)
	read("changed back", "read")
	readAt := func() string {
		t.Helper()
		got, err := s.Answers("q")
		if err != nil {
			t.Fatal(err)
		}
		return got.ReadAt
	}
	first := readAt()
	time.Sleep(2 * time.Millisecond) // the times are of milliseconds
	readBy(1, seen)
	if now := readAt(); now != first {
		t.Errorf("the same read again kept its time %s in place of the first's %s", now, first)
	}
	if err := s.Unanswer("q", "many", 1); err != nil {
		t.Fatal(err)
	}
	answer(0, 1)
	read("every answer taken away and given again", "read")
	wait := func(on bool) {
		t.Helper()
		if _, err := s.SetSettings(store.SettingsEdit{Theme: nil, TaskMode: nil, WaitAnswers: &on}); err != nil {
			t.Fatal(err)
		}
	}
	wait(true)
	if err := s.Confirm("q", 1); err != nil {
		t.Fatal(err)
	}
	read("read while told, then confirmed while agents wait", "")
	wait(false)
	_, seen = page()
	answer(2)
	readBy(1, seen)
	read("changed between the read and its record", "changed")
	if err := s.ReadBy("q", 1, "nope"); err == nil {
		t.Error("a read of no mark kept")
	}
	readBy(1, seen)
	publish(t, s, dw, "q.yaml", src("Which ones?"), nil, store.Options{Slug: new("q")})
	read("a version since", "")

	file := filepath.Join(root, "q", "answers.json")
	if _, err := s.Answer("q", "many", []int{0}, "", 2); err != nil {
		t.Fatal(err)
	}
	_, seen = page()
	readBy(2, seen)
	b, err := os.ReadFile(file) //nolint:gosec // G304: the test's own store
	if err != nil {
		t.Fatal(err)
	}
	other := strings.Replace(string(b), `"page": "`, `"page": "x`, 1)
	if err = os.WriteFile(file, []byte(other), 0o600); err != nil { //nolint:gosec // G703: the test's own store
		t.Fatal(err)
	}
	read("the read of another page of the slug", "")

	publish(t, s, dw, "e.yaml", src("Which?"), nil, store.Options{Slug: new("e")})
	if err = s.ReadBy("e", 1, none); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(root, "e", "answers.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a read of none, with none before it, made answers.json: %v", err)
	}

	b, err = os.ReadFile(file) //nolint:gosec // G304: the test's own store
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(file, []byte(strings.Replace(string(b), `"seen": "`, `"seen": "x`, 1)), 0o600); err != nil { //nolint:gosec // G703: the test's own store
		t.Fatal(err)
	}
	if _, err = s.Answers("q"); err == nil || !strings.Contains(err.Error(), "read has the version") {
		t.Errorf("a broken read: %v", err)
	}
}
