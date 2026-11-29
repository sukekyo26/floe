package browsertest_test

import (
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"floe/internal/store"
)

// helpOn says whether a section of the help's contents ([data-help]) is the one chosen.
const helpOn = "((e) => e.getAttribute('aria-selected') === 'true')"

// What the help shows: the section chosen in its contents, the panel in sight, and whether the focus is on the close button.
const (
	helpChosen = "[...document.querySelectorAll('#keys [data-help]')].filter(" + helpOn + ").map((b) => b.dataset.help).join('')"
	helpPanel  = "[...document.querySelectorAll('#keys [role=tabpanel]')].filter((p) => p.offsetParent !== null).map((p) => p.id).join(' ')"
	helpOpen   = "document.getElementById('keys').open + ' ' + " + helpChosen + " + ' ' + " + helpPanel +
		" + ' ' + (document.activeElement === document.querySelector('#keys [data-close]'))"
	// Where the dialog stands and each section of the contents, to a tenth: none moves as one section goes for another.
	helpTops = `(() => { const r = (e) => { const b = e.getBoundingClientRect(); return [b.left, b.top, b.width].map((v) => Math.round(v * 10) / 10).join(','); };
		return r(document.getElementById('keys')) + ' ' + [...document.querySelectorAll('#keys [data-help]')].map(r).join(' '); })()`
	// The shortcuts' groups in order, the one marked as the screen's with a star.
	helpGroups = "[...document.querySelectorAll('#keys [data-testid=keys-part]')].map((g) => g.id + (g.dataset.now ? '*' : '')).join(' ')"
)

