package kit_test

import (
	"os"
	"path/filepath"
	"testing"

	"floe/internal/files"
	"floe/internal/kit"
)

// A template's page.html zooms its images with the function zoom, as a part's part.html does.
func TestPageZooms(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	for name, text := range map[string]string{
		"page.html":    "<!doctype html>\n<html lang=\"{{.Lang}}\"><head><title>{{.Title}}</title></head><body>{{zoom}}</body></html>\n",
		"schema.json":  `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object"}`,
		"example.yaml": "lang: en\ntemplate: t\n",
	} {
		p := filepath.Join(dir, "t", name)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	floe, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	none := kit.Dir{FS: nil, Name: ""}
	k, err := kit.Load(floe, kit.Sources{Parts: none, Themes: none, Templates: kit.Dir{FS: files.DirFS(dir), Name: dir}})
	if err != nil {
		t.Fatalf("a page.html that calls zoom: %v", err)
	}
	if _, _, err := k.Template("t"); err != nil {
		t.Errorf("a page.html that calls zoom: %v", err)
	}
}
