package store_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"floe/internal/ask"
	"floe/internal/store"
)

// placesOf reads the items.json of the copy of the stored page slug: its pointers, and whether it was over.
func placesOf(t *testing.T, s *store.Store, root, slug string) ([]string, bool) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(copyOf(t, s, root, slug), "items.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Spots []ask.Spot `json:"spots"`
		Over  bool       `json:"over"`
	}
	if err = json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	pointers := make([]string, len(got.Spots))
	for i, s := range got.Spots {
		pointers[i] = s.Pointer
	}
	return pointers, got.Over
}

// Each write of a copy keeps the places of its page with it: a publish, a theme picked and a rebuild, which writes
// a new copy; a rebuild whose page is the same keeps the copy and its places, but writes a copy of no table again. A page of more than 5000 places keeps
// none, told over.
func TestPlacesKept(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := floeDrawing(t)
	want := "[#/title #/sections/0/parts/0/text]"
	check := func(step string) {
		t.Helper()
		if got, over := placesOf(t, s, root, "a"); strings.Join(got, " ") != strings.Trim(want, "[]") || over {
			t.Errorf("%s: places %v, over %v, want %s", step, got, over, want)
		}
	}
	publish(t, s, dw, "a.yaml", report(""), nil, store.Options{})
	check("published")
	copied := copyOf(t, s, root, "a")
	if err := s.PickTheme(t.Context(), dw, "a", "ink"); err != nil {
		t.Fatal(told(err, root))
	}
	if copyOf(t, s, root, "a") == copied {
		t.Fatal("picking a theme wrote no new copy")
	}
	check("theme picked")
	copied = copyOf(t, s, root, "a")
	if _, err := s.Rebuild(t.Context(), dw); err != nil {
		t.Fatal(told(err, root))
	}
	if copyOf(t, s, root, "a") != copied {
		t.Fatal("a rebuild of the same page wrote a new copy")
	}
	check("rebuilt, the same")
	// A copy kept before tables were gets one from a rebuild, though its page is the same.
	if err := os.Remove(filepath.Join(copyOf(t, s, root, "a"), "items.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Rebuild(t.Context(), dw); err != nil {
		t.Fatal(told(err, root))
	}
	check("rebuilt, with no table")

	var b strings.Builder
	b.WriteString("lang: en\ntemplate: report\ntitle: T\nsections:\n  - parts:\n")
	for range 5001 {
		b.WriteString("      - text: x\n")
	}
	publish(t, s, dw, "b.yaml", b.String(), nil, store.Options{})
	if got, over := placesOf(t, s, root, "b"); len(got) != 0 || !over {
		t.Errorf("5001 places: %d kept, over %v", len(got), over)
	}
	if page, err := s.Answers("b"); err != nil || page.Commentable != ask.CommentLarge {
		t.Errorf("5001 places: commentable %q, %v", page.Commentable, err)
	}
}