// TestUIHelp says how the help opens and what it shows: the bar's button opens What floe is, ? the shortcuts, each
// with the focus on the close button, and opened again it chooses anew; the contents stay where they are as a section goes for
// another, and a section shows from its top; the shortcuts mark the screen's group, a page whole's too; the lists are the server's;
// at 40rem or less the contents are a choice; the button is there from 641px.
func TestUIHelp(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	b := s.b
	s.floe(t, "publish", s.page(t, "a.yaml", "T a", ""), "--slug", "a")
	project := "proj"
	if _, err := store.New(s.Env["FLOE_DIR"]).Edit("a", store.Edit{Project: &project}); err != nil {
		t.Fatal(err)
	}
	s.floe(t, "task", "--slug", "a", "--task", "#1", "--title", "one", "--state", "doing", "--new")
	b.size(1440, 900, false)
	defer b.unsize()
	out := make([]string, 0, 32)
	// Enter on the close button shuts it; a click from a script puts no focus on the button that opened it, to go back to, so the
	// focus is let go of, as a press of ? after it takes the key from the page.
	enter := func() {
		t.Helper()
		if err := chromedp.Do(b.ctx, chromedp.KeyEvent(kb.Enter)); err != nil {
			t.Fatal(err)
		}
		b.until("the help shut", "!document.getElementById('keys').open")
		b.eval("document.activeElement.blur()")
	}
	open := func(path string) {
		t.Helper()
		b.navigate(path)
		b.until("the page's script", "document.documentElement.hasAttribute('data-loads-begun') && document.readyState === 'complete'")
	}
	shut := func(id string) {
		t.Helper()
		b.pressKey(kb.Escape)
		b.until("the dialog shut", "!document.getElementById('"+id+"').open")
	}
	button := func() {
		t.Helper()
		b.eval("document.getElementById('keys-open').click()")
	}
	question := func() {
		t.Helper()
		keyDown(b, "key: '?', shiftKey: true")
		b.until("the help", "document.getElementById('keys').open")
	}
	choose := func(section string) {
		t.Helper()
		b.eval("document.querySelector('#keys [data-help=" + section + "]').click()")
		b.until("the section "+section, helpOn+"(document.querySelector('#keys [data-help="+section+"]'))")
	}

	// The button opens What floe is, ? the shortcuts, the focus on the close button for both; Enter shuts it.
	open("/")
	button()
	out = append(out, b.settled(helpOpen))
	enter()
	question()
	out = append(out, b.settled(helpOpen))
	enter()
	// It opens as its way says, not as it was left: shut on another section, the button opens What floe is again.
	button()
	choose("templates")
	shut("keys")
	button()
	out = append(out, b.settled(helpOpen))
	// A ? with the help open does nothing, as the focus in a dialog is not a key's.
	keyDown(b, "key: '?', shiftKey: true")
	out = append(out, b.eval(helpOpen))
	shut("keys")

	// The sections stay where they are as one goes for another.
	button()
	before := b.settled(helpTops)
	choose("keys")
	out = append(out, sameOrMoved(before, b.settled(helpTops)))
	shut("keys")

	// What floe is on each screen, and the screen's group of the shortcuts first and marked; a page whole has ? alone.
	for _, path := range []string{"/tasks", "/tasks?project=proj&task=%231"} {
		open(path)
		button()
		out = append(out, path+" "+b.settled(helpChosen))
		shut("keys")
		question()
		out = append(out, b.eval(helpGroups))
		shut("keys")
	}
	open("/a/a/")
	b.until("the bar", "document.getElementById('frame-title').textContent")
	question()
	out = append(out, b.eval(helpChosen+" + ' ' + "+helpGroups))
	shut("keys")

	// The lists are the server's: floe's report among the built-in templates; the server's three folders under Making your own.
	open("/")
	button()
	choose("templates")
	b.until("the list", "document.querySelector('#help-templates li[data-name=report]')")
	out = append(out, b.eval("Boolean(document.querySelector('#help-templates [data-testid=help-builtin] li[data-name=report]')) + ' ' + "+
		"(document.querySelectorAll('#help-templates [data-testid=help-builtin] li').length > 5)"))
	// With no part of one's own, the list of one's own says so, and where to read how to have them made.
	choose("parts")
	b.until("the parts", "document.querySelector('#help-parts [data-testid=help-builtin] li')")
	out = append(out, b.eval("document.querySelectorAll('#help-parts [data-testid=help-own] li').length + ' ' + "+
		"(document.querySelector('#help-parts [data-testid=help-own-none]')?.offsetParent !== null)"))
	choose("own")
	out = append(out, b.eval("document.querySelectorAll('#help-own [data-testid=help-dir]').length + ' ' + "+
		"[...document.querySelectorAll('#help-own [data-testid=help-dir]')].every((c) => c.textContent !== '')"))
	shut("keys")

	// A section shows from its top: the shortcuts scrolled, What floe is and back show from the top, and so on opening again.
	b.size(800, 500, false)
	open("/")
	question()
	const panels = "document.querySelector('[data-testid=help-panels]')"
	b.eval(panels + ".scrollTop = 1000")
	out = append(out, b.eval(panels+".scrollTop > 50"))
	choose("floe")
	choose("keys")
	out = append(out, b.eval(panels+".scrollTop"))
	b.eval(panels + ".scrollTop = 30")
	shut("keys")
	question()
	out = append(out, b.eval(panels+".scrollTop"))
	shut("keys")

	// At 40rem or less the contents are a choice: the sections' buttons out of sight, and the choice shows the section chosen.
	b.size(640, 800, false)
	open("/")
	question()
	const pick = "document.getElementById('help-pick')"
	out = append(out, b.eval("["+pick+".offsetParent !== null, document.querySelector('#keys [role=tablist]').offsetParent === null, "+pick+".value].join(' ')"))
	chooseValue(b, "help-pick", "parts")
	b.until("the parts", "document.getElementById('help-parts').offsetParent !== null")
	out = append(out, b.eval(helpPanel))
	shut("keys")

	// The bar's button is there from 641px, not at 640px.
	const shown = "getComputedStyle(document.getElementById('keys-open')).display !== 'none'"
	for _, width := range []int64{641, 640} {
		b.size(width, 800, false)
		out = append(out, b.eval(shown))
	}

	check(t, "help", out, strings.Join([]string{
		// the bar's button, ? and Enter; opened again by the button after another section; ? while it is open
		"true floe help-floe true", "true keys help-keys true", "true floe help-floe true", "true floe help-floe true",
		// the sections stay where they are
		"same",
		// the task list and a task's page: their section, their group first; a page whole's ? and its group
		"/tasks floe", "keys-tasks* keys-list keys-frame", "/tasks?project=proj&task=%231 floe", "keys-tasks* keys-list keys-frame",
		"keys keys-frame* keys-list keys-tasks",
		// the server's lists
		"true true", "0 true", "3 true",
		// a section from its top, on a switch and on opening
		"true", "0", "0",
		// 40rem or less: a choice
		"true true keys", "help-parts",
		// the button from 641px
		"true", "false",
	}, "|"))
}

// sameOrMoved says whether the two readings are the same, and the two if they are not.
func sameOrMoved(before, after string) string {
	if before == after {
		return "same"
	}
	return before + " then " + after
}
