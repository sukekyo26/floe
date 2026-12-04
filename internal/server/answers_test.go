package server_test

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"floe/internal/server"
)

// A page's questions are those of its last publish, each with no answer yet; a page asking none, and a link, answer
// none; a slug of no page is not found.
func TestAnswersAPI(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	asks := "lang: en\ntemplate: report\ntitle: T\nsections:\n  - parts:\n      - asks:\n" +
		"          - {id: pick, question: 'Pick **one**', options: [a, b]}\n          - {question: no id}\n"
	e.publish(t, "q", asks, nil)
	const first = `{"version":1,"questions":[{"id":"pick","number":1,"question":"Pick **one**","options":["a","b"],"many":false,` +
		`"shown":{"question":"Pick one","options":["a","b"]},"answer":null}]}`
	if w := e.do(t, http.MethodGet, "/api/pages/q/answers", ""); w.Code != http.StatusOK || w.Body.String() != first {
		t.Errorf("answers %d %s, want %s", w.Code, w.Body, first)
	}
	e.publish(t, "q", report, nil)
	if w := e.do(t, http.MethodGet, "/api/pages/q/answers", ""); w.Body.String() != `{"version":2,"questions":[]}` {
		t.Errorf("answers after the questions went %s", w.Body)
	}
	writeFiles(t, filepath.Join(e.home, "proj"), map[string]string{"h.html": "<title>h</title>"})
	want(t, e.write(t, http.MethodPost, "/api/pages", server.Link{Path: filepath.Join(e.home, "proj", "h.html")}), http.StatusCreated, `"slug":"h"`) //nolint:exhaustruct // the rest not given
	if w := e.do(t, http.MethodGet, "/api/pages/h/answers", ""); w.Body.String() != `{"version":0,"questions":[]}` {
		t.Errorf("a link's answers %s", w.Body)
	}
	want(t, e.do(t, http.MethodGet, "/api/pages/none/answers", ""), http.StatusNotFound, "not found")
	if w := e.do(t, http.MethodGet, "/api/pages", ""); w.Code != http.StatusOK || strings.Contains(w.Body.String(), `"questions"`) {
		t.Errorf("the list carries questions: %s", w.Body)
	}
}
