package icons

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"encoding/xml"
	"regexp"
)

// brand is where a set's package keeps its logos' colours: a data file of objects, each a logo's title, its slug when
// the title does not make it, and its colour as 6 hexadecimal digits (Simple Icons' data/simple-icons.json).
type brand struct {
	data   *regexp.Regexp           // the data file's path in the zip
	name   string                   // the data file as messages name it
	since  string                   // the first release that has it
	fileOf func(path string) string // a logo's file name in the zip, as the data's slugs write it
}

// logo is what ties a logo kept to its object of the data: its file name in the zip, and the title its SVG holds.
type logo struct {
	file, title string
}

var hexRe = regexp.MustCompile(`^[0-9A-Fa-f]{6}$`)

// isColour reports whether c is a colour floe puts in a page: 6 hexadecimal digits, which a page's style reads after a
// #. Both the fetch and the reading of an index ask it.
func isColour(c string) bool {
	return hexRe.MatchString(c)
}

// svgTitle is the text of the <title> of the SVG b, "" for none or for b that encoding/xml cannot read.
func svgTitle(b []byte) string {
	var svg struct {
		Title string `xml:"title"`
	}
	if xml.Unmarshal(b, &svg) != nil {
		return ""
	}
	return svg.Title
}

// colours ties each logo, by its icon's name, to its colour in data: an object with a slug to the logo of that file
// name, the others to the logo whose title is theirs, each where one object and one logo meet. data that is no JSON
// array is encoding/json/v2's mistake.
// LIMIT: Simple Icons makes a slug from a title by its own function (titleToSlug), which floe does not copy. So a
// logo has no colour when its SVG and its object give its title otherwise, when two objects share its slug or its
// title, or two logos the title, when its SVG has no title, or when its object is of another shape or its colour no 6
// hexadecimal digits. None of 16.39.0 is; the fetch tells how many there are (Fetched.NoColour), as refusing would stop
// every fetch of the newest.
func colours(data []byte, logos map[string]logo) (map[string]string, error) {
	var items []jsontext.Value
	if err := jsonv2.Unmarshal(data, &items); err != nil {
		return nil, err //nolint:wrapcheck // told in the library's words by the caller
	}
	bySlug := map[string][]string{}
	byTitle := map[string][]string{}
	for _, item := range items {
		var o map[string]jsontext.Value
		if jsonv2.Unmarshal(item, &o) != nil {
			continue
		}
		hex, _ := text(o["hex"])
		if v, ok := o["slug"]; ok {
			if slug, ok := text(v); ok {
				bySlug[slug] = append(bySlug[slug], hex)
			}
			continue
		}
		if title, ok := text(o["title"]); ok && title != "" {
			byTitle[title] = append(byTitle[title], hex)
		}
	}
	got := map[string]string{}
	// The logos a slug does not name, by their titles.
	titled := map[string][]string{}
	for name, l := range logos {
		if hexes, ok := bySlug[l.file]; ok {
			tie(got, name, hexes)
		} else if l.title != "" {
			titled[l.title] = append(titled[l.title], name)
		}
	}
	for title, names := range titled {
		if len(names) == 1 {
			tie(got, names[0], byTitle[title])
		}
	}
	return got, nil
}

// tie gives the logo name the colour of hexes when they are one, of 6 hexadecimal digits.
func tie(got map[string]string, name string, hexes []string) {
	if len(hexes) == 1 && isColour(hexes[0]) {
		got[name] = hexes[0]
	}
}

// text is the string v holds; false for a value of another kind or none.
func text(v jsontext.Value) (string, bool) {
	var s string
	if v.Kind() != '"' || jsonv2.Unmarshal(v, &s) != nil {
		return "", false
	}
	return s, true
}
