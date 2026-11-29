package server

import "testing"

// A page drawn with an older generation of the drawing than those kept is answered but not kept over them, and past
// the limit every page kept is let go.
func TestSamplesGenerationAndLimit(t *testing.T) {
	t.Parallel()

	c := newSamples()
	a, b := sampleKey{kind: "parts", name: "a", lang: "en", theme: ""}, sampleKey{kind: "parts", name: "b", lang: "en", theme: ""}
	c.put(2, a, []byte("new"))
	c.put(1, a, []byte("old"))
	if got, ok := c.get(2, a); !ok || string(got) != "new" {
		t.Errorf("generation 2 keeps %q %v, want new", got, ok)
	}
	if _, ok := c.get(1, a); ok {
		t.Error("generation 1, older than the one kept, was kept")
	}
	c.put(3, b, []byte("next"))
	if _, ok := c.get(3, a); ok {
		t.Error("a page of generation 2 stayed once one of 3 was kept")
	}

	c.limit = 10
	c.put(3, a, []byte("123456"))
	c.put(3, b, []byte("123456"))
	_, kept := c.get(3, a)
	got, ok := c.get(3, b)
	if kept || !ok || string(got) != "123456" || c.size != 6 {
		t.Errorf("past the limit: a kept %v, b %q %v, size %d; want a gone, b kept, 6", kept, got, ok, c.size)
	}
}
