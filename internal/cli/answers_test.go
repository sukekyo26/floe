package cli_test

import (
	"os"
	"path/filepath"
	"testing"
)

// floe answers prints the page's questions as JSON, indented, with the slug and without the words the management page
// shows, each with a null answer before any; a slug of no page is refused in the CLI's words.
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
	if code, out, errs := runIn(home, env, "answers", "none"); code == 0 || errs != "floe: no page \"none\" (see floe list)\n" {
		t.Errorf("floe answers none = %d, %q, %q", code, out, errs)
	}
}
