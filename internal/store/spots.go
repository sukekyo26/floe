package store

import "floe/internal/ask"

// copied is what the copy of a stored page holds: the data file, the page drawn from it, the images it read, by the
// path it names them by, and the places of the page a reader may comment on (nil for a drawing that asked for none).
type copied struct {
	src, page []byte
	images    map[string][]byte
	spots     []ask.Spot
}

// maxSpots is how many places a page keeps for comments at most: about ten times the most a page of the store had
// (528, in 2026-12), so that a table that floe answers reads each second stays near a megabyte.
// LIMIT: a page of more places takes no comment. Raise it, or keep the table where a part of it is read, if real
// pages come near it.
const maxSpots = 5000

// spotsFile is items.json, in a copy: the places of its page, or none and over, for a page of more than maxSpots.
type spotsFile struct {
	Spots []ask.Spot `json:"spots"`
	Over  bool       `json:"over,omitzero"`
}

// spotsOf is the items.json of the places spots.
func spotsOf(spots []ask.Spot) spotsFile {
	if len(spots) > maxSpots {
		return spotsFile{Spots: []ask.Spot{}, Over: true}
	}
	return spotsFile{Spots: spots, Over: false}
}
