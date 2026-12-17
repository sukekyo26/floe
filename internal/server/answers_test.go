package server_test

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"floe/internal/ask"
	"floe/internal/server"
	"floe/internal/store"
)

// A page's questions are those of its last publish, each with no answer yet; a page asking none, and a link, answer
// none; a slug of no page is not found.
func TestAnswersAPI(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	asks := "lang: en\ntemplate: report\ntitle: T\nsections:\n  - parts:\n      - asks:\n" +
		"          - {id: pick, question: 'Pick **one**', options: [a, b]}\n          - {question: no id}\n"
	e.publish(t, "q", asks, nil)
	const first = `{"version":1,"confirmed":false,"questions":[{"id":"pick","number":1,"question":"Pick **one**","options":["a","b"],"many":false,` +
		`"recommend":"","shown":{"question":"Pick one","options":["a","b"]},"answer":null}],"comments":[],"commentable":"yes"}`
	if w := e.do(t, http.MethodGet, "/api/pages/q/answers", ""); w.Code != http.StatusOK || unseen(w.Body.String()) != first {
		t.Errorf("answers %d %s, want %s", w.Code, w.Body, first)
	}
	e.publish(t, "q", report, nil)
	if w := e.do(t, http.MethodGet, "/api/pages/q/answers", ""); unseen(w.Body.String()) != `{"version":2,"confirmed":false,"questions":[],"comments":[],"commentable":"yes"}` {
		t.Errorf("answers after the questions went %s", w.Body)
	}
	writeFiles(t, filepath.Join(e.home, "proj"), map[string]string{"h.html": "<title>h</title>"})
	want(t, e.write(t, http.MethodPost, "/api/pages", server.Link{Path: filepath.Join(e.home, "proj", "h.html")}), http.StatusCreated, `"slug":"h"`) //nolint:exhaustruct // the rest not given
	if w := e.do(t, http.MethodGet, "/api/pages/h/answers", ""); unseen(w.Body.String()) != `{"version":0,"confirmed":false,"questions":[],"comments":[],"commentable":"no"}` {
		t.Errorf("a link's answers %s", w.Body)
	}
	want(t, e.do(t, http.MethodGet, "/api/pages/none/answers", ""), http.StatusNotFound, "not found")
	if w := e.do(t, http.MethodGet, "/api/pages", ""); w.Code != http.StatusOK || strings.Contains(w.Body.String(), `"questions"`) {
		t.Errorf("the list carries questions: %s", w.Body)
	}
}

// asking is a page of four questions: one to pick one of a and b, one answered by OK, one of many, one decided.
const asking = "lang: en\ntemplate: report\ntitle: T\nsections:\n  - parts:\n      - asks:\n" +
	"          - {id: one, question: Pick one, options: [a, b]}\n" +
	"          - {id: ok, question: Fine?}\n" +
	"          - {id: many, question: Mark, options: [x, y, z], many: true}\n" +
	"          - {id: done, question: Done, options: [p, q], decided: p}\n"

