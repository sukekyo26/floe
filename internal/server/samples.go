package server

import (
	"net/http"
	"slices"
	"sync"

	"floe/internal/drawproc"
	"floe/internal/i18n"
	"floe/internal/kit"
	"floe/internal/store"
	"floe/internal/ui"
)

// themeSample answers the sample page, in the language asked for, drawn in the theme named.
func (s *Server) themeSample(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	drawing, gen := s.latestAt()
	if drawing.Err == nil {
		if _, _, themes, _ := drawing.Kit.Names(); !slices.Contains(themes, name) {
			notFound(w)
			return
		}
	}
	lang := asked(r)
	s.serveSample(w, r, drawing, gen, sampleKey{kind: "themes", name: name, lang: lang, theme: ""},
		func() (drawproc.Job, error) {
			file, src := ui.Sample(lang)
			return drawproc.Job{
				File: file, Source: src, Theme: name, Default: "", Untitled: "", CutOff: false, ImagesRoot: "",
				Sent: nil, ImagesDir: "", Spots: false,
			}, nil
		})
}

// templateSample answers the example of the template named in the language asked for (serveExample).
func (s *Server) templateSample(w http.ResponseWriter, r *http.Request) {
	drawing, gen := s.latestAt()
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
	s.serveExample(w, r, drawing, gen, "templates", example, t.Name(), t.Images)
}

// partSample answers the example of the part named, as templateSample a template's: not found for a part without one.
func (s *Server) partSample(w http.ResponseWriter, r *http.Request) {
	drawing, gen := s.latestAt()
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
	s.serveExample(w, r, drawing, gen, "parts", example, p.Name(), p.Images)
}

// asked is the language a request asks for, as the theme's sample reads it: English for one floe has none in.
func asked(r *http.Request) i18n.Lang {
	return i18n.FromAcceptLanguage(r.Header.Get("Accept-Language"))
}

// serveExample answers example, of the template or part named, drawn as a page in the theme of new pages, with the
// images of its assets/.
func (s *Server) serveExample(
	w http.ResponseWriter, r *http.Request, drawing store.Drawing, gen int, kind string, example kit.Example,
	name string, images func() (map[string][]byte, error),
) {
	// A settings.json that cannot be read draws in floe's default, as the settings tell why.
	set, _ := s.cfg.Store.ReadSettings() //nolint:errcheck // told by the settings
	key := sampleKey{kind: kind, name: name, lang: example.Lang, theme: set.Theme}
	s.serveSample(w, r, drawing, gen, key, func() (drawproc.Job, error) {
		sent, err := images()
		if err != nil {
			return drawproc.Job{}, err //nolint:exhaustruct // none
		}
		return drawproc.Job{
			File: example.File, Source: example.Source, Theme: "", Default: set.Theme, Untitled: name,
			CutOff: false, ImagesRoot: "", Sent: sent, ImagesDir: "", Spots: false,
		}, nil
	})
}

// serveSample answers the sample of key, drawn with drawing of generation gen by the job job makes, the one its route
// checked the name with, headed as a page the server draws (servePage), in the sandbox. A sample drawn is kept in
// s.samples and answered from there until the drawing is read again; one that fails is not kept.
// LIMIT: two requests of one key at once both draw it (two tabs opening the help together); keep one of them waiting
// on the other if that comes to cost.
func (s *Server) serveSample(
	w http.ResponseWriter, r *http.Request, drawing store.Drawing, gen int, key sampleKey,
	job func() (drawproc.Job, error),
) {
	if drawing.Err != nil {
		refuse(w, r, drawing.Err)
		return
	}
	page, ok := s.samples.get(gen, key)
	if !ok {
		j, err := job()
		if err != nil {
			refuse(w, r, err)
			return
		}
		drew := drawproc.Draw(r.Context(), drawing.Draw, j)
		if drew.Err != nil {
			refuse(w, r, drew.Err)
			return
		}
		page = drew.Page
		s.samples.put(gen, key, page)
	}
	pageHeaders(w, r, true)
	sendBytes(w, http.StatusOK, htmlType, page)
}

// sampleKey is what a sample is drawn of, besides the drawing's generation: the kind (templates, parts, themes) and
// name, the language, and for a template's or part's the theme of new pages it is drawn in.
type sampleKey struct {
	kind, name string
	lang       i18n.Lang
	theme      string
}

// samplesLimit is how many bytes of pages samples keeps.
// LIMIT: past it every page is let go at once, not the least used first: floe's own samples are about 5 MB in two
// languages and one theme. Let the least used go first if one's own come to be many.
const samplesLimit = 32 << 20

// samples are the pages of samples drawn, of one generation of the drawing: those of an older one are let go when one
// of a newer is kept, and one of an older is never kept over them. They are in memory alone, gone with the server.
type samples struct {
	mu    sync.Mutex
	gen   int
	size  int
	limit int
	pages map[sampleKey][]byte
}

func newSamples() samples {
	return samples{mu: sync.Mutex{}, gen: 0, size: 0, limit: samplesLimit, pages: map[sampleKey][]byte{}}
}

// get is the page of key drawn with generation gen, if kept.
func (c *samples) get(gen int, key sampleKey) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if gen != c.gen {
		return nil, false
	}
	page, ok := c.pages[key]
	return page, ok
}

// put keeps page, of key drawn with generation gen: not when it is of an older generation than those kept, which a
// read of the drawing during its draw makes, nor when it alone is past the limit.
func (c *samples) put(gen int, key sampleKey, page []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if gen < c.gen || len(page) > c.limit {
		return
	}
	if gen > c.gen || c.size-len(c.pages[key])+len(page) > c.limit {
		c.gen, c.size, c.pages = gen, 0, map[sampleKey][]byte{}
	}
	c.size += len(page) - len(c.pages[key])
	c.pages[key] = page
}
