package server_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"floe/internal/drawhere"
	"floe/internal/i18n"
	"floe/internal/icons"
	"floe/internal/kit"
	"floe/internal/server"
	"floe/internal/store"
	"floe/internal/usererr"
)

// helpOf reads GET /api/help of h in lang.
func helpOf(t *testing.T, e env, lang string) server.Help {
	t.Helper()

	w := e.do(t, http.MethodGet, "/api/help", "", "Accept-Language", lang)
	if w.Code != http.StatusOK {
		t.Fatalf("answered %d %s", w.Code, w.Body)
	}
	var got server.Help
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func names(entries []server.KitEntry) []string {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Name)
	}
	return out
}

func kitNames(entries []kit.Entry) []string {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Name)
	}
	return out
}

// withMine is a server whose parts of one's own, in /t/parts, are mine, of no example, and onlyja, of a Japanese
// example alone, its icons kept in kept, and the Kit it draws with.
func withMine(t *testing.T, kept string) (env, *kit.Kit) {
	t.Helper()
	floe, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	parts := fstest.MapFS{
		"mine/schema.json":   {Data: []byte(`{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "string", "description": "私たちの部品"}`)},
		"mine/part.html":     {Data: []byte("<p>{{.}}</p>\n")},
		"mine/part.css":      {Data: []byte(":scope { color: red }\n")},
		"onlyja/schema.json": {Data: []byte(`{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "string"}`)},
		"onlyja/part.html":   {Data: []byte(`<p data-floe-part="onlyja">{{.}}</p>`)},
		"onlyja/part.css":    {Data: nil},
		"onlyja/example.ja.yaml": {
			Data: []byte("lang: ja\ntemplate: report\nsections:\n  - parts:\n      - onlyja: 'こんにちは'\n"),
		},
	}
	none := kit.Dir{FS: nil, Name: ""}
	k, err := kit.Load(floe, kit.Sources{Parts: kit.Dir{FS: parts, Name: "/t/parts"}, Themes: none, Templates: none})
	if err != nil {
		t.Fatal(usererr.Tell(i18n.EnglishCatalog(), err).Render(""))
	}
	srv := server.New(server.Config{
		Store: store.New(filepath.Join(t.TempDir(), "store")), Port: port, Build: "test", Templates: "/t/templates",
		Parts: "/t/parts", Themes: "/t/themes", Icons: kept, Home: t.TempDir(), Drawing: func() (store.Drawing, error) {
			return store.Drawing{Kit: k, Icons: icons.New(kept, false, ""), Draw: drawhere.Here(k, nil), Err: nil}, nil
		},
	})
	return env{srv: srv, h: srv.Handler(), root: "", home: "", tpl: ""}, k
}

// The help lists what floe template list, floe part list and floe theme list list, floe's own described in the reader's
// language, one's own as its schema or theme.yaml has it, with its directory, a part a sample when it has an example
// in the reader's language or English;
// and the directories of one's own.
func TestAPIHelp(t *testing.T) {
	t.Parallel()

	// gcp's index broken, aws and azure not fetched
	kept := t.TempDir()
	writeFiles(t, kept, map[string]string{"gcp/index.json": "{"})
	e, k := withMine(t, kept)
	section, err := k.SectionParts()
	if err != nil {
		t.Fatal(err)
	}
	got := helpOf(t, e, "ja")
	if g, w := names(got.Templates), kitNames(k.Templates()); !slices.Equal(g, w) {
		t.Errorf("templates %v, want %v", g, w)
	}
	if g, w := names(got.Parts), kitNames(section); !slices.Equal(g, w) {
		t.Errorf("parts %v, want %v", g, w)
	}
	if g, w := names(got.Themes), kitNames(k.Themes()); !slices.Equal(g, w) {
		t.Errorf("themes %v, want %v", g, w)
	}
	for _, p := range got.Parts {
		switch p.Name {
		case "mine":
			if p.About != "私たちの部品" || p.Dir != "/t/parts/mine" || p.Sample {
				t.Errorf("one's own part: %+v", p)
			}
		case "table":
			if p.About != i18n.New("ja").Msg("help_part_table") || p.Dir != "" || !p.Sample {
				t.Errorf("floe's table: %+v", p)
			}
		case "html":
			if p.Sample {
				t.Errorf("html, no part: %+v", p)
			}
		case "onlyja":
			if !p.Sample {
				t.Errorf("a part of a Japanese example alone, in Japanese: %+v", p)
			}
		}
	}
	if got.Dirs != (server.HelpDirs{Templates: "/t/templates", Parts: "/t/parts", Themes: "/t/themes"}) || got.Drawing != nil {
		t.Errorf("dirs %+v, drawing %+v", got.Dirs, got.Drawing)
	}
	lucide := icons.Without(nil).Kept()[0]
	sets := make([]string, 0, len(got.Icons))
	for _, h := range got.Icons {
		sets = append(sets, h.Set)
		if h.About == "" || h.About == "help_icons_"+h.Set {
			t.Errorf("%s: about %q", h.Set, h.About)
		}
		switch h.Set {
		case "lucide":
			if !h.Builtin || h.Count != lucide.Count || h.Version != lucide.Version || h.Said != "" {
				t.Errorf("lucide: %+v", h)
			}
		case "aws":
			if h.Count != 0 || !h.Absent || h.Said != "" || h.Title != "AWS" {
				t.Errorf("aws not fetched: %+v", h)
			}
		case "gcp":
			if h.Count != 0 || h.Absent || !strings.Contains(h.Said, "index.json") {
				t.Errorf("gcp broken: %+v", h)
			}
		}
	}
	if want := []string{"lucide", "aws", "gcp", "azure"}; !slices.Equal(sets, want) {
		t.Errorf("icon sets %v, want %v", sets, want)
	}
	for _, p := range helpOf(t, e, "en").Parts {
		if p.Name == "onlyja" && p.Sample {
			t.Errorf("a part of a Japanese example alone, in English: %+v", p)
		}
	}
}