// An answer is kept as the texts of the options picked, with the words written under Another answer, trimmed, on the page's last
// version alone, to a question not decided, and shown with the page's questions; it is removed on the same terms. A
// write is the whole answer: words left out are gone. What no answer is, is refused.
func TestAnswerWrites(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	e.publish(t, "q", asking, nil)
	put := func(id, body string) *httptest.ResponseRecorder {
		t.Helper()
		return e.do(t, http.MethodPut, "/api/pages/q/answers/"+id, body, "Origin", origin, "Content-Type", jsonType,
			"Accept", jsonType)
	}
	want(t, put("one", `{"picked":[],"text":"  black\n","version":1}`), http.StatusOK, `"picked":[],"text":"black",`)
	want(t, put("one", `{"picked":[1],"version":1}`), http.StatusOK, `"picked":["b"],"text":"",`)
	want(t, put("ok", `{"picked":[],"text":"wait","version":1}`), http.StatusOK, `"picked":[],"text":"wait",`)
	want(t, put("ok", `{"picked":[],"text":"   ","version":1}`), http.StatusOK, `"picked":[],"text":"",`)
	for _, text := range []string{strings.Repeat("あ", 2000), " " + strings.Repeat("😀", 2000) + " "} {
		want(t, put("many", `{"picked":[],"text":"`+text+`","version":1}`), http.StatusOK, `"text":"`+strings.TrimSpace(text)+`"`)
	}
	want(t, put("many", `{"picked":[2,0],"text":"corners too","version":1}`), http.StatusOK, `"picked":["z","x"],"text":"corners too"`)
	for _, c := range []struct {
		id, body string
		status   int
		told     string
	}{
		{"one", `{"picked":[0],"version":2}`, http.StatusConflict, "is at version 1 now, not 2"},
		{"one", `{"picked":[2],"version":1}`, http.StatusBadRequest, "no option 2: the question has 2 options"},
		{"one", `{"picked":[-1],"version":1}`, http.StatusBadRequest, "no option -1"},
		{"one", `{"picked":[0,1],"version":1}`, http.StatusBadRequest, "one of them, not 2"},
		{"one", `{"picked":[],"version":1}`, http.StatusBadRequest, "one of them, not 0"},
		{"one", `{"picked":[0],"text":"but","version":1}`, http.StatusBadRequest, "by one option, or by text in place of the options: one of them, not 2"},
		{"one", `{"picked":[],"text":" \n ","version":1}`, http.StatusBadRequest, "one of them, not 0"},
		{"ok", `{"picked":[],"text":"` + strings.Repeat("あ", 2001) + `","version":1}`, http.StatusBadRequest, "the text is 2001 characters long: write 2000 at most"},
		{"many", `{"picked":[1,1],"version":1}`, http.StatusBadRequest, "an option is picked twice"},
		{"ok", `{"picked":[0],"version":1}`, http.StatusBadRequest, "answered by OK, with no option picked"},
		{"done", `{"picked":[0],"version":1}`, http.StatusBadRequest, "is decided already"},
		{"one", `{"picked":[0],"version":1,"x":1}`, http.StatusBadRequest, "unknown"},
		{"none", `{"picked":[0],"version":1}`, http.StatusNotFound, "not found"},
	} {
		want(t, put(c.id, c.body), c.status, c.told)
	}
	got := e.do(t, http.MethodGet, "/api/pages/q/answers", "").Body.String()
	for _, part := range []string{`"id":"one"`, `"answer":{"picked":["b"],"text":"","at":"`, `"version":1,"stale":false}`, `"picked":["z","x"],"text":"corners too"`} {
		if !strings.Contains(got, part) {
			t.Errorf("answers %s, want %s in it", got, part)
		}
	}
	want(t, e.do(t, http.MethodDelete, "/api/pages/q/answers/one?version=2", "", "Origin", origin), http.StatusConflict, "")
	want(t, e.do(t, http.MethodDelete, "/api/pages/q/answers/one?version=x", "", "Origin", origin), http.StatusBadRequest, "version must be")
	want(t, e.do(t, http.MethodDelete, "/api/pages/q/answers/one?version=1", "", "Origin", origin), http.StatusNoContent, "")
	// Nothing left to remove is no mistake
	want(t, e.do(t, http.MethodDelete, "/api/pages/q/answers/one?version=1", "", "Origin", origin), http.StatusNoContent, "")
	want(t, e.do(t, http.MethodDelete, "/api/pages/q/queries/one?version=1", "", "Origin", origin), http.StatusNoContent, "")
	if got := e.do(t, http.MethodGet, "/api/pages/q/answers", "").Body.String(); !strings.Contains(got, `"id":"one","number":1,"question":"Pick one","options":["a","b"],"many":false,"recommend":"","shown":{"question":"Pick one","options":["a","b"]},"answer":null`) {
		t.Errorf("answers after the removal %s", got)
	}
}

