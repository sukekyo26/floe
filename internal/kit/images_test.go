package kit_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"floe/internal/files"
	"floe/internal/i18n"
	"floe/internal/kit"
	"floe/internal/usererr"
)

// A template's images are its assets/ as a data file beside them names them, each read now as any image is: one
// grown past the size an image may be since the template was read is refused at its file, not read whole.
func TestTemplateImages(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		p := filepath.Join(dir, "t", filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("page.html", "<!doctype html>\n<html lang=\"{{.Lang}}\"><head><title>{{.Title}}</title></head><body></body></html>\n")
	write("schema.json", `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object"}`)
	write("example.yaml", "lang: en\ntemplate: t\n")
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"></svg>`
	write("assets/a.svg", svg)
	floe, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	none := kit.Dir{FS: nil, Name: ""}
	k, err := kit.Load(floe, kit.Sources{Parts: none, Themes: none, Templates: kit.Dir{FS: files.DirFS(dir), Name: dir}})
	if err != nil {
		t.Fatal(err)
	}
	tpl, _, err := k.Template("t")
	if err != nil {
		t.Fatal(err)
	}
	got, err := tpl.Images()
	if err != nil || len(got) != 1 || string(got["assets/a.svg"]) != svg {
		t.Fatalf("images %q, %v", got, err)
	}
	write("assets/a.svg", "<svg>"+strings.Repeat(" ", 1<<20)+"</svg>")
	_, err = tpl.Images()
	var e *usererr.Error
	if !errors.As(err, &e) || e.Key != "kit_image_large" || e.File() != filepath.Join(dir, "t", "assets", "a.svg") {
		t.Errorf("a file grown too large: %v", err)
	}
}

// The examples of a template or part are read in every language, English first, each with its file; ExampleIn takes
// the one in the language asked for, else the English one, and tells there is none for a part of a Japanese one alone.
func TestExamples(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("templates/t/page.html", "<!doctype html>\n<html lang=\"{{.Lang}}\"><head><title>{{.Title}}</title></head><body></body></html>\n")
	write("templates/t/schema.json", `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object"}`)
	write("templates/t/example.yaml", "lang: en\ntemplate: t\n")
	write("templates/t/example.ja.yaml", "lang: ja\ntemplate: t\n")
	write("parts/p/schema.json", `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "string"}`)
	write("parts/p/part.html", `<p data-floe-part="p">{{.}}</p>`)
	write("parts/p/part.css", "")
	write("parts/p/example.ja.yaml", "lang: ja\ntemplate: report\n")
	floe, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	none := kit.Dir{FS: nil, Name: ""}
	at := func(sub string) kit.Dir {
		return kit.Dir{FS: files.DirFS(filepath.Join(dir, sub)), Name: filepath.Join(dir, sub)}
	}
	k, err := kit.Load(floe, kit.Sources{Parts: at("parts"), Themes: none, Templates: at("templates")})
	if err != nil {
		t.Fatal(err)
	}
	tpl, _, err := k.Template("t")
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, 2)
	for _, x := range tpl.Examples() {
		got = append(got, string(x.Lang)+" "+x.File+" "+string(x.Source))
	}
	tdir := filepath.Join(dir, "templates", "t")
	if want := []string{
		"en " + filepath.Join(tdir, "example.yaml") + " lang: en\ntemplate: t\n",
		"ja " + filepath.Join(tdir, "example.ja.yaml") + " lang: ja\ntemplate: t\n",
	}; !slices.Equal(got, want) {
		t.Errorf("examples %q, want %q", got, want)
	}
	p, _ := k.Part("p")
	en, inEn := p.ExampleIn(i18n.English)
	ja, inJa := p.ExampleIn("ja")
	if inEn || en.Source != nil || !inJa || ja.File != filepath.Join(dir, "parts", "p", "example.ja.yaml") {
		t.Errorf("a part of a Japanese example alone: en %v %+v, ja %v %+v", inEn, en, inJa, ja)
	}
	if x, ok := tpl.ExampleIn("fr"); !ok || x.Lang != i18n.English {
		t.Errorf("a language of no example: %v %+v, want the English one", ok, x)
	}
}
