package tmpl_test

import (
	"strings"
	"testing"

	"floe/internal/kit"
)

// A template's page.html zooms its images with the function zoom, as a part's part.html does: the page drawn holds
// the script.
func TestPageZooms(t *testing.T) {
	t.Parallel()

	templates := mapFS(map[string]string{
		"t/page.html":    "<!doctype html>\n<html lang=\"{{.Lang}}\"><head><title>{{.Title}}</title></head><body>{{zoom}}</body></html>\n",
		"t/schema.json":  `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object"}`,
		"t/example.yaml": "lang: en\ntemplate: t\n",
	})
	empty := kit.Dir{FS: nil, Name: ""}
	k, err := kit.Load(floeKit(t), kit.Sources{Parts: empty, Themes: empty, Templates: kit.Dir{FS: templates, Name: "templates"}})
	if err != nil {
		t.Fatalf("kit.Load: %s", told(err))
	}
	page := drawPage(t, k, "lang: en\ntemplate: t\ntitle: t\n", none)
	if !strings.Contains(page, "<body><script>") || !strings.Contains(page, "zoomable") {
		t.Errorf("the page drawn holds no script that zooms: %s", page)
	}
}
