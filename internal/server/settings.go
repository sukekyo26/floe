package server

import (
	"net/http"
	"strings"

	"floe/internal/store"
	"floe/internal/usererr"
)

// KitEntry is a template, part or theme of the drawing of now, as the management page lists it: About in the reader's
// language for floe's.
type KitEntry struct {
	Name  string `json:"name"`
	About string `json:"about"`
	Dir   string `json:"dir"` // its directory when it is one's own, "" for floe's
	// Sample, of a part, is whether it has an example in the language asked for or English, which
	// GET /api/parts/{name}/sample draws.
	Sample bool `json:"sample,omitzero"`
}

// Themes is what the management page's settings show: the themes, the default theme of settings.json ("" for none
// chosen), its task mode and whether agents wait for answers, and the mistakes that keep the one or the other from
// being read, as refuse words them.
type Themes struct {
	Themes      []KitEntry      `json:"themes"`
	Default     string          `json:"default"`
	TaskMode    bool            `json:"taskMode"`
	WaitAnswers bool            `json:"waitAnswers"`
	Drawing     *usererr.Report `json:"drawing,omitzero"`
	Settings    *usererr.Report `json:"settings,omitzero"`
}

// putSettings writes the keys store.SettingsEdit names to settings.json, the others as they are: the default theme, a
// theme of the drawing of now, the task mode, and whether agents wait for answers. Pages stored already keep the
// default they were stored with: none is drawn again. A body of no key writes nothing, and answers the settings as
// they are.
func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	in := decodeStrict[store.SettingsEdit](w, r, maxBody)
	if in == nil {
		return
	}
	if in.Theme != nil {
		drawing := s.latest()
		err := drawing.Err
		if err == nil {
			err = knownTheme(drawing, *in.Theme)
		}
		if err != nil {
			refuse(w, r, err)
			return
		}
	}
	set, err := s.cfg.Store.SetSettings(*in)
	if err != nil {
		refuse(w, r, err)
		return
	}
	sendJSON(w, http.StatusOK, set)
}

// knownTheme refuses name when it is no theme of drawing, read without a mistake.
func knownTheme(drawing store.Drawing, name string) error {
	if _, ok := drawing.Kit.Theme(name); ok {
		return nil
	}
	_, _, themes, _ := drawing.Kit.Names()
	return usererr.New("tmpl_unknown_theme", name, strings.Join(themes, ", "))
}

// ThemePick is the theme picked for a page, as the management page sends it.
type ThemePick struct {
	Theme string `json:"theme"`
}

// pickTheme picks the theme ThemePick names, a theme of the drawing of now, for the page slug drawn from a data file,
// drawing the page in it (store.PickTheme): refused as drawn, nothing written, when it cannot be, and 409 when the page
// changed meanwhile.
func (s *Server) pickTheme(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !store.ValidSlug(slug) {
		notFound(w)
		return
	}
	in := decodeStrict[ThemePick](w, r, maxBody)
	if in == nil {
		return
	}
	drawing := s.latest()
	err := drawing.Err
	if err == nil {
		err = knownTheme(drawing, in.Theme)
	}
	if err == nil {
		err = s.cfg.Store.PickTheme(r.Context(), drawing, slug, in.Theme)
	}
	if err != nil {
		refuse(w, r, err)
		return
	}
	sendJSON(w, http.StatusOK, ThemePick{Theme: in.Theme})
}

// themes answers Themes. A settings.json that cannot be read still lists the themes, for one to be chosen, which
// writes it whole.
func (s *Server) themes(w http.ResponseWriter, r *http.Request) {
	out := Themes{Themes: []KitEntry{}, Default: "", TaskMode: false, WaitAnswers: false, Drawing: nil, Settings: nil}
	c := catalog(r)
	if set, err := s.cfg.Store.ReadSettings(); err != nil {
		report := usererr.Tell(c, err)
		out.Settings = &report
	} else {
		out.Default, out.TaskMode, out.WaitAnswers = set.Theme, set.TaskMode, set.WaitAnswers
	}
	drawing := s.latest()
	if drawing.Err != nil {
		report := usererr.Tell(c, drawing.Err)
		out.Drawing = &report
		sendJSON(w, http.StatusOK, out)
		return
	}
	out.Themes = described(drawing.Kit.Themes(), c, "theme_about_")
	sendJSON(w, http.StatusOK, out)
}
