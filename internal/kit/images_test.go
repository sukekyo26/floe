package kit_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"floe/internal/files"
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
