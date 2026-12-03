package icons

import (
	"cmp"
	"errors"
	"slices"

	"floe/internal/usererr"
)

// SetKept is an icon set as a store holds it, Title what it is called (its name when it has no other): its version and
// how many icons it has, or Err, why they cannot be read: Absent, not fetched, told with how to fetch it, or an index
// that is broken.
type SetKept struct {
	Set     string
	Title   string
	Builtin bool
	Version string
	Count   int
	Absent  bool
	Err     error
}

// Kept returns every set floe knows as s holds it: those built in, which anyone has, first, then the others in the
// order of Sets.
func (s *Store) Kept() []SetKept {
	out := make([]SetKept, 0, len(kits))
	for _, k := range slices.SortedStableFunc(slices.Values(kits), compareBuiltin) {
		got := SetKept{
			Set: k.name, Title: cmp.Or(k.title, k.name), Builtin: k.builtin, Version: "", Count: 0, Absent: false, Err: nil,
		}
		switch idx, err := s.readIndex(k); {
		case err != nil:
			got.Err = err
		case idx == nil:
			got.Absent, got.Err = true, s.notFetched(k)
		default:
			got.Version, got.Count = idx.Version, len(idx.Icons)
		}
		out = append(out, got)
	}
	return out
}

// compareBuiltin puts a set built in before one fetched.
func compareBuiltin(a, b *kit) int {
	switch {
	case a.builtin == b.builtin:
		return 0
	case a.builtin:
		return -1
	default:
		return 1
	}
}

// NoMatch reports whether err is Search's telling that no icon of the set has a name holding the words: no mistake of
// the set, which a screen tells as a search that found nothing.
func NoMatch(err error) bool {
	e, ok := errors.AsType[*usererr.Error](err)
	return ok && (e.Key == "icons_no_match" || e.Key == "icons_no_match_category")
}
