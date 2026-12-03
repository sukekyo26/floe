package diagram_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"floe/internal/icons"
)

// A logo its set gives a colour is drawn in it when it has no tone (class "icon brand" and --brand), in its tone when
// it has one, wherever it is placed and however often; an icon without a colour keeps the text's. Each <use> holds
// one class: a second would be passed over by the browser.
func TestIconBrandColour(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "simple-icons")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	logo := `<svg role="img" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><path d="M0 0h24v24H0z"/></svg>`
	for name, b := range map[string]string{
		"index.json": `{"version": "16.39.0", "sources": [], "icons": {"github": {"category": "", "colour": "181717"},` +
			` "datadog": {"category": "", "colour": "632CA6"}, "plain": {"category": ""}}}`,
		"github.svg": logo, "datadog.svg": logo, "plain.svg": logo,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(b), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, mistakes := draw(t, `title: t
parts:
  - icon: { name: a, x: 0, y: 0, icon: simple-icons/github }
  - icon: { name: b, x: 100, y: 0, icon: simple-icons/github, tone: good }
  - icon: { name: c, x: 200, y: 0, icon: simple-icons/github }
  - icon: { name: d, x: 300, y: 0, icon: lucide/database }
  - icon: { name: e, x: 400, y: 0, icon: simple-icons/plain }
  - frame: { x: 10, y: 200, w: 200, h: 100, icon: simple-icons/datadog }
`, drawWith("en", icons.New(filepath.Dir(dir), false, "")))
	if mistakes != "" {
		t.Fatalf("told %s", mistakes)
	}
	want := map[string][]html.Attribute{
		"0,0":   {{Key: "class", Val: "icon brand"}, {Key: "style", Val: "--brand: #181717"}},
		"100,0": {{Key: "class", Val: "icon"}, {Key: "data-floe-tone", Val: "good"}},
		"200,0": {{Key: "class", Val: "icon brand"}, {Key: "style", Val: "--brand: #181717"}},
		"300,0": {{Key: "class", Val: "icon"}},
		"400,0": {{Key: "class", Val: "icon"}},
		"9,199": {{Key: "class", Val: "icon brand"}, {Key: "style", Val: "--brand: #632CA6"}},
	}
	got := map[string][]html.Attribute{}
	z := html.NewTokenizer(strings.NewReader(out))
	for tt := z.Next(); tt != html.ErrorToken; tt = z.Next() {
		tok := z.Token()
		if tok.Data != "use" {
			continue
		}
		var at []string
		var rest []html.Attribute
		for _, a := range tok.Attr {
			switch a.Key {
			case "x", "y":
				at = append(at, a.Val)
			case "href":
			default:
				rest = append(rest, html.Attribute{Key: a.Key, Val: a.Val})
			}
		}
		got[strings.Join(at, ",")] = rest
	}
	for at, w := range want {
		if g := got[at]; !slices.Equal(g, w) {
			t.Errorf("the <use> at %s holds %v, want %v", at, g, w)
		}
	}
	if len(got) != len(want) {
		t.Errorf("%d <use>, want %d:\n%s", len(got), len(want), out)
	}
}
