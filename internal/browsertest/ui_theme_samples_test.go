package browsertest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestUIThemeSamplesKept says that the theme choice keeps its cards, closed too: opened again, of the settings or of
// another page, its samples are the same frames, asked for no more, and shrunk to their cards still; that while the
// opening reads, no card is checked and none can be chosen, the last opening's choice not shown; that each opening
// checks its own page's theme; and that one's own theme added or taken away draws the cards anew, none left of a theme
// gone.
func TestUIThemeSamplesKept(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	b := s.b
	s.floe(t, "publish", s.write(t, "p.yaml", "template: report\nlang: en\ntitle: P\ntheme: ink\n"))
	s.floe(t, "publish", s.write(t, "q.yaml", "template: report\nlang: en\ntitle: Q\ntheme: washi\n"))
	b.size(1440, 900, false)
	defer b.unsize()
	b.navigate("/")
	b.until("the rows", "document.querySelector('#list li[data-slug=q] [data-testid=more]')")
	// The reads of the themes wait for window.release while window.holding is set
	b.eval(`window.realFetch ??= window.fetch; window.fetch = (u, i) => (window.holding && new URL(u, location.href).pathname === '/api/themes'
		? new Promise((go) => { window.release = () => { window.holding = false; go(window.realFetch(u, i)); }; })
		: window.realFetch(u, i))`)
	const shrunkCards = "(() => { const shots = [...document.querySelectorAll('#theme-grid [data-testid=sample-shot]')];" +
		" return shots.length > 0 && shots.every((s) => Math.abs(Number(s.style.getPropertyValue('--shrink')) - s.getBoundingClientRect().width / 900) < 0.01); })()"
	settingsThemes := func() {
		t.Helper()
		b.eval("document.getElementById('settings-open').click()")
		b.until("the settings", "document.getElementById('settings').open")
		b.eval("document.querySelector('[data-testid=settings-item][data-panel=theme]').click()")
	}
	checked := "String(document.querySelector('#theme-grid input:checked')?.value)"
	read := func(what string) string {
		t.Helper()
		b.until("the themes read: "+what, "document.querySelector('#theme-grid input:checked') !== null")
		b.until("the samples shrunk", shrunkCards)
		return what + " " + b.eval(checked)
	}
	// kept marks the frames and the samples asked so far; still says whether the frames are the ones marked, and how
	// many samples asked since the mark (by start, as the entries are ordered) were asked before
	const kept = "window.marked = [...document.querySelectorAll('#theme-grid iframe')]; " +
		"window.askedSoFar = performance.getEntriesByType('resource').filter((e) => e.name.includes('/sample')).map((e) => e.name); " +
		"window.markedAt = performance.now(); true"
	const still = "(() => { const now = [...document.querySelectorAll('#theme-grid iframe')]; " +
		"const same = now.length > 0 && now.length === window.marked.length && now.every((f, i) => f === window.marked[i]); " +
		"const again = performance.getEntriesByType('resource').filter((e) => e.name.includes('/sample') && e.startTime > window.markedAt && window.askedSoFar.includes(e.name)).length; " +
		"return 'same ' + same + ', asked again ' + again; })()"
	const cardNames = "[...document.querySelectorAll('#theme-grid input')].map((i) => i.value).filter((v) => v === 'mine').length"

	out := make([]string, 0, 16)
	settingsThemes()
	out = append(out, read("settings"))
	// The cards of the first opening, as many as the themes there are
	b.eval("window.cards = document.querySelectorAll('#theme-grid iframe').length; true")
	b.eval(kept)
	closeSettings(b)
	// Opened again, its read held: the cards kept, none checked, none to be chosen
	b.eval("window.holding = true")
	settingsThemes()
	b.until("the read asked", "typeof window.release === 'function' && window.holding")
	// A card pressed meanwhile is not chosen: it is of the last read, its theme perhaps gone since
	b.eval("document.querySelector('#theme-grid input[value=ink]').closest('label').click(); true")
	out = append(out, b.eval("'held ' + "+checked+" + ' ' + document.getElementById('theme-choose').disabled + ' ' + (document.querySelectorAll('#theme-grid iframe').length === window.cards)"))
	b.eval("window.release()")
	out = append(out, read("settings again"), b.eval(still))
	closeSettings(b)
	// A page's themes, then another page's: the same frames, each checking its page's theme
	openPageThemes(b, "p")
	out = append(out, read("p"), b.eval(still))
	closeSettings(b)
	openPageThemes(b, "q")
	out = append(out, read("q"), b.eval(still))
	closeSettings(b)

	// One's own theme added: drawn anew, its card there; taken away: drawn anew, none left of it
	mine := filepath.Join(s.Dir, "themes", "mine")
	if err := os.MkdirAll(mine, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mine, "palette.css"), []byte(":scope { --accent: #123456; }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	settingsThemes()
	b.until("the card of mine", cardNames+" === 1")
	out = append(out, read("mine added"), strings.Split(b.eval(still), ", asked again")[0])
	b.eval(kept)
	closeSettings(b)
	if err := os.RemoveAll(mine); err != nil {
		t.Fatal(err)
	}
	settingsThemes()
	b.until("no card of mine", cardNames+" === 0")
	out = append(out, read("mine gone"), strings.Split(b.eval(still), ", asked again")[0])
	b.eval("window.fetch = window.realFetch")

	check(t, "theme samples kept", out, strings.Join([]string{
		"settings default",
		"held undefined true true",
		"settings again default", "same true, asked again 0",
		"p ink", "same true, asked again 0",
		"q washi", "same true, asked again 0",
		"mine added default", "same false",
		"mine gone default", "same false",
	}, "|"))
}
