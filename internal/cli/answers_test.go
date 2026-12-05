package cli_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
      "recommended": [
        "a"
      ],
      "answer": null
    },
    {
      "id": "day",
      "number": 2,
      "question": "Which day?",
      "options": [],
      "many": false,
      "recommended": [],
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
