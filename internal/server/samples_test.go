package server_test

import (
	"net/http"
	"strings"
	"testing"

	"floe/internal/kit"
	"floe/internal/store"
)

// A template's sample is its example drawn in the theme of new pages, with the images of its assets/ it names, headed
// as a theme's sample is; a template there is not is not found.
func TestAPITemplateSample(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	theme := e.do(t, http.MethodGet, "/api/themes/ink/sample", "")
	floe, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	names := append(kitNames(floe.Templates()), "pic")
	for _, name := range names {
		w := e.do(t, http.MethodGet, "/api/templates/"+name+"/sample", "")
		want(t, w, http.StatusOK, "<html lang=")
		for _, h := range []string{"Content-Security-Policy", "X-Content-Type-Options", "Cache-Control", "Content-Type"} {
			if got, of := w.Header().Get(h), theme.Header().Get(h); got != of {
				t.Errorf("%s: %s %q, a theme's sample's %q", name, h, got, of)
			}
		}
	}
	// design's example names the images of its assets/
	if w := e.do(t, http.MethodGet, "/api/templates/design/sample", ""); !strings.Contains(w.Body.String(), "data:image/svg+xml") {
		t.Error("design's sample has no image of its assets")
	}
	ink := "ink"
	want(t, e.write(t, http.MethodPut, "/api/settings", store.SettingsEdit{Theme: &ink, TaskMode: nil}), http.StatusOK, "")
	want(t, e.do(t, http.MethodGet, "/api/templates/report/sample", ""), http.StatusOK, inkAccent)
	want(t, e.do(t, http.MethodGet, "/api/templates/nope/sample", ""), http.StatusNotFound, "not found")
}