// The answers are confirmed on the page's last version alone, once every question left to answer has an answer to it
// as it is, which the answers tell; a write to an answer takes the confirming away, and a version published since
// reads it as none, as does the setting that has the user tell.
func TestAnswersConfirmed(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	e.publish(t, "q", asking, nil)
	wait := func(on bool) {
		t.Helper()
		if _, err := store.New(e.root).SetSettings(store.SettingsEdit{WaitAnswers: &on}); err != nil {
			t.Fatal(err)
		}
	}
	wait(true)
	confirmed := func(what, want string) {
		t.Helper()
		if got := unseen(e.do(t, http.MethodGet, "/api/pages/q/answers", "").Body.String()); !strings.Contains(got, want) {
			t.Errorf("%s: answers %s, want %s in it", what, got, want)
		}
	}
	confirm := func(version string) *httptest.ResponseRecorder {
		t.Helper()
		return e.do(t, http.MethodPut, "/api/pages/q/confirmed", `{"version":`+version+`}`, "Origin", origin, "Content-Type", jsonType)
	}
	answer := func(version string, ids ...string) {
		t.Helper()
		for _, id := range ids {
			body := map[string]string{"one": `{"picked":[0],"version":` + version + `}`, "ok": `{"picked":[],"version":` + version + `}`, "many": `{"picked":[1],"version":` + version + `}`}[id]
			want(t, e.write(t, http.MethodPut, "/api/pages/q/answers/"+id, json.RawMessage(body)), http.StatusOK, "picked")
		}
	}
	confirmed("none yet", `{"version":1,"confirmed":false,"waitAnswers":true,"questions":`)
	want(t, confirm("2"), http.StatusConflict, "is at version 1 now, not 2")
	want(t, e.do(t, http.MethodPut, "/api/pages/none/confirmed", `{"version":1}`, "Origin", origin, "Content-Type", jsonType), http.StatusNotFound, "")
	answer("1", "one", "ok")
	want(t, confirm("1"), http.StatusBadRequest, `question "many" has no answer to it as it is`)
	confirmed("one left", `"confirmed":false,"waitAnswers":true,"questions":`)
	answer("1", "many")
	confirmed("every one answered", `"confirmed":false,"waitAnswers":true,"answered":true,`)
	want(t, confirm("1"), http.StatusNoContent, "")
	confirmed("confirmed, read by the pane alone", `"confirmed":true,"confirmedAt":"…","waitAnswers":true,"answered":true,`)
	var got ask.Page
	if err := json.Unmarshal(e.do(t, http.MethodGet, "/api/pages/q/answers", "").Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want(t, e.do(t, http.MethodPut, "/api/pages/q/answers-read", `{"version":1,"seen":"`+got.Seen+`"}`, "Origin", origin, "Content-Type", jsonType), http.StatusNoContent, "")
	confirmed("read by the agent", `"confirmed":true,"confirmedAt":"…","read":"read","readAt":"…","waitAnswers":true,"answered":true,`)
	want(t, e.do(t, http.MethodPut, "/api/pages/q/answers-read", `{"version":1,"seen":"x"}`, "Origin", origin, "Content-Type", jsonType), http.StatusBadRequest, "is not 64 lowercase hex digits")
	// Another option: the same answer written again in the same millisecond changes nothing, and stays confirmed.
	want(t, e.write(t, http.MethodPut, "/api/pages/q/answers/one", json.RawMessage(`{"picked":[1],"version":1}`)), http.StatusOK, "picked")
	confirmed("an answer since", `"confirmed":false`)
	want(t, confirm("1"), http.StatusNoContent, "")
	want(t, e.do(t, http.MethodDelete, "/api/pages/q/answers/one?version=1", "", "Origin", origin), http.StatusNoContent, "")
	confirmed("an answer removed since", `"confirmed":false,"waitAnswers":true,"questions":`)
	answer("1", "one")
	want(t, confirm("1"), http.StatusNoContent, "")
	e.publish(t, "q", strings.Replace(asking, "Pick one", "Pick one now", 1), nil)
	confirmed("a version since, an answer stale", `{"version":2,"confirmed":false,"waitAnswers":true,"questions":`)
	answer("2", "one")
	want(t, confirm("2"), http.StatusNoContent, "")
	wait(false)
	confirmed("the user tells, an answer given again since the agent read them", `{"version":2,"confirmed":false,"read":"changed","readAt":"…","answered":true,"questions":`)
}

// A publish keeps the answers, stale where their words changed. Those to a question the page no longer asks are shown
// nowhere and take no write, and come back with its id; another page of the slug reads none of the last one's.
func TestAnswersPublishedAgain(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	e.publish(t, "q", asking, nil)
	for id, body := range map[string]string{"one": `{"picked":[0],"version":1}`, "ok": `{"picked":[],"version":1}`} {
		want(t, e.write(t, http.MethodPut, "/api/pages/q/answers/"+id, json.RawMessage(body)), http.StatusOK, "picked")
	}
	file := filepath.Join(e.root, "q", "answers.json")
	// A file kept before the words of Other has no text: read as none.
	kept, err := os.ReadFile(file) //nolint:gosec // G304: the test's own store
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(kept), `"text": "",`) {
		t.Fatalf("answers.json %s", kept)
	}
	if err := os.WriteFile(file, []byte(strings.ReplaceAll(string(kept), `"text": "",`, "")), 0o600); err != nil { //nolint:gosec // G703: the test's own store
		t.Fatal(err)
	}
	if got := e.do(t, http.MethodGet, "/api/pages/q/answers", "").Body.String(); !strings.Contains(got, `"picked":["a"],"text":"",`) {
		t.Errorf("answers kept with no text %s", got)
	}
	e.publish(t, "q", strings.Replace(strings.Replace(asking, "Pick one", "Pick one now", 1), "{id: ok, question: Fine?}", "{question: Fine?}", 1), nil)
	got := e.do(t, http.MethodGet, "/api/pages/q/answers", "").Body.String()
	if !strings.Contains(got, `"version":2`) || !strings.Contains(got, `"version":1,"stale":true}`) || strings.Contains(got, `"ok"`) {
		t.Errorf("answers after the words changed and ok dropped %s", got)
	}
	want(t, e.write(t, http.MethodPut, "/api/pages/q/answers/ok", json.RawMessage(`{"picked":[],"version":2}`)), http.StatusNotFound, "")
	want(t, e.do(t, http.MethodDelete, "/api/pages/q/answers/ok?version=2", "", "Origin", origin), http.StatusNotFound, "")
	e.publish(t, "q", report, nil)
	e.publish(t, "q", asking, nil)
	if got := e.do(t, http.MethodGet, "/api/pages/q/answers", "").Body.String(); !strings.Contains(got, `"id":"ok"`) || !strings.Contains(got, `"version":1,"stale":false}`) {
		t.Errorf("answers with ok asked again %s", got)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatal(err)
	}
	// Of another page than the one the slug holds now: read as none, and a write starts it again.
	e.publish(t, "q", asking, nil)
	if err := os.WriteFile(file, []byte(`{"page":"other","answers":{"one":{"picked":["a"],"at":"2026-01-02T15:04:05Z","version":1,"asked":{"question":"Pick one","options":["a","b"],"many":false}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := e.do(t, http.MethodGet, "/api/pages/q/answers", "").Body.String(); strings.Contains(got, `"picked"`) {
		t.Errorf("answers of another page shown: %s", got)
	}
}

// answers.json that holds what no write makes is refused wherever it is read, a publish too, and left as it is.
func TestAnswersBroken(t *testing.T) {
	t.Parallel()

	const answer = `"at":"2026-01-02T15:04:05Z","version":1,"asked":{"question":"Pick one","options":["a","b"],"many":false}`
	for _, c := range []struct{ name, body, told string }{
		{"not JSON", `{`, "mend it by hand"},
		{"null", `null`, "it holds null"},
		{"a key unknown", `{"page":"x","answers":{},"more":1}`, "unknown"},
		{"no page", `{"answers":{}}`, "it names no page"},
		{"a null answer", `{"page":"x","answers":{"one":null}}`, "the answer to one has null"},
		{"an option not asked", `{"page":"x","answers":{"one":{"picked":["c"],` + answer + `}}}`, "an option picked that its question has not"},
		{"two of one", `{"page":"x","answers":{"one":{"picked":["a","b"],` + answer + `}}}`, "other than one option picked"},
		{"an option and words", `{"page":"x","answers":{"one":{"picked":["a"],"text":"but",` + answer + `}}}`, "other than one option picked or the words"},
		{"words untrimmed", `{"page":"x","answers":{"one":{"picked":[],"text":" black",` + answer + `}}}`, "words with blanks before or after them"},
		{"words too long", `{"page":"x","answers":{"one":{"picked":[],"text":"` + strings.Repeat("a", 2001) + `",` + answer + `}}}`, "words of more than 2000 characters"},
		{"no time", `{"page":"x","answers":{"one":{"picked":["a"],"at":"now","version":1,"asked":{"question":"q","options":["a"],"many":false}}}}`, "not one like 2026-01-02T15:04:05Z"},
		{"confirmed on no version", `{"page":"x","answers":{},"confirmed":{"version":0,"at":"2026-01-02T15:04:05Z"}}`, "confirmed has the version 0"},
		{"confirmed at no time", `{"page":"x","answers":{},"confirmed":{"version":1,"at":""}}`, "confirmed has the version 1 and the time"},
		{"read at no time", `{"page":"x","answers":{},"read":{"version":1,"at":"soon","seen":""}}`, `read has the version 1, the time \"soon\" and the mark \"\"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			e := newEnv(t)
			e.publish(t, "q", asking, nil)
			file := filepath.Join(e.root, "q", "answers.json")
			if err := os.WriteFile(file, []byte(c.body), 0o600); err != nil {
				t.Fatal(err)
			}
			want(t, e.do(t, http.MethodGet, "/api/pages/q/answers", "", "Accept", jsonType), http.StatusBadRequest, c.told)
			want(t, e.write(t, http.MethodPut, "/api/pages/q/answers/one", json.RawMessage(`{"picked":[0],"version":1}`)), http.StatusBadRequest, c.told)
			want(t, e.publish(t, "q", asking+"          - {id: two, question: Two?}\n", nil), http.StatusBadRequest, c.told)
			if b, err := os.ReadFile(file); err != nil || string(b) != c.body { //nolint:gosec // G304: the test's own store
				t.Errorf("answers.json now %q (%v)", b, err)
			}
			if got := e.do(t, http.MethodGet, "/api/pages/q/answers", "", "Accept", jsonType).Body.String(); strings.Contains(got, `"two"`) {
				t.Errorf("the publish refused was saved: %s", got)
			}
		})
	}
}

