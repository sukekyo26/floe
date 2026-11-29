package server

import (
	"net/http"
	"strconv"

	"floe/internal/i18n"
	"floe/internal/kit"
	"floe/internal/usererr"
)

// Help is what the management page's help lists of the drawing of now: the templates, parts and themes, as floe
// template list, floe part list and floe theme list list them, the icon sets, and the directories of one's own, or the
// mistakes that keep one's own from being read, as refuse words them.
type Help struct {
	Templates []KitEntry      `json:"templates"`
	Parts     []KitEntry      `json:"parts"`
	Themes    []KitEntry      `json:"themes"`
	Icons     []HelpIcons     `json:"icons"`
	Dirs      HelpDirs        `json:"dirs"`
	Drawing   *usererr.Report `json:"drawing,omitzero"`
	Samples   Samples         `json:"samples"`
}

// Samples is what the samples are drawn of, for the help and the theme choice to draw them again only when it changes:
// the drawing read (this server's start and the generation of its read, which a change to one's own or the icon sets
// moves), and the theme of new pages a template's or part's is drawn in.
type Samples struct {
	Drawing string `json:"drawing"`
	Theme   string `json:"theme"`
}

// samplesOf is the Samples of the drawing of gen, a template's or part's drawn in theme (settings.json's, "" when it
// cannot be read: the samples are then drawn in floe's default).
func (s *Server) samplesOf(gen int, theme string) Samples {
	return Samples{Drawing: s.id + "." + strconv.Itoa(gen), Theme: theme}
}

// HelpDirs are the directories of the templates, parts and themes of one's own.
type HelpDirs struct {
	Templates string `json:"templates"`
	Parts     string `json:"parts"`
	Themes    string `json:"themes"`
}

// help answers Help: floe's own described in the reader's language (help_template_, help_part_, theme_about_), one's
// own as its schema or theme.yaml has it.
func (s *Server) help(w http.ResponseWriter, r *http.Request) {
	c := catalog(r)
	out := Help{
		Templates: []KitEntry{}, Parts: []KitEntry{}, Themes: []KitEntry{}, Icons: []HelpIcons{},
		Dirs:    HelpDirs{Templates: s.cfg.Templates, Parts: s.cfg.Parts, Themes: s.cfg.Themes},
		Drawing: nil, Samples: Samples{Drawing: "", Theme: ""},
	}
	s.look()
	drawing, gen := s.now()
	set, _ := s.cfg.Store.ReadSettings() //nolint:errcheck // told by the settings
	out.Samples = s.samplesOf(gen, set.Theme)
	if drawing.Err != nil {
		report := usererr.Tell(c, drawing.Err)
		out.Drawing = &report
		sendJSON(w, http.StatusOK, out)
		return
	}
	parts, err := drawing.Kit.SectionParts()
	if err != nil {
		refuse(w, r, err)
		return
	}
	out.Templates = described(drawing.Kit.Templates(), c, "help_template_")
	out.Parts = described(parts, c, "help_part_")
	lang := asked(r)
	for i, e := range out.Parts {
		if p, ok := drawing.Kit.Part(e.Name); ok {
			_, out.Parts[i].Sample = p.ExampleIn(lang)
		}
	}
	out.Themes = described(drawing.Kit.Themes(), c, "theme_about_")
	out.Icons = iconSets(drawing.Icons, c)
	sendJSON(w, http.StatusOK, out)
}

// described lists entries by name, About of floe's own the message prefix+name of c.
func described(entries []kit.Entry, c *i18n.Catalog, prefix string) []KitEntry {
	out := make([]KitEntry, 0, len(entries))
	for _, e := range entries {
		about := e.About
		if e.Dir == "" {
			about = c.Msg(prefix + e.Name)
		}
		out = append(out, KitEntry{Name: e.Name, About: about, Dir: e.Dir, Sample: false})
	}
	return out
}
