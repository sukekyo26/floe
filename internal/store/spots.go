package store

import (
	"encoding/json/jsontext"
	"errors"
	"io"
	"io/fs"
	"path/filepath"

	"floe/internal/ask"
	"floe/internal/files"
	"floe/internal/usererr"
)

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

// spotsFile is items.json, in a copy: the places of its page, or over alone, for a page of more than maxSpots. Over
// goes first, so that the first key tells the two apart (tableOf).
type spotsFile struct {
	Over  bool       `json:"over,omitzero"`
	Spots []ask.Spot `json:"spots,omitzero"`
}

// spotsOf is the items.json of the places spots.
func spotsOf(spots []ask.Spot) spotsFile {
	if len(spots) > maxSpots {
		return spotsFile{Over: true, Spots: nil}
	}
	return spotsFile{Over: false, Spots: spots}
}

// tableOf reads the table of places of the copy dir: its places by pointer (nil but for CommentYes, and with whole
// false), and what it says of comments: CommentYes, CommentLarge, or CommentRedraw for no table, or one that does not
// read as one, which a publish, a rebuild or a theme picked writes again (floe makes it from the page drawn). With
// whole false it reads no further than its first key.
// LIMIT: with whole false, a table cut short after its first key reads as one, which a comment on it then reads as
// none. Read it whole if that comes to mislead.
func tableOf(dir string, whole bool) (map[string]ask.Spot, string, error) {
	file := filepath.Join(dir, spotsName)
	f, _, err := files.Open(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ask.CommentRedraw, nil
	}
	if err != nil {
		return nil, "", usererr.CannotRead(file, err) //nolint:wrapcheck // the system's words, at the file
	}
	defer f.Close() //nolint:errcheck // only read from
	if !whole {
		dec := jsontext.NewDecoder(f)
		if open, unread := dec.ReadToken(); unread != nil || open.Kind() != '{' {
			return nil, ask.CommentRedraw, nil
		}
		switch name, unread := dec.ReadToken(); {
		case unread != nil:
			return nil, ask.CommentRedraw, nil
		case name.String() == "over":
			return nil, ask.CommentLarge, nil
		case name.String() == "spots":
			return nil, ask.CommentYes, nil
		}
		return nil, ask.CommentRedraw, nil
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return nil, "", usererr.CannotRead(file, err) //nolint:wrapcheck // as above
	}
	var got spotsFile
	if readStrict(b, &got) != nil || !got.Over && got.Spots == nil {
		return nil, ask.CommentRedraw, nil
	}
	if got.Over {
		return nil, ask.CommentLarge, nil
	}
	places := make(map[string]ask.Spot, len(got.Spots))
	for _, spot := range got.Spots {
		places[spot.Pointer] = spot
	}
	return places, ask.CommentYes, nil
}
