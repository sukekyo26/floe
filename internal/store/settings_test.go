package store_test

import (
	jsonv2 "encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"floe/internal/drawhere"
	"floe/internal/i18n"
	"floe/internal/icons"
	"floe/internal/kit"
	floepublish "floe/internal/publish"
	"floe/internal/store"
	"floe/internal/usererr"
)

// floeDrawing is floe's own templates, parts and themes, none of one's own.
func floeDrawing(t *testing.T) store.Drawing {
	t.Helper()

	k, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	return store.Drawing{Kit: k, Icons: icons.Without(nil), Draw: drawhere.Here(k, nil), Err: nil}
}

// report is a page of floe's report, in theme when it names one.
func report(theme string) string {
	src := "lang: en\ntemplate: report\ntitle: T\nsections:\n  - heading: h\n    parts:\n      - text: x\n"
	if theme != "" {
		src = "theme: " + theme + "\n" + src
	}
	return src
}

// accents are the accent colours of themes' palettes, which a page drawn in one holds and no other does.
var accents = map[string]string{"ink": "#2b3a67", "washi": "#3d3833", "app": "#c2185b"}

// drawnIn is the theme of accents the stored page slug of s is drawn in, "" for none of them (default).
func drawnIn(t *testing.T, s *store.Store, root, slug string) string {
	t.Helper()

	m := s.ReadMeta(slug)
	page, err := os.ReadFile(filepath.Join(root, slug, m.Source, "page.html"))
	if err != nil {
		t.Fatal(err)
	}
	in := ""
	for theme, accent := range accents {
		if strings.Contains(string(page), "--accent: "+accent) {
			if in != "" {
				t.Fatalf("%s is drawn in %s and %s", slug, in, theme)
			}
			in = theme
		}
	}
	return in
}

// setTheme writes theme as the default theme, the task mode as it is.
func setTheme(s *store.Store, theme string) error {
	_, err := s.SetSettings(store.SettingsEdit{Theme: &theme, TaskMode: nil})
	return err
}

// settings.json is none chosen until written; what encoding/json/v2 refuses in it is its words at the file, and
// choosing again writes it whole, mending it. A write changes the keys it names alone.
func TestSettings(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	if set, err := s.ReadSettings(); err != nil || set.Theme != "" {
		t.Errorf("none written: %+v, %v", set, err)
	}
	if err := setTheme(s, "ink"); err != nil {
		t.Fatal(err)
	}
	if set, err := s.ReadSettings(); err != nil || set.Theme != "ink" {
		t.Errorf("written: %+v, %v", set, err)
	}
	on, off := true, false
	if set, err := s.SetSettings(store.SettingsEdit{Theme: nil, TaskMode: &on}); err != nil || set != (store.Settings{Theme: "ink", TaskMode: true}) {
		t.Errorf("the task mode on: %+v, %v", set, err)
	}
	if err := setTheme(s, "app"); err != nil {
		t.Fatal(err)
	}
	if set, err := s.ReadSettings(); err != nil || set != (store.Settings{Theme: "app", TaskMode: true}) {
		t.Errorf("a theme after the task mode: %+v, %v", set, err)
	}
	if _, err := s.SetSettings(store.SettingsEdit{Theme: nil, TaskMode: &off}); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(root, "settings.json")); err != nil || string(b) != `{"theme":"app"}`+"\n" {
		t.Errorf("the task mode off: %q, %v", b, err)
	}
	if set, err := s.SetSettings(store.SettingsEdit{WaitAnswers: &on}); err != nil || set != (store.Settings{Theme: "app", WaitAnswers: true}) {
		t.Errorf("waiting for answers on: %+v, %v", set, err)
	}
	if b, err := os.ReadFile(filepath.Join(root, "settings.json")); err != nil || string(b) != `{"theme":"app","waitAnswers":true}`+"\n" {
		t.Errorf("waiting for answers written: %q, %v", b, err)
	}
	if _, err := s.SetSettings(store.SettingsEdit{WaitAnswers: &off}); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "settings.json")
	for _, broken := range []string{`{"theme": 1}`, `{"theme": "a", "theme": "b"}`, `{"theme": "a", "x": 1}`, `{`, ``} {
		if err := os.WriteFile(file, []byte(broken), 0o600); err != nil {
			t.Fatal(err)
		}
		var set store.Settings
		v2 := jsonv2.Unmarshal([]byte(broken), &set, jsonv2.RejectUnknownMembers(true))
		// v2's words, at the file, with how to mend it: of a syntax, a type, a key twice and a key it does not know alike
		_, err := s.ReadSettings()
		e, ok := errors.AsType[*usererr.Error](err)
		if v2 == nil || !ok || e.Key != "store_settings_broken" || len(e.Args) != 1 || e.Args[0] != v2.Error() || e.File() != file {
			t.Errorf("%s: told %s, v2 %v", broken, told(err, root), v2)
		}
		if err := setTheme(s, "washi"); err != nil {
			t.Fatal(err)
		}
		if set, err := s.ReadSettings(); err != nil || set != (store.Settings{Theme: "washi", TaskMode: false}) {
			t.Errorf("mended %s: %+v, %v", broken, set, err)
		}
		// The task mode alone mends it too
		if err := os.WriteFile(file, []byte(broken), 0o600); err != nil {
			t.Fatal(err)
		}
		if set, err := s.SetSettings(store.SettingsEdit{Theme: nil, TaskMode: &on}); err != nil || set != (store.Settings{Theme: "", TaskMode: true}) {
			t.Errorf("mended %s by the task mode: %+v, %v", broken, set, err)
		}
	}
}

