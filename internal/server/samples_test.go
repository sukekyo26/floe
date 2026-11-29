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
	// In the language asked for, else English: pic, of one's own, has no Japanese example
	want(t, e.do(t, http.MethodGet, "/api/templates/report/sample", "", "Accept-Language", "ja"), http.StatusOK, `<html lang="ja"`)
	want(t, e.do(t, http.MethodGet, "/api/templates/report/sample", ""), http.StatusOK, `<html lang="en"`)
	want(t, e.do(t, http.MethodGet, "/api/templates/pic/sample", "", "Accept-Language", "ja"), http.StatusOK, `<html lang="en"`)
}

// A part's sample is its example drawn as a template's is, headed as a page, the image part's with the image of its
// assets/; html, which is no part, a part of one's own without an example and a part there is not are not found.
func TestAPIPartSample(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	want(t, e.publish(t, "d", report, nil), http.StatusCreated, `"slug":"d"`)
	page := e.do(t, http.MethodGet, "/a/d/?raw", "")
	floe, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	section, err := floe.SectionParts()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range kitNames(section) {
		w := e.do(t, http.MethodGet, "/api/parts/"+name+"/sample", "")
		if name == "html" {
			want(t, w, http.StatusNotFound, "not found")
			continue
		}
		want(t, w, http.StatusOK, "<html lang=")
		for _, h := range []string{"Content-Security-Policy", "X-Content-Type-Options", "Content-Type"} {
			if got, of := w.Header().Get(h), page.Header().Get(h); got != of {
				t.Errorf("%s: %s %q, a page's %q", name, h, got, of)
			}
		}
	}
	if w := e.do(t, http.MethodGet, "/api/parts/image/sample", ""); !strings.Contains(w.Body.String(), "data:image/svg+xml") {
		t.Error("image's sample has no image of its assets")
	}
	want(t, e.do(t, http.MethodGet, "/api/parts/nope/sample", ""), http.StatusNotFound, "not found")
	mine, _ := withMine(t, t.TempDir())
	want(t, mine.do(t, http.MethodGet, "/api/parts/mine/sample", ""), http.StatusNotFound, "not found")
	// In the language asked for: ja-JP is ja; a part of a Japanese example alone has none in English
	want(t, e.do(t, http.MethodGet, "/api/parts/table/sample", "", "Accept-Language", "ja-JP,ja;q=0.9"), http.StatusOK, `<html lang="ja"`)
	want(t, e.do(t, http.MethodGet, "/api/parts/table/sample", "", "Accept-Language", "en"), http.StatusOK, `<html lang="en"`)
	want(t, mine.do(t, http.MethodGet, "/api/parts/onlyja/sample", "", "Accept-Language", "ja"), http.StatusOK, "こんにちは")
	want(t, mine.do(t, http.MethodGet, "/api/parts/onlyja/sample", "", "Accept-Language", "en"), http.StatusNotFound, "not found")
}
