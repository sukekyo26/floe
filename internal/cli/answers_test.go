package cli_test

import (
	"encoding/json"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"floe/internal/ask"
	"floe/internal/cli"
	"floe/internal/servetest"
)

// floe answers prints the page's questions as JSON, indented, with the slug and without the words the management page
// shows, each with a null answer before any, then with what was answered, the words under Another answer too; a slug of no page
// is refused in the CLI's words.
func TestAnswers(t *testing.T) {
	t.Parallel()

	env, home := served(t)
	src := "lang: en\ntemplate: report\ntitle: T\nsections:\n  - parts:\n      - asks:\n" +
		"          - {id: pick, question: 'Pick **one**', options: [a, b], many: true, recommend: a}\n" +
		"          - {id: day, question: Which day?, decided: Sunday}\n"
	if err := os.WriteFile(filepath.Join(home, "q.yaml"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := runIn(home, env, "publish", "q.yaml", "--slug", "q"); code != 0 {
		t.Fatalf("publish = %d, %q, %q", code, out, errs)
	}
	const want = `{
  "slug": "q",
  "version": 1,
  "confirmed": false,
  "questions": [
    {
      "id": "pick",
      "number": 1,
      "question": "Pick **one**",
      "options": [
        "a",
        "b"
      ],
      "many": true,
      "recommend": "a",
      "answer": null
    },
    {
      "id": "day",
      "number": 2,
      "question": "Which day?",
      "options": [],
      "many": false,
      "recommend": "",
      "decided": "Sunday",
      "answer": null
    }
  ],
  "comments": [],
  "commentable": "yes"
}
`
	if code, out, errs := runIn(home, env, "answers", "q"); code != 0 || out != want {
		t.Errorf("floe answers = %d, %q, %q, want\n%s", code, out, errs, want)
	}
	url := "http://127.0.0.1:" + env["FLOE_PORT"]
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, url+"/api/pages/q/answers/pick",
		strings.NewReader(`{"picked":[1],"text":"and c","version":1}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", url)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.Body.Close() != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("answer pick: %v, %v", res, err)
	}
	answered := "\"answer\": {\n        \"picked\": [\n          \"b\"\n        ],\n        \"text\": \"and c\",\n"
	if code, out, errs := runIn(home, env, "answers", "q"); code != 0 || !strings.Contains(out, answered) {
		t.Errorf("floe answers once answered = %d, %q, %q, want %q in it", code, out, errs, answered)
	}
	if code, out, errs := runIn(home, env, "answers", "none"); code == 0 || errs != "floe: no page \"none\" (see floe list)\n" {
		t.Errorf("floe answers none = %d, %q, %q", code, out, errs)
	}
}

// floe answers --wait prints the answers once the reader confirms them on the page's last version, at once when they are
// confirmed already or nothing is left to answer; past --timeout, it prints those so far and ends with 3, and while
// Waiting for answers is You tell, with 4. A page removed while it waits and a settings.json it cannot
// read are refused.
func TestAnswersWait(t *testing.T) {
	cli.SetAnswersWait()
	t.Parallel()

	s := servetest.Start(t, nil)
	env, home := s.Env, filepath.Join(s.Dir, "home")
	publish := func(questions string) {
		t.Helper()
		src := "lang: en\ntemplate: report\ntitle: T\nsections:\n  - parts:\n      - asks:\n" + questions
		if err := os.WriteFile(filepath.Join(home, "q.yaml"), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		if code, out, errs := runIn(home, env, "publish", "q.yaml", "--slug", "q"); code != 0 {
			t.Fatalf("publish = %d, %q, %q", code, out, errs)
		}
	}
	var write func(method, path, body string)
	put := func(path, body string) {
		t.Helper()
		write(http.MethodPut, path, body)
	}
	write = func(method, path, body string) {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), method, s.Base+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", s.Base)
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(res.Body) //nolint:errcheck // told by the status
		_ = res.Body.Close()
		if res.StatusCode >= http.StatusMultipleChoices {
			t.Fatalf("%s %s: %d %s", method, path, res.StatusCode, b)
		}
	}
	// settings writes Waiting for answers as the management page does: a floe answers --wait reading meanwhile reads it
	// whole, as os.WriteFile, which empties the file first, does not
	settings := func(wait bool) {
		t.Helper()
		put("/api/settings", `{"waitAnswers":`+strconv.FormatBool(wait)+`}`)
	}
	// read is what the server tells of floe answers' read of the answers
	read := func() string {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, s.Base+"/api/pages/q/answers", nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close() //nolint:errcheck // a read's
		b, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		var got ask.Page
		if err = json.Unmarshal(b, &got); err != nil {
			t.Fatal(err)
		}
		return got.Read
	}
	type ran struct {
		code      int
		out, errs string
	}
	run := func(args ...string) ran {
		code, out, errs := runIn(home, env, append([]string{"answers", "q"}, args...)...)
		return ran{code, out, errs}
	}
	// A proxy in front of the server counts the reads of the answers, so that a write while it waits comes after its
	// first read again
	target, err := url.Parse(s.Base)
	if err != nil {
		t.Fatal(err)
	}
	var reads atomic.Int64
	proxy := httptest.NewServer(&httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		if strings.HasSuffix(r.In.URL.Path, "/answers") {
			reads.Add(1)
		}
		r.SetURL(target)
		// A write's Origin is the proxy's: the server takes its own alone
		if r.Out.Header.Get("Origin") != "" {
			r.Out.Header.Set("Origin", s.Base)
		}
	}})
	t.Cleanup(proxy.Close)
	viaProxy := maps.Clone(env)
	viaProxy["FLOE_PORT"] = strconv.Itoa(proxy.Listener.Addr().(*net.TCPAddr).Port) //nolint:forcetypeassert,errcheck // a TCP listener's
	// later runs floe answers through the proxy, given back once it has read the answers again while it waits
	later := func(args ...string) <-chan ran {
		done := make(chan ran, 1)
		before := reads.Load()
		go func() {
			code, out, errs := runIn(home, viaProxy, append([]string{"answers", "q"}, args...)...)
			done <- ran{code, out, errs}
		}()
		for end := time.Now().Add(10 * time.Second); reads.Load() < before+2; time.Sleep(5 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatal("floe answers --wait did not read the answers again")
			}
		}
		return done
	}
	check := func(what string, got ran, code int, out, errs string) {
		t.Helper()
		// The keys the management page alone reads
		dropped := []string{"waitAnswers", `"answered"`, `"seen"`, `"confirmedAt"`, `"readAt"`, `"read":`}
		leaked := slices.ContainsFunc(dropped, func(k string) bool { return strings.Contains(got.out, k) })
		if got.code != code || !strings.Contains(got.out, out) || !strings.Contains(got.errs, errs) || leaked {
			t.Errorf("%s: floe answers = %d, %q, %q", what, got.code, got.out, got.errs)
		}
	}
	const pick = "          - {id: pick, question: Pick, options: [a, b]}\n"
	const day = "          - {id: day, question: Which day?, decided: Sunday}\n"

	publish(pick + day)
	check("--timeout alone", run("--timeout", "1s"), 2, "", "give --timeout with --wait only")
	check("the user tells", run("--wait"), 4, `"confirmed": false`, "Waiting for answers is set to You tell in the management page's settings")
	settings(true)
	put("/api/pages/q/answers/pick", `{"picked":[0],"version":1}`)
	check("answered, not confirmed, past --timeout", run("--wait", "--timeout", "100ms"), 3, `"picked": [`, "the answers are not confirmed yet after 100ms")
	waiting := later("--wait", "--timeout", "1m")
	if got := read(); got != "" {
		t.Errorf("read %q before the answers are confirmed", got)
	}
	put("/api/pages/q/confirmed", `{"version":1}`)
	check("confirmed while it waits", <-waiting, 0, `"confirmed": true`, "")
	if got := read(); got != ask.Read {
		t.Errorf("the answers confirmed printed, read %q", got)
	}
	check("confirmed before", run("--wait"), 0, `"confirmed": true`, "")
	publish(pick + "          - {id: day, question: Which day?, decided: Monday}\n")
	check("a version since", run("--wait", "--timeout", "100ms"), 3, `"confirmed": false`, "not confirmed yet")
	waiting = later("--wait", "--timeout", "0")
	settings(false)
	check("the settings changed while it waits", <-waiting, 4, `"confirmed": false`, "stop here")
	if got := read(); got != ask.Read {
		t.Errorf("the answers printed while the user tells, read %q", got)
	}
	// Broken, which the API refuses to write; nothing reads it meanwhile
	if err := os.WriteFile(filepath.Join(env["FLOE_DIR"], "settings.json"), []byte(`{"waitAnswers":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	check("a broken settings.json", run("--wait"), 1, "", "settings.json: ")
	settings(true)
	publish(day)
	check("nothing to answer", run("--wait"), 0, `"confirmed": false`, "")
	settings(false)
	check("nothing to answer while the user tells", run("--wait"), 0, `"confirmed": false`, "")
	settings(true)
	publish(pick + "          - {id: two, question: Two, options: [c, d]}\n") // version 4
	waiting = later("--wait", "--timeout", "1m")
	put("/api/pages/q/queries/pick", `{"text":"What is a?","version":4}`)
	check("asked back while it waits", <-waiting, 5, `"text": "What is a?"`, "asked back or commented on the page q and waits for your reply")
	settings(false)
	check("asked back while the user tells", run("--wait"), 4, `"query": {`, "stop here")
	settings(true)
	check("--reply without words", run("--reply", "pick"), 2, "", "--reply takes the id of a question")
	check("words without --reply", run("a"), 2, "", "--reply takes the id of a question")
	check("--reply with --wait", run("--wait", "--reply", "pick", "a"), 2, "", "--reply takes the id of a question")
	check("a reply to no query", run("--reply", "two", "a"), 1, "", `has not asked back on question "two"`)
	check("words not quoted", run("--reply", "pick", "It", "is", "first"), 2, "", "in quotes, as one argument")
	check("a reply to no question", run("--reply", "nope", "a"), 1, "", `page q asks no question "nope": read floe answers q`)
	check("words of a - after --", run("--reply", "pick", "--", "-1 is bad"), 0, `"reply": "-1 is bad"`, "")
	check("replied", run("--reply", "pick", "It is the first"), 0, `"reply": "It is the first"`, "")
	put("/api/pages/q/queries/two", `{"text":"And c?","version":4}`)
	check("another question asked back", run("--wait", "--timeout", "5s"), 5, `"text": "And c?"`, "asked back")
	check("both replied", run("--reply", "two", "The third"), 0, `"reply": "The third"`, "")
	check("replies waited on no more", run("--wait", "--timeout", "100ms"), 3, `"reply": "It is the first"`, "not confirmed yet")
	publish(day) // version 5, nothing to answer
	write(http.MethodPost, "/api/pages/q/comments", `{"pointer":"#/sections/0/parts/0/asks","text":"Why Sunday?","version":5}`)
	check("a comment on a page of no question", run("--wait", "--timeout", "5s"), 5, `"text": "Why Sunday?"`, "commented")
	settings(false)
	check("a comment while the user tells", run("--wait"), 4, `"id": "c.1"`, "stop here")
	settings(true)
	check("a reply to no comment", run("--reply", "c.9", "a"), 1, "", `page q has no comment "c.9"`)
	check("a comment replied", run("--reply", "c.1", "Ask the team"), 0, `"reply": "Ask the team"`, "")
	check("a comment replied waited on no more", run("--wait"), 0, `"id": "c.1"`, "")
	publish(pick)
	waiting = later("--wait", "--timeout", "1m")
	if code, out, errs := runIn(home, env, "rm", "q"); code != 0 {
		t.Fatalf("rm = %d, %q, %q", code, out, errs)
	}
	check("the page removed while it waits", <-waiting, 1, "", `no page "q"`)
}
