package server

import (
	"net/http"
	"slices"

	"floe/internal/drawproc"
	"floe/internal/i18n"
	"floe/internal/kit"
	"floe/internal/store"
	"floe/internal/ui"
)

// themeSample answers the sample page, in the language asked for, drawn in the theme named.
func (s *Server) themeSample(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	drawing := s.latest()
	if drawing.Err == nil {
		if _, _, themes, _ := drawing.Kit.Names(); !slices.Contains(themes, name) {
			notFound(w)
			return
		}
	}
	file, src := ui.Sample(asked(r))
	serveSample(w, r, drawing, drawproc.Job{
		File: file, Source: src, Theme: name, Default: "", Untitled: "", CutOff: false, ImagesRoot: "", Sent: nil,
		ImagesDir: "",
	})
}

// templateSample answers the example of the template named in the language asked for (serveExample).
func (s *Server) templateSample(w http.ResponseWriter, r *http.Request) {
	drawing := s.latest()
	if drawing.Err != nil {
		refuse(w, r, drawing.Err)
		return
	}
	t, ok, err := drawing.Kit.Template(r.PathValue("name"))
	if err != nil {
		refuse(w, r, err)
		return
	}
	if !ok {
		notFound(w)
		return
	}
	example, has := t.ExampleIn(asked(r))
	if !has {
		notFound(w)
		return
	}
	s.serveExample(w, r, drawing, example, t.Name(), t.Images)
}

// partSample answers the example of the part named, as templateSample a template's: not found for a part without one.
func (s *Server) partSample(w http.ResponseWriter, r *http.Request) {
	drawing := s.latest()
	if drawing.Err != nil {
		refuse(w, r, drawing.Err)
		return
	}
	p, ok := drawing.Kit.Part(r.PathValue("name"))
	if !ok {
		notFound(w)
		return
	}
	example, has := p.ExampleIn(asked(r))
	if !has {
		notFound(w)
		return
	}
	s.serveExample(w, r, drawing, example, p.Name(), p.Images)
}

// asked is the language a request asks for, as the theme's sample reads it: English for one floe has none in.
func asked(r *http.Request) i18n.Lang {
	return i18n.FromAcceptLanguage(r.Header.Get("Accept-Language"))
}

// serveExample answers example, of the template or part named, drawn as a page in the theme of new pages, with the
// images of its assets/.
func (s *Server) serveExample(
	w http.ResponseWriter, r *http.Request, drawing store.Drawing, example kit.Example, name string,
	images func() (map[string][]byte, error),
) {
	sent, err := images()
	if err != nil {
		refuse(w, r, err)
		return
	}
	// A settings.json that cannot be read draws in floe's default, as the settings tell why.
	set, _ := s.cfg.Store.ReadSettings() //nolint:errcheck // told by the settings
	serveSample(w, r, drawing, drawproc.Job{
		File: example.File, Source: example.Source, Theme: "", Default: set.Theme, Untitled: name, CutOff: false,
		ImagesRoot: "", Sent: sent, ImagesDir: "",
	})
}

// serveSample answers job drawn with drawing, the one its route checked the name with, headed as a page the server
// draws (servePage), in the sandbox.
// LIMIT: drawn each time it is asked for: about 0.12 s a sample, nearly all of it the start of floe __draw, two at
// once; keep them by name for the drawing they were drawn with if opening the settings or the help comes to be slow.
func serveSample(w http.ResponseWriter, r *http.Request, drawing store.Drawing, job drawproc.Job) {
	if drawing.Err != nil {
		refuse(w, r, drawing.Err)
		return
	}
	drew := drawproc.Draw(r.Context(), drawing.Draw, job)
	if drew.Err != nil {
		refuse(w, r, drew.Err)
		return
	}
	pageHeaders(w, r, true)
	sendBytes(w, http.StatusOK, htmlType, drew.Page)
}