// A settings.json the system cannot read (here of no permission to read) is refused by a write, and left as it is: a key
// in it is not lost unseen, as one whose JSON is refused is written anew.
// A write of no key writes nothing: no file is made where there is none, and a broken one stays, told as a read tells it.
func TestSettingsNothing(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	file := filepath.Join(root, "settings.json")
	if set, err := s.SetSettings(store.SettingsEdit{Theme: nil, TaskMode: nil}); err != nil || set != (store.Settings{Theme: "", TaskMode: false}) {
		t.Errorf("nothing, of no file: %+v, %v", set, err)
	}
	if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("nothing made a file: %v", err)
	}
	broken := `{"theme": "a", "x": 1}`
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(broken), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := s.SetSettings(store.SettingsEdit{Theme: nil, TaskMode: nil})
	if e, ok := errors.AsType[*usererr.Error](err); !ok || e.Key != "store_settings_broken" {
		t.Errorf("nothing, of a broken file: %v", err)
	}
	if b, err := os.ReadFile(file); err != nil || string(b) != broken {
		t.Errorf("nothing wrote the broken file: %q, %v", b, err)
	}
}

func TestSettingsUnreadable(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	if err := setTheme(s, "ink"); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "settings.json")
	if err := os.Chmod(file, 0o000); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(file); err == nil {
		t.Skip("the file of no permission is read (root)")
	}
	on := true
	if set, err := s.SetSettings(store.SettingsEdit{Theme: nil, TaskMode: &on}); err == nil {
		t.Errorf("written over a file that cannot be read: %+v", set)
	}
	if err := os.Chmod(file, 0o600); err != nil {
		t.Fatal(err)
	}
	if set, err := s.ReadSettings(); err != nil || set != (store.Settings{Theme: "ink", TaskMode: false}) {
		t.Errorf("after the refusal: %+v, %v", set, err)
	}
}

