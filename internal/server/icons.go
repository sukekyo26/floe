package server

import (
	"encoding/base64"
	"net/http"
	"strings"

	"floe/internal/i18n"
	"floe/internal/icons"
	"floe/internal/usererr"
)

// HelpIcons is an icon set as the help lists it, Title what it is called: built in, or fetched with its version and how
// many icons it has, or Absent, not fetched (the help asks to have an agent fetch it), or Said, why its index cannot be
// read; About in the reader's language.
type HelpIcons struct {
	Set     string `json:"set"`
	Title   string `json:"title"`
	About   string `json:"about"`
	Builtin bool   `json:"builtin"`
	Version string `json:"version"`
	Count   int    `json:"count"`
	Absent  bool   `json:"absent"`
	Said    string `json:"said"`
}

// iconSets lists the sets of store as the help shows them, a set that cannot be read told at its own.
func iconSets(store *icons.Store, c *i18n.Catalog) []HelpIcons {
	kept := store.Kept()
	out := make([]HelpIcons, 0, len(kept))
	for _, k := range kept {
		h := HelpIcons{
			Set: k.Set, Title: k.Title, About: c.Msg("help_icons_" + k.Set), Builtin: k.Builtin, Version: k.Version,
			Count: k.Count, Absent: k.Absent, Said: "",
		}
		if k.Err != nil && !k.Absent {
			h.Said = usererr.Tell(c, k.Err).Render("")
		}
		out = append(out, h)
	}
	return out
}

// IconsFound is what a search of the help finds: the first Icons of Total, or None, why there is none.
type IconsFound struct {
	Total int         `json:"total"`
	Icons []IconFound `json:"icons"`
	None  string      `json:"none,omitzero"`
	// Unread is how many of the first icons could not be read, left out, and UnreadSaid why the first could not
	Unread     int    `json:"unread,omitzero"`
	UnreadSaid string `json:"unreadSaid,omitzero"`
}

// IconFound is an icon found, its SVG as a data URI for an img or a mask, which runs nothing in it, and the colour
// (6 hexadecimal digits, as the index has it) a logo of a set of one colour is painted in.
type IconFound struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	SVG      string `json:"svg"`
	Colour   string `json:"colour,omitzero"`
}

// leftOut says why a search leaves out an icon it found and cannot read, a mistake of the user's (a set's file
// missing or unreadable); false for a failure of floe's, which refuses the search: no file of the set mends it.
func leftOut(c *i18n.Catalog, err error) (string, bool) {
	report := usererr.Tell(c, err)
	return report.Render(""), report.Failure == ""
}

// shownIcons is how many icons a search answers: enough to pick from, a few hundred KB at most.
const shownIcons = 60

// searchIcons answers GET /api/icons?set=&q=: the icons of the set whose names hold the words, as floe icons search
// finds them; none found is no mistake, told in None.
func (s *Server) searchIcons(w http.ResponseWriter, r *http.Request) {
	drawing := s.latest()
	if drawing.Err != nil {
		refuse(w, r, drawing.Err)
		return
	}
	set, q := r.URL.Query().Get("set"), r.URL.Query().Get("q")
	if err := icons.CheckSearch([]string{set, q}); err != nil {
		refuse(w, r, err)
		return
	}
	hits, err := drawing.Icons.Search(set, strings.Fields(q))
	if icons.NoMatch(err) {
		sendJSON(w, http.StatusOK, IconsFound{
			Total: 0, Icons: []IconFound{}, None: usererr.Tell(catalog(r), err).Render(""), Unread: 0, UnreadSaid: "",
		})
		return
	}
	if err != nil {
		refuse(w, r, err)
		return
	}
	out := IconsFound{
		Total: len(hits), Icons: make([]IconFound, 0, min(len(hits), shownIcons)), None: "", Unread: 0, UnreadSaid: "",
	}
	for _, h := range hits[:min(len(hits), shownIcons)] {
		icon, err := drawing.Icons.Lookup(h.Name)
		if err != nil {
			said, mine := leftOut(catalog(r), err)
			if !mine {
				refuse(w, r, err)
				return
			}
			if out.Unread == 0 {
				out.UnreadSaid = said
			}
			out.Unread++
			continue
		}
		// A set of its own colours draws its icons as they are, as a diagram does, whatever its index says.
		if !icons.Mono(h.Name) {
			icon.Colour = ""
		}
		out.Icons = append(out.Icons, IconFound{
			Name: h.Name, Category: h.Category, SVG: "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(icon.SVG),
			Colour: icon.Colour,
		})
	}
	sendJSON(w, http.StatusOK, out)
}
