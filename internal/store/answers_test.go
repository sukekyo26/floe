package store_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	floepublish "floe/internal/publish"
	"floe/internal/store"
)

// The reader's confirming holds on the version it was given on, while agents wait for answers: an answer written or
// taken away takes it away, and so does a version published since, not a publish of the same; with the setting off it
// reads as none. A page with no version drawn, a link's, has nothing to confirm, and keeps reading.
func TestConfirm(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := floeDrawing(t)
	src := func(q string) string {
		return "lang: en\ntemplate: report\ntitle: T\nsections:\n  - parts:\n      - asks:\n" +
			"          - {id: pick, question: " + q + ", options: [a, b]}\n"
	}
	wait := func(on bool) {
		t.Helper()
		if _, err := s.SetSettings(store.SettingsEdit{Theme: nil, TaskMode: nil, WaitAnswers: &on}); err != nil {
			t.Fatal(err)
		}
	}
	confirmed := func(what string, want bool) {
		t.Helper()
		got, err := s.Answers("q")
		if err != nil {
			t.Fatal(err)
		}
		if got.Confirmed != want {
			t.Errorf("%s: confirmed %t, want %t", what, got.Confirmed, want)
		}
	}
	confirm := func() {
		t.Helper()
		got, err := s.Answers("q")
		if err != nil {
			t.Fatal(err)
		}
		if err = s.Confirm("q", got.Version); err != nil {
			t.Fatal(err)
		}
	}

	wait(true)
	publish(t, s, dw, "q.yaml", src("Pick?"), nil, store.Options{Slug: new("q")})
	confirmed("none yet", false)
	confirm()
	confirmed("confirmed", true)
	wait(false)
	confirmed("the setting off", false)
	wait(true)
	confirmed("the setting on again", true)
	if _, err := s.Answer("q", "pick", []int{0}, "", 1); err != nil {
		t.Fatal(err)
	}
	confirmed("an answer written", false)
	confirm()
	if err := s.Unanswer("q", "pick", 1); err != nil {
		t.Fatal(err)
	}
	confirmed("an answer taken away", false)
	confirm()
	publish(t, s, dw, "q.yaml", src("Pick?"), nil, store.Options{Slug: new("q")})
	confirmed("published the same", true)
	publish(t, s, dw, "q.yaml", src("Pick one?"), nil, store.Options{Slug: new("q")})
	confirmed("a version since", false)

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
