package draw

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"maps"
	"slices"
	"strings"

	"golang.org/x/net/html"

	"floe/internal/ask"
	"floe/internal/doc"
	"floe/internal/schema"
)

// spotAt is the attribute that names, on an item's box, where its value is in the data file: a JSON pointer.
const spotAt = "data-floe-at"

// headMax is how many characters of an item's first text name its place (ask.Spot's Head).
const headMax = 40

// boxMarks are the attributes of floe's boxes an item's output may start with: a part's, a part's Markdown and a
// template's Markdown (kit.MarkdownFlow, kit.Markdown).
var boxMarks = []string{"data-floe-part", "data-floe-text", "data-floe-markdown"}

// spotted returns drawn, the output of the item it of d, with the item's pointer put on the box it starts with (a
// start tag with one of boxMarks and no spotAt), the item kept in s as a place of the page; drawn as it is for
// output of no such box, or when s keeps no places. An item drawn inside another at its own path (the Markdown of
// a part text) puts it there first, and the other finds it put.
// LIMIT: data-floe-at goes on the box an item's output starts with alone: a part of no box (script, one's own
// part.html without data-floe-part) gets none, and is commented on as the part around it; a template's own field
// that is no item (a title, a list of texts) has no place at all. Mark them if readers come to need them.
func (s *items) spotted(d *doc.Data, it schema.Item, drawn template.HTML) template.HTML {
	if s.spots == nil {
		return drawn
	}
	z := html.NewTokenizer(strings.NewReader(string(drawn)))
	if z.Next() != html.StartTagToken {
		return drawn
	}
	raw := len(z.Raw())
	tag := z.Token()
	box := false
	for _, a := range tag.Attr {
		if a.Key == spotAt {
			return drawn
		}
		box = box || slices.Contains(boxMarks, a.Key)
	}
	if !box {
		return drawn
	}
	spot, ok := spotOf(d, it)
	if !ok {
		return drawn
	}
	s.spots[spot.Pointer] = spot
	tag.Attr = append(tag.Attr, html.Attribute{Namespace: "", Key: spotAt, Val: spot.Pointer})
	return template.HTML(tag.String() + string(drawn[raw:])) //nolint:gosec // G203: drawn, a start tag written again
}

// spotOf is the place of the item it of d: its pointer, the mark of its value, its line and its head; false for a
// value encoding/json refuses.
// LIMIT: a value encoding/json refuses (a float of .inf or .nan) gets no place. Mark it some other way if one comes
// to be commented on.
// LIMIT: -0 and 0 get other marks (encoding/json writes -0): a comment on one is told stale when the value is written
// as the other. Write them alike if readers come to meet it.
func spotOf(d *doc.Data, it schema.Item) (ask.Spot, bool) {
	b, err := json.Marshal(it.Value)
	if err != nil {
		return ask.Spot{Pointer: "", Mark: "", Line: 0, Head: ""}, false
	}
	sum := sha256.Sum256(b)
	return ask.Spot{
		Pointer: schema.Pointer(it.At), Mark: hex.EncodeToString(sum[:]), Line: d.PosOf(it.At).Line,
		Head: head(firstText(it.Value)),
	}, true
}

// firstText is the first text of v, depth first, the keys of a map in their order; "" for none.
func firstText(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case []any:
		for _, item := range v {
			if t := firstText(item); t != "" {
				return t
			}
		}
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(v)) {
			if t := firstText(v[k]); t != "" {
				return t
			}
		}
	}
	return ""
}

// head is text on one line, its white space each one space, cut at headMax characters, … marking the cut.
func head(text string) string {
	r := []rune(strings.Join(strings.Fields(text), " "))
	if len(r) <= headMax {
		return string(r)
	}
	return string(r[:headMax]) + "…"
}

// spotsIn returns the places of the page tree that s kept, in the order of the page, each once: those whose pointer
// an element's spotAt holds, none (not nil) for none; nil when s keeps no places. An item part.html did not draw, and
// a pointer the page's author wrote, are none.
func (s *items) spotsIn(tree *html.Node) []ask.Spot {
	if s.spots == nil {
		return nil
	}
	seen := map[string]bool{}
	found := []ask.Spot{}
	for n := range tree.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		for _, a := range n.Attr {
			if spot, ok := s.spots[a.Val]; ok && a.Key == spotAt && a.Namespace == "" && !seen[a.Val] {
				seen[a.Val] = true
				found = append(found, spot)
			}
		}
	}
	return found
}
