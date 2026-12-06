package tmpl_test

import (
	"strings"
	"testing"

	"floe/internal/kit"
	"floe/internal/tmpl"
)

// zoomScripts counts the scripts that zoom in page: each is called with the frame's class (zoom.Script).
func zoomScripts(page string) int {
	return strings.Count(page, `"frame":"floe-zoom"`)
}

// A page that holds a frame of class floe-zoom, wherever it is written (page.html, a part, an item of format html),
// holds the script that zooms once, at the end of its body; a page of none holds none.
func TestZoomOnce(t *testing.T) {
	t.Parallel()

	frame := `<div data-floe-look="zoom"><div class="floe-zoom"><img src="a.png" alt="a"></div></div>`
	for _, tt := range []struct {
		name, body string
		want       int
	}{
		{"none", `<p>no frame</p><div class="floe-zoomed"></div>`, 0},
		{"one", frame, 1},
		{"many", frame + frame + frame, 1},
		{"nested", `<div class="floe-zoom"><div class="x floe-zoom"><svg viewBox="0 0 1 1"></svg></div></div>`, 1},
		{"in an item", `{{.Data.h}}`, 1},
		// A frameset makes no body: the frame in a template is not drawn.
		{"no body", "", 0},
	} {
		html := "<!doctype html>\n<html lang=\"{{.Lang}}\"><head><title>{{.Title}}</title></head><body>" + tt.body +
			"</body></html>\n"
		if tt.name == "no body" {
			html = "<!doctype html>\n<html lang=\"{{.Lang}}\"><head><title>{{.Title}}</title><template>" + frame +
				"</template></head><frameset></frameset></html>\n"
		}
		templates := mapFS(map[string]string{
			"t/page.html":    html,
			"t/schema.json":  `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": {"h": {"type": "string", "format": "html"}}}`,
			"t/example.yaml": "lang: en\ntemplate: t\n",
		})
		empty := kit.Dir{FS: nil, Name: ""}
		k, err := kit.Load(floeKit(t), kit.Sources{Parts: empty, Themes: empty, Templates: kit.Dir{FS: templates, Name: "templates"}})
		if err != nil {
			t.Fatalf("kit.Load: %s", told(err))
		}
		page := drawPage(t, k, "lang: en\ntemplate: t\ntitle: t\nh: '"+frame+"'\n", none)
		if got := zoomScripts(page); got != tt.want {
			t.Errorf("%s: %d scripts that zoom, want %d", tt.name, got, tt.want)
		}
		if tt.want == 1 && !strings.Contains(page, "</script></body>") {
			t.Errorf("%s: the script is not at the end of the body", tt.name)
		}
	}

	// floe's parts: two images and a diagram in a report.
	_, images := imagesIn(t, map[string][]byte{"a.png": png})
	src := diagramPage("en", `{width: 300, height: 100, title: Flow, parts: [{box: {x: 20, y: 20, w: 80, h: 40, rows: [A]}}]}`) +
		"      - image: {file: a.png, alt: A}\n      - image: {file: a.png, alt: B}\n"
	page, _, err := tmpl.Draw(floeKit(t), "d.yaml", []byte(src), tmpl.Options{Theme: "", Untitled: "x", Images: images, ImagesDir: ""})
	if err != nil {
		t.Fatalf("told\n%s", told(err))
	}
	if got := zoomScripts(string(page)); got != 1 {
		t.Errorf("a report of two images and a diagram: %d scripts that zoom, want 1", got)
	}
}
