package cli_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"floe/internal/cli"
	"floe/internal/servetest"
)

// floe answers prints the page's questions as JSON, indented, with the slug and without the words the management page
// shows, each with a null answer before any, then with what was answered, the words under Other too; a slug of no page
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
      "recommended": "a",
      "answer": null
    },
    {
      "id": "day",
      "number": 2,
      "question": "Which day?",
      "options": [],
      "many": false,
      "recommended": "",
      "decided": "Sunday",
      "answer": null
    }
  ]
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

// floe answers --wait prints the answers once every question without decided has one that is not stale, at once when
// they all have; past --timeout, it prints those so far and ends with 3, and while the settings have the user tell when
// they answered, with 4. A page removed while it waits and a settings.json it cannot read are refused.
func TestAnswersWait(t *testing.T) {
	cli.SetAnswersWait(10*time.Millisecond, 300*time.Millisecond)
	t.Parallel()

	s := servetest.Start(t, nil)
	env, home := s.Env, filepath.Join(s.Dir, "home")
	publish := func(options string) {
		t.Helper()
		src := "lang: en\ntemplate: report\ntitle: T\nsections:\n  - parts:\n      - asks:\n" +
			"          - {id: pick, question: Pick, options: [" + options + "]}\n" +
			"          - {id: day, question: Which day?, decided: Sunday}\n"
		if err := os.WriteFile(filepath.Join(home, "q.yaml"), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		if code, out, errs := runIn(home, env, "publish", "q.yaml", "--slug", "q"); code != 0 {
			t.Fatalf("publish = %d, %q, %q", code, out, errs)
		}
	}
	settings := func(text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(env["FLOE_DIR"], "settings.json"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	answer := func(version int) {
		t.Helper()
		body := strings.NewReader(`{"picked":[0],"version":` + strconv.Itoa(version) + `}`)
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, s.Base+"/api/pages/q/answers/pick", body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", s.Base)
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("PUT the answer: %d", res.StatusCode)
		}
	}
	type ran struct {
		code      int
		out, errs string
	}
	run := func(args ...string) ran {
		code, out, errs := runIn(home, env, append([]string{"answers", "q"}, args...)...)
		return ran{code, out, errs}
	}
	later := func(args ...string) <-chan ran {
		done := make(chan ran, 1)
		go func() { done <- run(args...) }()
		return done
	}
	check := func(what string, got ran, code int, out, errs string) {
		t.Helper()
		if got.code != code || !strings.Contains(got.out, out) || !strings.Contains(got.errs, errs) {
			t.Errorf("%s: floe answers = %d, %q, %q", what, got.code, got.out, got.errs)
		}
	}

	publish("a, b")
	check("--timeout alone", run("--timeout", "1s"), 2, "", "give --timeout with --wait only")
	check("the user tells", run("--wait"), 4, `"answer": null`, "the management page's settings have the user tell you")
	settings(`{"waitAnswers":true}`)
	check("past --timeout", run("--wait", "--timeout", "100ms"), 3, `"answer": null`, "1 questions are not answered yet after 100ms")
	waiting := later("--wait", "--timeout", "1m")
	answer(1)
	check("answered while it waits", <-waiting, 0, `"picked": [`, "")
	check("answered before", run("--wait"), 0, `"picked": [`, "")
	publish("a, c")
	check("a stale answer", run("--wait", "--timeout", "100ms"), 3, `"stale": true`, "1 questions are not answered yet")
	waiting = later("--wait", "--timeout", "0")
	settings(`{}`)
	check("the settings changed while it waits", <-waiting, 4, `"stale": true`, "stop here")
	settings(`{"waitAnswers":1}`)
	check("a broken settings.json", run("--wait"), 1, "", "settings.json: ")
	settings(`{"waitAnswers":true}`)
	waiting = later("--wait", "--timeout", "1m")
	if code, out, errs := runIn(home, env, "rm", "q"); code != 0 {
		t.Fatalf("rm = %d, %q, %q", code, out, errs)
	}
	check("the page removed while it waits", <-waiting, 1, "", `no page "q"`)

}