// A page drawn from a data file takes as its theme the data's theme:, else the theme for new pages chosen when it is
// first stored, and keeps it: the theme for new pages changed, published again, or changed between its drawing and its
// Save. A page replacing another file's (--force) is new; a theme for new pages gone refuses only a new page that would
// be drawn in it.
func TestPublishNewPageTheme(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := floeDrawing(t)
	publish(t, s, dw, "none.yaml", report(""), nil, store.Options{})
	if m := s.ReadMeta("none"); m.Theme != "default" || drawnIn(t, s, root, "none") != "" {
		t.Errorf("none chosen: theme %q, drawn in %q", m.Theme, drawnIn(t, s, root, "none"))
	}
	if err := setTheme(s, "ink"); err != nil {
		t.Fatal(err)
	}
	publish(t, s, dw, "a.yaml", report(""), nil, store.Options{})
	publish(t, s, dw, "own.yaml", report("app"), nil, store.Options{})
	publish(t, s, dw, "none.yaml", report(""), nil, store.Options{})
	if err := setTheme(s, "washi"); err != nil {
		t.Fatal(err)
	}
	publish(t, s, dw, "a.yaml", report(""), nil, store.Options{})
	publish(t, s, dw, "b.yaml", report(""), nil, store.Options{})
	// Drawn, then the default changed, then saved: kept as drawn.
	e, err := floepublish.PrepareData(t.Context(), s, dw, floepublish.Upload{File: "c.yaml", Source: []byte(report("")), Images: nil, Project: "p", Repo: "p", Place: "c.yaml"}, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err = setTheme(s, "ink"); err != nil {
		t.Fatal(err)
	}
	if err = s.Save(e); err != nil {
		t.Fatal(err)
	}
	// Replacing another project's page with --force: new, in the default of now.
	up := floepublish.Upload{File: "b.yaml", Source: []byte(report("")), Images: nil, Project: "q", Repo: "q", Place: "b.yaml"}
	if e, err = floepublish.PrepareData(t.Context(), s, dw, up, store.Options{Force: true}); err != nil {
		t.Fatal(err)
	}
	if err = s.Save(e); err != nil {
		t.Fatal(err)
	}
	for slug, want := range map[string][2]string{
		"none": {"default", ""}, "a": {"ink", "ink"}, "own": {"app", "app"}, "c": {"washi", "washi"}, "b": {"ink", "ink"},
	} {
		if m := s.ReadMeta(slug); m.Theme != want[0] || drawnIn(t, s, root, slug) != want[1] {
			t.Errorf("%s: theme %q, drawn in %q; want %q, %q", slug, m.Theme, drawnIn(t, s, root, slug), want[0], want[1])
		}
	}
	if err = setTheme(s, "gone"); err != nil {
		t.Fatal(err)
	}
	_, err = floepublish.PrepareData(t.Context(), s, dw, floepublish.Upload{File: "d.yaml", Source: []byte(report("")), Images: nil, Project: "p", Repo: "p", Place: "d.yaml"}, store.Options{})
	// The mistake names where a page's theme comes from, the theme for new pages set on the management page among them
	if got := told(err, root); keyOf(err) != "tmpl_unknown_theme" || !strings.Contains(got, "theme for new pages set on the management page") {
		t.Errorf("a new page in a default gone: told %s", got)
	}
	publish(t, s, dw, "d.yaml", report("washi"), nil, store.Options{})
	publish(t, s, dw, "a.yaml", report(""), nil, store.Options{})
	if _, err = s.Rebuild(t.Context(), dw); err != nil {
		t.Errorf("Rebuild: %s", told(err, root))
	}
}

// A settings.json that cannot be read refuses a new page drawn from a data file, not one there already, nor a link of
// HTML or of a folder, which take no theme.
func TestSettingsBrokenLinks(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := floeDrawing(t)
	publish(t, s, dw, "a.yaml", report(""), nil, store.Options{})
	if err := os.WriteFile(filepath.Join(root, "settings.json"), []byte(`{`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := floepublish.PrepareData(t.Context(), s, dw, floepublish.Upload{File: "b.yaml", Source: []byte(report("")), Images: nil, Project: "p", Repo: "p", Place: "b.yaml"}, store.Options{})
	if got := told(err, root); !strings.HasPrefix(got, filepath.Join("S", "settings.json")+": ") {
		t.Errorf("a new page: told %s", got)
	}
	publish(t, s, dw, "a.yaml", report(""), nil, store.Options{})
	home := filepath.Dir(root)
	dir := filepath.Join(home, "proj", "site")
	if err = os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	html := filepath.Join(dir, "z.html")
	if err = os.WriteFile(html, []byte("<title>z</title>"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{html, dir} {
		linked, linkErr := floepublish.PrepareLink(t.Context(), s, dw, path, store.Options{}, "", home)
		if linkErr != nil {
			t.Fatalf("link %s: %s", path, told(linkErr, root))
		}
		if err = s.Save(linked); err != nil {
			t.Fatal(err)
		}
		if linked.Meta.Theme != "" {
			t.Errorf("link %s took %q", path, linked.Meta.Theme)
		}
	}
	// A data file linked is drawn from a data file: it reads the default as a stored page does.
	data := filepath.Join(home, "proj", "page.yaml")
	if err = os.WriteFile(data, []byte(report("")), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err = floepublish.PrepareLink(t.Context(), s, dw, data, store.Options{}, "", home); !strings.HasPrefix(told(err, root), filepath.Join("S", "settings.json")+": ") {
		t.Errorf("a data file linked: told %s", told(err, root))
	}
	if err = setTheme(s, "ink"); err != nil {
		t.Fatal(err)
	}
	e, err := floepublish.PrepareLink(t.Context(), s, dw, data, store.Options{}, "", home)
	if err != nil {
		t.Fatal(told(err, root))
	}
	if e.Meta.Theme != "ink" {
		t.Errorf("a data file linked took %q", e.Meta.Theme)
	}
}

// A publish to another project's page is told its drawing's mistakes before the owner, and the owner's refusal (409)
// with the page's warnings, as before a page took the default theme.
func TestPublishOrderKept(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := floeDrawing(t)
	publish(t, s, dw, "a.yaml", report(""), nil, store.Options{})
	_, err := floepublish.PrepareData(t.Context(), s, dw, floepublish.Upload{File: "a.yaml", Source: []byte("title: a: b\n"), Images: nil, Project: "q", Repo: "q", Place: "a.yaml"}, store.Options{})
	if got := told(err, root); !strings.HasPrefix(got, "a.yaml:1:9: ") || strings.Contains(got, "\n") {
		t.Errorf("a mistake of the data first: told %s", got)
	}
	fenced := strings.Replace(report(""), "text: x", "text: \"```\\nx\\n```\"", 1)
	_, err = floepublish.PrepareData(t.Context(), s, dw, floepublish.Upload{File: "a.yaml", Source: []byte(fenced), Images: nil, Project: "q", Repo: "q", Place: "a.yaml"}, store.Options{})
	var conflict *store.Conflict
	report := usererr.Tell(i18n.EnglishCatalog(), err)
	if !errors.As(err, &conflict) || len(report.Warnings) != 1 {
		t.Errorf("the owner with the warnings: %+v, %v", report, err)
	}
}
