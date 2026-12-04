package ask_test

import (
	"testing"

	"floe/internal/ask"
)

func TestCheck(t *testing.T) {
	t.Parallel()

	ab := ask.Words{Question: "q", Options: []string{"a", "b"}, Many: false}
	many := ask.Words{Question: "q", Options: []string{"a", "b"}, Many: true}
	ok := ask.Words{Question: "q", Options: []string{}, Many: false}
	for _, c := range []struct {
		w      ask.Words
		picked []string
		want   ask.Fault
	}{
		{ab, []string{"a"}, ask.Fits},
		{ab, []string{}, ask.NotOne},
		{ab, []string{"a", "b"}, ask.NotOne},
		{ab, []string{"c"}, ask.NotAnOption},
		{many, []string{"b", "a"}, ask.Fits},
		{many, []string{}, ask.Fits},
		{many, []string{"a", "a"}, ask.Twice},
		{ok, []string{}, ask.Fits},
		{ok, []string{"a"}, ask.NotAnOption},
	} {
		if got := ask.Check(c.w, c.picked); got != c.want {
			t.Errorf("Check(%v, %q) = %d, want %d", c.w, c.picked, got, c.want)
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
