package icons_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"floe/internal/icons"
)

// Kept tells every set floe knows, the built-in first, then in the order of Sets: lucide built in with as many icons as its index holds, a set
// not fetched (absent) and a set whose index is broken each with why; and NoMatch tells a search that found nothing from the
// mistakes of a set.
func TestKept(t *testing.T) {
	t.Parallel()

	b, err := os.ReadFile(filepath.Join("lucide", "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	var index struct {
		Version string         `json:"version"`
		Icons   map[string]any `json:"icons"`
	}
	if err = json.Unmarshal(b, &index); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err = os.MkdirAll(filepath.Join(root, "gcp"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(root, "gcp", "index.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := icons.New(root, false, "")
	kept := s.Kept()
	sets := make([]string, 0, len(kept))
	for _, k := range kept {
		sets = append(sets, k.Set)
		switch k.Set {
		case "lucide":
			if !k.Builtin || k.Count != len(index.Icons) || k.Version != index.Version || k.Err != nil {
				t.Errorf("lucide: %+v, its index %d icons of %s", k, len(index.Icons), index.Version)
			}
		case "aws", "gcp", "azure", "simple-icons":
			// gcp's index is broken, the others are not fetched
			if k.Builtin || k.Count != 0 || k.Err == nil || k.Absent == (k.Set == "gcp") || k.Title == "" || k.Title == k.Set {
				t.Errorf("%s: %+v", k.Set, k)
			}
		}
	}
	if want := []string{"lucide", "aws", "gcp", "azure", "simple-icons"}; !slices.Equal(sets, want) {
		t.Errorf("sets %v, want %v", sets, want)
	}

	_, none := s.Search("lucide", []string{"zzqqxx"})
	_, notFetched := s.Search("aws", []string{"lambda"})
	if !icons.NoMatch(none) || icons.NoMatch(notFetched) || icons.NoMatch(errors.New("other")) || icons.NoMatch(nil) {
		t.Errorf("NoMatch of none found %v, not fetched %v", none, notFetched)
	}
}
