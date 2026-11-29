package icons

import (
	"errors"

	"floe/internal/usererr"
)

// SetKept is an icon set as a store holds it: its version and how many icons it has, or Err, why they cannot be read
// (a set not fetched, told with how to fetch it, or an index that is broken).
type SetKept struct {
	Set     string
	Builtin bool
	Version string
	Count   int
	Err     error
}

// Kept returns every set floe knows, in the order of Sets, as s holds it.
func (s *Store) Kept() []SetKept {
	out := make([]SetKept, 0, len(kits))
	for _, k := range kits {
		got := SetKept{Set: k.name, Builtin: k.builtin, Version: "", Count: 0, Err: nil}
		if idx, err := s.loadIndex(k); err != nil {
			got.Err = err
		} else {
			got.Version, got.Count = idx.Version, len(idx.Icons)
		}
		out = append(out, got)
	}
	return out
}

// NoMatch reports whether err is Search's telling that no icon of the set has a name holding the words: no mistake of
// the set, which a screen tells as a search that found nothing.
func NoMatch(err error) bool {
	e, ok := errors.AsType[*usererr.Error](err)
	return ok && (e.Key == "icons_no_match" || e.Key == "icons_no_match_category")
}
