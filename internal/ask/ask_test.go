package ask_test

import (
	"strings"
	"testing"

	"floe/internal/ask"
)

func TestCheck(t *testing.T) {
	t.Parallel()

	ab := ask.Words{Question: "q", Options: []string{"a", "b"}, Many: false}
	many := ask.Words{Question: "q", Options: []string{"a", "b"}, Many: true}
	ok := ask.Words{Question: "q", Options: []string{}, Many: false}
	long := strings.Repeat("あ", ask.TextMax)
	for _, c := range []struct {
		w      ask.Words
		picked []string
		text   string
		want   ask.Fault
	}{
		{ab, []string{"a"}, "", ask.Fits},
		{ab, []string{}, "", ask.NotOne},
		{ab, []string{"a", "b"}, "", ask.NotOne},
		{ab, []string{"c"}, "", ask.NotAnOption},
		{ab, []string{}, "x", ask.Fits},
		{ab, []string{"a"}, "x", ask.NotOne},
		{many, []string{"b", "a"}, "", ask.Fits},
		{many, []string{}, "", ask.Fits},
		{many, []string{"a", "a"}, "", ask.Twice},
		{many, []string{"a"}, "x", ask.Fits},
		{ok, []string{}, "", ask.Fits},
		{ok, []string{}, "x", ask.Fits},
		{ok, []string{"a"}, "", ask.NotNone},
		{ok, []string{}, long, ask.Fits},
		{ok, []string{}, long + "あ", ask.TooLong},
		{ok, []string{}, " x", ask.Untrimmed},
		{ok, []string{}, "x\n", ask.Untrimmed},
	} {
		if got := ask.Check(c.w, c.picked, c.text); got != c.want {
			t.Errorf("Check(%v, %q, %q) = %d, want %d", c.w, c.picked, c.text, got, c.want)
		}
	}
}

func TestStale(t *testing.T) {
	t.Parallel()

	q := ask.Question{ID: "x", Question: "q", Options: []string{"a", "b"}} //nolint:exhaustruct // the words alone
	if ask.Stale(q.Words(), q) {
		t.Error("the same words are stale")
	}
	for _, w := range []ask.Words{
		{Question: "q2", Options: []string{"a", "b"}},
		{Question: "q", Options: []string{"b", "a"}},
		{Question: "q", Options: []string{"a", "b"}, Many: true},
	} {
		if !ask.Stale(w, q) {
			t.Errorf("%v is not stale", w)
		}
	}
}
