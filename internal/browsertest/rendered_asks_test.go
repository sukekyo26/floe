package browsertest_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/accessibility"
	"github.com/chromedp/chromedp"

	"floe/internal/kit"
)

// TestRenderedAsksHead reads the count of questions at the head of a handoff: of those still to decide, in the warning's colour
// only while there is one, with the link to the section as long as the section stands.
func TestRenderedAsksHead(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	for _, c := range []struct{ asks, want string }{
		{"asks:\n  - { question: a, decided: x }\n  - { question: b, options: [x, y], decided: y }\n", "0 link"},
		{"asks:\n  - { question: a, decided: x }\n  - { question: b }\n", "1 link hot"},
		{"", "0"},
	} {
		page := "template: handoff\nlang: en\ntitle: Head\ndate: 2030-01-01\n" + c.asks
		s.floe(t, "publish", s.write(t, "head.yaml", page), "--slug", "head", "--force")
		s.b.navigate("/a/head/?raw")
		got := s.b.eval(`(() => {
  const li = document.querySelectorAll('.counts li')[2];
  return li.querySelector('b').textContent + (li.querySelector('a[href="#asks"]') ? ' link' : '') + (li.matches('.hot[data-floe-tone=warn]') ? ' hot' : '');
})()`)
		if got != c.want {
			t.Errorf("asks %q: %q; want %q", c.asks, got, c.want)
		}
	}
}

// TestRenderedAsksMark reads a question decided as a screen reader is given it: its pill by the word for it, in a question with no
// option to bear a word too.
func TestRenderedAsksMark(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	const page = "template: report\nlang: en\ntitle: Mark\nsections:\n  - heading: Mark\n    parts:\n      - asks:\n" +
		"          - { question: q, decided: done }\n          - { question: r }\n"
	s.floe(t, "publish", s.write(t, "mark.yaml", page), "--slug", "mark")
	s.b.navigate("/a/mark/?raw")
	tree, err := chromedp.Call(s.b.ctx, accessibility.GetFullAXTree, accessibility.GetFullAXTreeParams{})
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, n := range tree.Nodes {
		if n.Ignored || n.Name == nil {
			continue
		}
		var name string
		if json.Unmarshal(n.Name.Value, &name) == nil {
			counts[strings.TrimSpace(name)]++
		}
	}
	if counts["Answered"] == 0 {
		t.Errorf("read: Answered %d times; want the word", counts["Answered"])
	}
}

// TestRenderedAsksPills measures the pills beside an option's words, in every theme and as wide as a phone: their middles level, but for a pill folded under the words; a question's pill Answered at the right, clear of a long title.
func TestRenderedAsksPills(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	k, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	_, _, themes, _ := k.Names()
	asks := "template: report\nlang: en\ntitle: Pills\nsections:\n  - heading: Pills\n    parts:\n      - asks:\n" +
		"          - { question: q, options: [a, 'b `c`'], recommend: 'b `c`', decided: 'b `c`' }\n" +
		"          - { question: " + strings.Repeat("a question long enough to fold ", 12) + ", decided: done }\n"
	defer s.b.unsize()
	for _, theme := range themes {
		s.floe(t, "publish", s.write(t, "pills.yaml", asks), "--slug", "pills-"+theme, "--theme", theme)
		for _, w := range []int64{1000, 390} {
			s.b.size(w, 800, false)
			s.b.navigate("/a/pills-" + theme + "/?raw")
			got := s.b.eval(`(() => {
  const middle = (e) => { const r = e.getBoundingClientRect(); return r.top + r.height / 2; };
  const pills = [...document.querySelectorAll('[data-floe-part=asks] .choices [data-floe-part=cell]')];
  if (pills.length !== 2) return pills.length + ' pills';
  const answered = document.querySelectorAll('[data-floe-part=asks] .answered');
  if (answered.length !== 2) return answered.length + ' pills Answered';
  for (const c of answered) {
    const title = c.previousElementSibling.getBoundingClientRect(), r = c.getBoundingClientRect(), card = c.closest('.card');
    const right = card.getBoundingClientRect().right - parseFloat(getComputedStyle(card).paddingRight) - parseFloat(getComputedStyle(card).borderRightWidth);
    if (r.left < title.right) return 'Answered stands over the title';
    if (Math.abs(r.right - right) > 1.5) return 'Answered stands ' + (right - r.right) + ' px off the right';
  }
  const beside = pills.filter((p) => p.getBoundingClientRect().top < p.parentElement.firstElementChild.getBoundingClientRect().bottom);
  const off = beside.map((p) => middle(p) - middle(p.parentElement.firstElementChild)).filter((d) => Math.abs(d) > 0.75);
  return off.length ? 'a pill stands off the words by ' + off.join(' ') : '';
})()`)
			if got != "" {
				t.Errorf("%s at %d px: %s", theme, w, got)
			}
		}
	}
}
