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

// TestUIHelpSamples says that the samples of the templates and the themes are shrunk to their cards in whichever section
// is chosen, each section drawn only when chosen; and that a search of an icon set shows the icons found, how many of
// how many, and the server's words when there are none.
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
	choose := func(section string) {
		t.Helper()
		b.eval("document.querySelector('#keys [data-help=" + section + "]').click()")
		b.until("the section "+section, "document.getElementById('help-"+section+"').offsetParent !== null")
	}

	// Each section's samples are shrunk to their cards, the second chosen after the first as well
	for _, section := range []string{"templates", "themes"} {
		choose(section)
		b.until("the samples of "+section, shrunk(section))
		out = append(out, section+" "+b.eval("document.querySelector('#help-"+section+" [data-testid=sample-larger]').target"))
	}
	choose("parts")
	b.until("the parts", "document.querySelector('#help-parts li')")
	out = append(out, b.eval("document.querySelectorAll('#help-parts [data-testid=sample-shot]').length"))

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

	check(t, "help samples", out, strings.Join([]string{"templates _blank", "themes _blank", "0", "true", "true"}, "|"))
}
