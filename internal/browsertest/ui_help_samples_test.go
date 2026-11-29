package browsertest_test

import (
	"strings"
	"testing"
)

// shrunk says of the samples of a section whether each is shrunk to its width (900px drawn), to a hundredth, as the
// section shows them: none left at the size it has before it is watched.
func shrunk(section string) string {
	return "(() => { const shots = [...document.querySelectorAll('#help-" + section + " [data-testid=sample-shot]')];" +
		" return shots.length > 0 && shots.every((s) => Math.abs(Number(s.style.getPropertyValue('--shrink')) - s.getBoundingClientRect().width / 900) < 0.01); })()"
}

// flowShown says whether the help's flow of how a page is made is whole in sight in the help's body, as it opens.
const flowShown = `(() => { const f = document.querySelector('#help-floe [data-testid=help-flow]').getBoundingClientRect();
	const p = document.querySelector('[data-testid=help-panels]').getBoundingClientRect();
	return f.height > 0 && f.top >= p.top && f.bottom <= p.bottom && f.left >= p.left && f.right <= p.right; })()`

// TestUIHelpSamples says that the flow of how a page is made is whole in sight as the help opens, wide and narrow; that
// the samples of the templates, the themes and the parts are shrunk to their cards in whichever section is chosen, 3
// across the wide help as the themes modal's grid falls beside its contents; that a section is not drawn until it is
// first chosen, and kept, closed too: back on it or opened again, its samples are the same frames, asked for no more,
// and shrunk to their cards still, until the theme of new pages changes, which draws the templates' anew and keeps the
// themes'; that html, no part, has none; and that a search of an icon set shows the icons found,
// how many of how many, and the server's words when there are none.
func TestUIHelpSamples(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	b := s.b
	b.size(1440, 900, false)
	defer b.unsize()
	out := make([]string, 0, 8)
	b.navigate("/")
	b.until("the page's script", "document.documentElement.hasAttribute('data-loads-begun') && document.readyState === 'complete'")
	b.eval("document.getElementById('keys-open').click()")
	b.until("the help", "document.getElementById('keys').open")
	out = append(out, b.settled(flowShown))
	choose := func(section string) {
		t.Helper()
		b.eval("document.querySelector('#keys [data-help=" + section + "]').click()")
		b.until("the section "+section, "document.getElementById('help-"+section+"').offsetParent !== null")
	}

	// No section drawn before it is first chosen
	out = append(out, b.eval("document.querySelectorAll('#help-templates iframe, #help-themes iframe, #help-parts iframe').length"))
	// Each section's samples are shrunk to their cards, the second chosen after the first as well
	for _, section := range []string{"templates", "themes", "parts"} {
		choose(section)
		b.until("the samples of "+section, shrunk(section))
		out = append(out, section+" "+b.eval("document.querySelector('#help-"+section+" [data-testid=sample-larger]').target + ' ' + "+
			"getComputedStyle(document.querySelector('#help-"+section+" ul')).gridTemplateColumns.split(' ').length"))
	}
	// kept marks the frames of the templates and the themes and the samples asked so far; still says whether each list's
	// frames are the ones marked, and how many samples asked since the mark (by start, as the entries are ordered) were
	// asked before
	const kept = "window.marked = { templates: [...document.querySelectorAll('#help-templates iframe')], " +
		"themes: [...document.querySelectorAll('#help-themes iframe')] }; " +
		"window.askedSoFar = performance.getEntriesByType('resource').filter((e) => e.name.includes('/sample')).map((e) => e.name); " +
		"window.markedAt = performance.now(); true"
	const still = "(() => { const same = (s) => { const now = [...document.querySelectorAll('#help-' + s + ' iframe')]; " +
		"return now.length > 0 && now.length === window.marked[s].length && now.every((f, i) => f === window.marked[s][i]); }; " +
		"const since = performance.getEntriesByType('resource').filter((e) => e.name.includes('/sample') && e.startTime > window.markedAt); " +
		"const again = (kind) => since.filter((e) => e.name.includes('/api/' + kind + '/') && window.askedSoFar.includes(e.name)).length; " +
		"return 'templates ' + same('templates') + ', themes ' + same('themes') + ' asked again ' + again('themes') + " +
		"', templates asked again ' + again('templates'); })()"
	reopen := func() {
		t.Helper()
		b.eval("document.getElementById('keys').requestClose()")
		b.until("the help shut", "!document.getElementById('keys').open")
		b.eval("document.getElementById('keys-open').click()")
		b.until("the help", "document.getElementById('keys').open")
	}
	// Back on the templates: the same frames, no sample asked again, shrunk to their cards still
	b.eval(kept)
	choose("templates")
	b.until("the templates' samples shrunk again", shrunk("templates"))
	out = append(out, b.eval(still))
	// Closed and opened again: the same
	reopen()
	choose("templates")
	b.until("the templates' samples shrunk again", shrunk("templates"))
	out = append(out, b.eval(still))
	// The theme of new pages changed: the templates drawn anew, the themes kept
	b.eval("fetch('/api/settings', { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ theme: 'ink' }) }).then(() => { window.inked = true; })")
	b.until("the theme set", "window.inked === true")
	reopen()
	choose("templates")
	b.until("the templates drawn anew", "document.querySelector('#help-templates iframe') && document.querySelector('#help-templates iframe') !== window.marked.templates[0]")
	b.until("the templates' samples shrunk", shrunk("templates"))
	out = append(out, strings.Split(b.eval(still), ", templates asked again")[0])
	out = append(out, b.eval("document.querySelectorAll('#help-parts li').length - "+
		"document.querySelectorAll('#help-parts [data-testid=sample-shot]').length + ' ' + "+
		"!document.querySelector('#help-parts li[data-name=html] [data-testid=sample-shot]')"))

	// A search: more than 60 found, a few, none
	choose("icons")
	b.until("the sets", "document.querySelector('#help-icons li[data-name=lucide] [data-testid=icons-count]')")
	search := func(words, until string) {
		t.Helper()
		b.fill("#help-icons-words", words)
		b.eval("document.querySelector('[data-testid=help-icons-go]').click()")
		b.until("the search for "+words, until)
	}
	search("arrow", "document.querySelectorAll('[data-testid=icons-found] img').length === 60")
	out = append(out, b.eval("document.querySelector('[data-testid=icons-found] img').complete && "+
		"document.querySelector('[data-testid=icons-found] img').naturalWidth > 0"))
	search("zzqqxx", "document.querySelector('[data-testid=icons-none]')")
	out = append(out, b.eval("document.querySelector('[data-testid=icons-none]').textContent.includes('zzqqxx')"))

	// Narrow, the flow wraps within the body, still whole as the help opens
	b.eval("document.querySelector('#keys [data-close]').click()")
	b.until("the help shut", "!document.getElementById('keys').open")
	b.size(640, 800, false)
	b.eval("document.activeElement.blur()")
	keyDown(b, "key: '?', shiftKey: true")
	b.until("the help", "document.getElementById('keys').open")
	chooseValue(b, "help-pick", "floe")
	b.until("What floe is", "document.getElementById('help-floe').offsetParent !== null")
	out = append(out, b.settled(flowShown))

	check(t, "help samples", out, strings.Join([]string{
		"true", "0", "templates _blank 3", "themes _blank 3", "parts _blank 3",
		"templates true, themes true asked again 0, templates asked again 0",
		"templates true, themes true asked again 0, templates asked again 0", "templates false, themes true asked again 0", "1 true", "true", "true", "true",
	}, "|"))
}
