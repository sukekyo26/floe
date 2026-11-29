package server_test

import (
	"net/http"
	"strings"
	"testing"

	"floe/internal/kit"
	"floe/internal/store"
)

// A template's sample is its example drawn in the theme of new pages, with the images of its assets/ it names, headed
// as a page the server draws, in the sandbox; a template there is not is not found.
func TestAPITemplateSample(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	want(t, e.publish(t, "d", report, nil), http.StatusCreated, `"slug":"d"`)
	page := e.do(t, http.MethodGet, "/a/d/?raw", "")
	if csp := page.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "sandbox") {
		t.Fatalf("a page's CSP %q", csp)
	}
	floe, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	names := append(kitNames(floe.Templates()), "pic")
	for _, name := range names {
		w := e.do(t, http.MethodGet, "/api/templates/"+name+"/sample", "")
		want(t, w, http.StatusOK, "<html lang=")
		for _, h := range []string{"Content-Security-Policy", "X-Content-Type-Options", "Content-Type"} {
			if got, of := w.Header().Get(h), page.Header().Get(h); got != of {
				t.Errorf("%s: %s %q, a page's %q", name, h, got, of)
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