// An answer is stale where the words it answered changed alone: not for why, a rebuild or a theme. It moves with the
// page's slug, stays when a publish fails after it is read, and goes when another file replaces the page.
func TestAnswersKept(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	e.publish(t, "q", asking, nil)
	want(t, e.write(t, http.MethodPut, "/api/pages/q/answers/many", json.RawMessage(`{"picked":[0],"version":1}`)), http.StatusOK, "picked")
	want(t, e.write(t, http.MethodPut, "/api/pages/q/answers/ok", json.RawMessage(`{"picked":[],"version":1}`)), http.StatusOK, "picked")
	stale := func(slug, when string, many, ok bool) {
		t.Helper()
		var got struct {
			Questions []struct {
				ID     string `json:"id"`
				Answer *struct {
					Stale bool `json:"stale"`
				} `json:"answer"`
			} `json:"questions"`
		}
		if err := json.Unmarshal(e.do(t, http.MethodGet, "/api/pages/"+slug+"/answers", "").Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		for _, q := range got.Questions {
			if want := map[string]bool{"many": many, "ok": ok}; q.ID == "many" || q.ID == "ok" {
				if q.Answer == nil || q.Answer.Stale != want[q.ID] {
					t.Errorf("%s: answer to %s %+v, want stale %v", when, q.ID, q.Answer, want[q.ID])
				}
			}
		}
	}
	withWhy := strings.Replace(asking, "{id: ok, question: Fine?}", "{id: ok, question: Fine?, why: For the colors}", 1)
	e.publish(t, "q", withWhy, nil)
	stale("q", "why written", false, false)
	want(t, e.write(t, http.MethodPost, "/api/rebuild", json.RawMessage(`{}`)), http.StatusOK, "")
	want(t, e.write(t, http.MethodPut, "/api/pages/q/theme", server.ThemePick{Theme: "ink"}), http.StatusOK, "ink")
	stale("q", "rebuilt and of another theme", false, false)
	e.publish(t, "q", strings.Replace(withWhy, "many: true", "many: false", 1), nil)
	stale("q", "many changed", true, false)

	want(t, e.write(t, http.MethodPatch, "/api/pages/q", map[string]any{"slug": "r"}), http.StatusOK, `"slug":"r"`)
	stale("r", "renamed", true, false)

	// A save that fails after answers.json is read (versions/ a file) leaves it as it is.
	dir := filepath.Join(e.root, "r")
	before, err := os.ReadFile(filepath.Join(dir, "answers.json")) //nolint:gosec // G304: the test's own store
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dir, "versions")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "versions"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	slug := "r"
	if w := e.write(t, http.MethodPost, "/api/pages/data", server.Upload{File: "q.yaml", Source: []byte(report), Project: "p", Repo: "p", Place: "q.yaml", Slug: &slug}); w.Code < http.StatusBadRequest { //nolint:exhaustruct // the rest not given
		t.Fatalf("a save into versions/ a file: %d %s", w.Code, w.Body)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "answers.json")); err != nil || string(got) != string(before) { //nolint:gosec // G304: the test's own store
		t.Errorf("answers.json after a failed save %s (%v), before %s", got, err, before)
	}

	// Another file put in its place, of another page, removes them.
	if err := os.Remove(filepath.Join(dir, "versions")); err != nil {
		t.Fatal(err)
	}
	want(t, e.write(t, http.MethodPost, "/api/pages/data", server.Upload{File: "o.yaml", Source: []byte(asking), Project: "p", Repo: "p", Place: "o.yaml", Slug: &slug, Force: true}), http.StatusOK, `"slug":"r"`) //nolint:exhaustruct // the rest not given
	if _, err := os.Stat(filepath.Join(dir, "answers.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("answers.json of a page another file replaced: %v", err)
	}
}

