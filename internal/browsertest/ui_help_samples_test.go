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
// first chosen, and kept while the help is open: back on it, its samples are the same frames, asked for no more, and
// shrunk to their cards still; that closed, no frame is left, and opened again, the samples are drawn anew; that html,
// no part, has none; and that a search of an icon set shows the icons found, how many of how many, and the server's
// words when there are none, the set and the icons found kept on coming back to it.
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
	out = append(out, b.eval("document.querySelectorAll('#keys iframe').length"))
	// Each section's samples are shrunk to their cards, the second chosen after the first as well
	for _, section := range []string{"templates", "themes", "parts"} {
		choose(section)
		b.until("the samples of "+section, shrunk(section))
		out = append(out, section+" "+b.eval("document.querySelector('#help-"+section+" [data-testid=sample-larger]').target + ' ' + "+
			"getComputedStyle(document.querySelector('#help-"+section+" ul')).gridTemplateColumns.split(' ').length"))
	}
	// Back on the templates: the same frames, no sample asked again (by start, as the entries are ordered), shrunk to
	// their cards still
	b.eval("window.marked = [...document.querySelectorAll('#help-templates iframe')]; " +
		"window.askedSoFar = performance.getEntriesByType('resource').filter((e) => e.name.includes('/sample')).map((e) => e.name); " +
		"window.markedAt = performance.now(); true")
	choose("templates")
	b.until("the templates' samples shrunk again", shrunk("templates"))
	out = append(out, b.eval("(() => { const now = [...document.querySelectorAll('#help-templates iframe')]; "+
		"const again = performance.getEntriesByType('resource').filter((e) => e.name.includes('/sample') && e.startTime > window.markedAt && window.askedSoFar.includes(e.name)).length; "+
		"return 'same ' + (now.length > 0 && now.length === window.marked.length && now.every((f, i) => f === window.marked[i])) + ', asked again ' + again; })()"))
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
	// Away and back: the set and what was found as they were
	choose("themes")
	choose("icons")
	out = append(out, b.eval("document.getElementById('help-icons-set').value + ' ' + Boolean(document.querySelector('[data-testid=icons-none]'))"))

	// Closed: no frame left; opened again, the samples drawn anew
	b.eval("document.querySelector('#keys [data-close]').click()")
	b.until("the help shut", "!document.getElementById('keys').open")
	out = append(out, b.eval("document.querySelectorAll('#keys iframe').length"))
	b.eval("document.getElementById('keys-open').click()")
	b.until("the help", "document.getElementById('keys').open")
	choose("templates")
	b.until("the templates drawn anew", shrunk("templates"))
	out = append(out, b.eval("document.querySelector('#help-templates iframe') !== window.marked[0]"))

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
		"same true, asked again 0", "1 true", "true", "true", "lucide true", "0", "true", "true",
	}, "|"))
}
