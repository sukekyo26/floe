package server_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"floe/internal/drawhere"
	"floe/internal/drawproc"
	"floe/internal/files"
	"floe/internal/icons"
	"floe/internal/kit"
	"floe/internal/server"
	"floe/internal/store"
)

// counted is a Drawer that counts the drawings it starts.
type counted struct {
	d drawproc.Drawer
	n *atomic.Int32
}

func (c counted) Start(ctx context.Context) drawproc.Session {
	c.n.Add(1)
	return c.d.Start(ctx)
}

// keptEnv is a server of a template note and a theme calm of one's own, on disk so that a change to them is seen, and
// the count of drawings it made.
func keptEnv(t *testing.T) (env, string, *atomic.Int32) {
	t.Helper()
	dir := t.TempDir()
	tpl, themes := filepath.Join(dir, "tpl"), filepath.Join(dir, "themes")
	writeFiles(t, tpl, map[string]string{
		"note/page.html": "<!doctype html>\n<html lang=\"{{.Lang}}\"><head><title>{{.Title}}</title></head>" +
			"<body>{{.Data.text}}<img src=\"{{.Data.pic}}\"></body></html>\n",
		"note/schema.json": `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object",` +
			` "properties": {"text": {"type": "string"}, "pic": {"type": "string", "format": "image"}}}`,
		"note/example.yaml":    "lang: en\ntemplate: note\ntext: 'first'\npic: assets/p.svg\n",
		"note/example.ja.yaml": "lang: ja\ntemplate: note\ntext: 'いち'\npic: assets/p.svg\n",
		"note/assets/p.svg":    `<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>`,
	})
	writeFiles(t, themes, map[string]string{"calm/palette.css": ":root { --accent: #111111; }\n"})
	n := &atomic.Int32{}
	drawing := func() (store.Drawing, error) {
		floe, err := kit.Floe()
		if err != nil {
			return store.Drawing{}, err //nolint:exhaustruct // none
		}
		none := kit.Dir{FS: nil, Name: ""}
		k, err := kit.Load(floe, kit.Sources{
			Parts: none, Themes: kit.Dir{FS: files.DirFS(themes), Name: themes},
			Templates: kit.Dir{FS: files.DirFS(tpl), Name: tpl},
		})
		if err != nil {
			return store.Drawing{}, err //nolint:exhaustruct // none
		}
		kept := icons.New(filepath.Join(dir, "icons"), false, "")
		return store.Drawing{Kit: k, Icons: kept, Draw: counted{d: drawhere.Here(k, kept), n: n}, Err: nil}, nil
	}
	srv := server.New(server.Config{
		Store: store.New(filepath.Join(dir, "store")), Port: port, Build: "test", Drawing: drawing, Templates: tpl,
		Parts: "", Themes: themes, Icons: "", Home: t.TempDir(),
	})
	return env{srv: srv, h: srv.Handler(), root: "", home: "", tpl: tpl}, dir, n
}

// A sample drawn is kept: asked again it is not drawn, until what draws it changes — one's own files, the theme of
// new pages for a template's or part's (and back again, the one kept answers), the language; a sample that fails is
// not kept, and is drawn once mended.
func TestSamplesKept(t *testing.T) {
	t.Parallel()

	e, dir, n := keptEnv(t)
	ask := func(path, lang, body string) {
		t.Helper()
		want(t, e.do(t, http.MethodGet, path, "", "Accept-Language", lang), http.StatusOK, body)
	}
	drew := func(what string, want int32) {
		t.Helper()
		if got := n.Swap(0); got != want {
			t.Errorf("%s: drew %d times, want %d", what, got, want)
		}
	}
	theme := func(name string) {
		t.Helper()
		want(t, e.write(t, http.MethodPut, "/api/settings", store.SettingsEdit{Theme: &name, TaskMode: nil}), http.StatusOK, "")
	}

	theme("default")
	ask("/api/templates/note/sample", "en", "first")
	ask("/api/templates/note/sample", "en", "first")
	drew("a template's asked twice", 1)
	ask("/api/themes/calm/sample", "en", "#111111")
	ask("/api/themes/calm/sample", "en", "#111111")
	ask("/api/themes/calm/sample", "ja", `lang="ja"`)
	drew("a theme's asked twice in English, once in Japanese", 2)

	// The theme of new pages draws templates and parts again, not themes; back again, the one kept answers
	theme("calm")
	ask("/api/templates/note/sample", "en", "#111111")
	ask("/api/themes/calm/sample", "en", "#111111")
	drew("the theme of new pages changed", 1)
	theme("default")
	ask("/api/templates/note/sample", "en", "first")
	drew("the theme of new pages back", 0)

	// One's own changed: the first answer after is drawn of it, the theme of new pages' CSS too
	theme("calm")
	writeFiles(t, filepath.Join(dir, "tpl"), map[string]string{"note/example.yaml": "lang: en\ntemplate: note\ntext: 'second one'\npic: assets/p.svg\n"})
	ask("/api/templates/note/sample", "en", "second one")
	drew("a template's example changed", 1)
	// Its Japanese example, and an image of its assets/ put in place under the same name
	ask("/api/templates/note/sample", "ja", "いち")
	writeFiles(t, filepath.Join(dir, "tpl"), map[string]string{"note/example.ja.yaml": "lang: ja\ntemplate: note\ntext: 'にばんめ'\npic: assets/p.svg\n"})
	ask("/api/templates/note/sample", "ja", "にばんめ")
	drew("a template's Japanese example changed", 2)
	before := e.do(t, http.MethodGet, "/api/templates/note/sample", "").Body.String()
	drew("the English one, not drawn since the Japanese one changed", 1)
	writeFiles(t, filepath.Join(dir, "tpl"), map[string]string{"note/assets/p.svg": `<svg xmlns="http://www.w3.org/2000/svg" width="22" height="22"/>`})
	if after := e.do(t, http.MethodGet, "/api/templates/note/sample", "").Body.String(); after == before {
		t.Error("an image of the template's assets/ put in place: the sample kept the one before")
	}
	drew("an image of its assets/ changed", 1)
	writeFiles(t, filepath.Join(dir, "themes"), map[string]string{"calm/palette.css": ":root { --accent: #222222; }\n/* now */\n"})
	ask("/api/templates/note/sample", "en", "#222222")
	ask("/api/themes/calm/sample", "en", "#222222")
	drew("the theme of new pages' CSS changed", 2)

	// A sample that fails is not kept: asked again it is drawn again, and once mended it answers
	page := filepath.Join(dir, "tpl", "note", "page.html")
	if err := os.WriteFile(page, []byte("<!doctype html>\n<html>{{.Data.text.nope}}</html>\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if w := e.do(t, http.MethodGet, "/api/templates/note/sample", ""); w.Code == http.StatusOK {
			t.Fatalf("a broken template's sample answered %d", w.Code)
		}
	}
	drew("a broken template's asked twice", 2)
	writeFiles(t, filepath.Join(dir, "tpl"), map[string]string{
		"note/page.html": "<!doctype html>\n<html lang=\"{{.Lang}}\"><head><title>{{.Title}}</title></head>" +
			"<body>mended {{.Data.text}}</body></html>\n",
	})
	ask("/api/templates/note/sample", "en", "mended second one")
	if strings.Contains(e.do(t, http.MethodGet, "/api/templates/note/sample", "").Body.String(), "nope") {
		t.Error("the broken one was kept")
	}
	drew("mended, asked twice", 1)
}