// unseen is body without the mark of the answers, and its times as …: neither is checked by eye.
func unseen(body string) string {
	body = regexp.MustCompile(`,"(confirmedAt|readAt)":"[^"]+"`).ReplaceAllString(body, `,"$1":"…"`)
	return regexp.MustCompile(`,"seen":"[0-9a-f]{64}"`).ReplaceAllString(body, "")
}

// A comment goes on a place of the page's table, read first by GET place, and is answered with the answers; the
// agent's reply goes to it, and the reader deletes it on the last version.
func TestCommentsAPI(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	e.publish(t, "c", report, nil)
	const at = "#/sections/0/parts/0/text"
	place := "/api/pages/c/place?pointer=" + url.QueryEscape(at)
	want(t, e.do(t, http.MethodGet, place, ""), http.StatusOK, `{"head":"x","line":7}`)
	want(t, e.do(t, http.MethodGet, "/api/pages/c/place?pointer=%23%2Fsections", ""), http.StatusNotFound, "not found")
	want(t, e.do(t, http.MethodGet, "/api/pages/none/place?pointer=%23", ""), http.StatusNotFound, "not found")
	want(t, e.write(t, http.MethodPost, "/api/pages/c/comments", server.Commented{Pointer: at, Text: "Why x?", Version: 1}),
		http.StatusOK, `"id":"c.1","pointer":"#/sections/0/parts/0/text","line":7,"head":"x","text":"Why x?"`)
	want(t, e.write(t, http.MethodPost, "/api/pages/c/comments", server.Commented{Pointer: "#/sections", Text: "a", Version: 1}),
		http.StatusBadRequest, `page c has no place`)
	want(t, e.write(t, http.MethodPost, "/api/pages/c/comments", server.Commented{Pointer: at, Text: "a", Version: 2}),
		http.StatusConflict, "version 1 now, not 2: read its comments again")
	want(t, e.write(t, http.MethodPut, "/api/pages/c/comments/c.1/reply", server.Said{Text: "Because.", Version: 1}),
		http.StatusOK, `"reply":"Because."`)
	want(t, e.write(t, http.MethodPut, "/api/pages/c/comments/c.2/reply", server.Said{Text: "a", Version: 1}),
		http.StatusNotFound, "not found")
	want(t, e.do(t, http.MethodGet, "/api/pages/c/answers", ""), http.StatusOK, `"comments":[{"id":"c.1"`)
	want(t, e.do(t, http.MethodDelete, "/api/pages/c/comments/c.1?version=1", "", "Origin", origin), http.StatusNoContent, "")
	want(t, e.do(t, http.MethodGet, "/api/pages/c/answers", ""), http.StatusOK, `"comments":[],"commentable":"yes"`)
}