// One's own that cannot be read is told in drawing, the lists empty, answered 200 for the help's other parts.
func TestAPIHelpBroken(t *testing.T) {
	t.Parallel()

	srv := server.New(server.Config{
		Store: store.New(filepath.Join(t.TempDir(), "store")), Port: port, Build: "test", Templates: "", Parts: "",
		Themes: "", Icons: "", Home: t.TempDir(), Drawing: func() (store.Drawing, error) {
			return store.Drawing{Kit: nil, Icons: nil, Draw: nil, Err: usererr.NewWhole("cli_usage")}, nil
		},
	})
	e := env{srv: srv, h: srv.Handler(), root: "", home: "", tpl: ""}
	got := helpOf(t, e, "en")
	if got.Drawing == nil || len(got.Drawing.Mistakes) == 0 || len(got.Templates)+len(got.Parts)+len(got.Themes)+len(got.Icons) != 0 {
		t.Errorf("a drawing that cannot be read: %+v", got)
	}
}

// Each of floe's templates and the parts floe part list lists is described for the help in each language, and no
// description is left of one gone: help_template_ and help_part_ name exactly them.
func TestHelpAbouts(t *testing.T) {
	t.Parallel()

	floe, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	section, err := floe.SectionParts()
	if err != nil {
		t.Fatal(err)
	}
	for prefix, entries := range map[string][]kit.Entry{"help_template_": floe.Templates(), "help_part_": section} {
		want := kitNames(entries)
		for _, lang := range []i18n.Lang{i18n.English, "ja"} {
			keys := slices.Sorted(maps.Keys(i18n.New(lang).Formats(prefix)))
			got := make([]string, 0, len(keys))
			for _, key := range keys {
				got = append(got, strings.TrimPrefix(key, prefix))
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s%s: %v, want %v", lang, prefix, got, want)
			}
		}
		// Formats lists the English keys: a Japanese one left out would read as English.
		en, ja := i18n.New(i18n.English), i18n.New("ja")
		for _, name := range want {
			if key := prefix + name; ja.Msg(key) == en.Msg(key) {
				t.Errorf("%s: no Japanese", key)
			}
		}
	}
}

// themesSamples is what GET /api/themes tells its samples are drawn of.
func themesSamples(t *testing.T, e env) server.Samples {
	t.Helper()

	w := e.do(t, http.MethodGet, "/api/themes", "")
	var got server.Themes
	if err := json.Unmarshal(w.Body.Bytes(), &got); w.Code != http.StatusOK || err != nil {
		t.Fatalf("answered %d %s: %v", w.Code, w.Body, err)
	}
	return got.Samples
}

// The help and the theme choice tell what their samples are drawn of, the same: the drawing read, which a change to
// one's own moves, and the theme of new pages, which the settings set.
func TestAPIHelpSamples(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	first := helpOf(t, e, "en").Samples
	if themes := themesSamples(t, e); themes != first {
		t.Errorf("the theme choice's samples %+v; want the help's %+v", themes, first)
	}
	if again := helpOf(t, e, "en").Samples; first.Drawing == "" || again != first {
		t.Errorf("asked twice: %+v, then %+v; want the same, of a drawing", first, again)
	}
	writeFiles(t, e.tpl, map[string]string{"pic/example.yaml": "lang: en\ntemplate: pic\nnote: 'changed'\n"})
	changed := helpOf(t, e, "en").Samples
	if changed.Drawing == first.Drawing {
		t.Errorf("one's own template changed: drawing %q, as before", changed.Drawing)
	}
	ink := "ink"
	want(t, e.write(t, http.MethodPut, "/api/settings", store.SettingsEdit{Theme: &ink, TaskMode: nil}), http.StatusOK, "")
	got := helpOf(t, e, "en").Samples
	if got.Theme != "ink" || got.Drawing != changed.Drawing {
		t.Errorf("the theme of new pages set to ink: %+v; want ink, drawing %q", got, changed.Drawing)
	}
	if themes := themesSamples(t, e); themes != got {
		t.Errorf("after the changes, the theme choice's samples %+v; want the help's %+v", themes, got)
	}
}
