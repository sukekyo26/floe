package browsertest_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/chromedp/chromedp/kb"
)

// closeSettings closes the settings modal by Escape, as a person does.
func closeSettings(b *browser) {
	b.t.Helper()

	b.pressKey(kb.Escape)
	b.until("the settings to close", "!document.getElementById('settings').open")
}

// openPageThemes opens the themes of the page slug from its row's menu.
func openPageThemes(b *browser, slug string) {
	b.t.Helper()

	pressMenuItem(b, "#list li[data-slug="+slug+"]", "theme-item")
	b.until("the themes", "document.getElementById('settings').open")
}

// TestUISettings opens the settings from the bar's button, shown at the width of a desk, not of a phone, the bar within
// the window at both, on their list: the default theme and the task mode, each with its value. Going into one focuses
// its heading, and the way back focuses the row it came from; Escape closes the modal from any part, the focus back on
// the button. The theme's part shows a card of each theme with its sample drawn in the sandbox, and writes the default
// theme chosen from them, which a new page is then drawn in; the mode's part writes the task mode alone, which floe guide
// then reads. A settings.json that cannot be read is said on the list, and choosing mends it.
func TestUISettings(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	b := s.b
	out := make([]string, 0, 16)
	for _, width := range []int64{1440, 390} {
		b.navigate("/")
		b.size(width, 900, width < 600)
		// Shown where the bar has room for it, hidden at 40rem or less; the bar within the window either way
		out = append(out, b.eval(`(() => {
			const r = document.getElementById('settings-open').getBoundingClientRect();
			return [r.width > 0 && r.right <= innerWidth, document.documentElement.scrollWidth <= innerWidth].join(' ');
		})()`))
	}
	b.size(1440, 900, false)
	// The parts shown, the title, the way back and the close button's word
	const seen = "[document.getElementById('settings').dataset.panel, document.getElementById('settings-title').textContent, document.getElementById('settings-back').hidden, document.querySelector('#settings [data-close]').textContent, document.getElementById('settings-list').hidden, document.getElementById('theme-grid').hidden, document.getElementById('settings-mode').hidden].join(' / ')"
	const focused = "document.activeElement.id || document.activeElement.dataset.panel"
	b.eval("document.getElementById('settings-open').focus(); document.getElementById('settings-open').click()")
	b.until("the list's values", "document.getElementById('settings-mode-now').textContent !== ''")
	out = append(out, b.eval(seen), b.eval("document.getElementById('settings-theme-now').textContent + ' / ' + document.getElementById('settings-mode-now').textContent"))
	b.eval("document.querySelector('[data-testid=settings-item][data-panel=mode]').click()")
	out = append(out, b.eval(seen), b.eval(focused))
	b.eval("document.getElementById('settings-back').click()")
	out = append(out, b.eval(seen), b.eval(focused))
	b.eval("document.querySelector('[data-testid=settings-item][data-panel=theme]').click()")
	b.until("the cards", "document.querySelectorAll('#theme-grid [data-testid=theme-card]').length >= 12")
	out = append(out, b.eval(seen), b.eval(focused),
		b.eval("document.getElementById('settings').open"),
		b.eval("document.getElementById('theme-now').textContent"),
		// The default's part says over the cards that the pages there are now keep their themes
		b.eval("[document.getElementById('theme-keep').checkVisibility(), document.querySelector('#theme-keep b').textContent].join(' / ')"),
		// default is the one now, picked; each card's sample in the sandbox, from the server
		b.eval("document.querySelector('#theme-grid input:checked').value"),
		b.eval("[...document.querySelectorAll('#theme-grid iframe')].every((f) => f.getAttribute('sandbox') === '' && f.src.endsWith('/sample'))"),
		b.eval("document.querySelector('#theme-grid input[value=ink]').closest('label').querySelector('[data-testid=ds]').textContent"),
	)
	b.eval("document.querySelector('#theme-grid input[value=ink]').click(); document.getElementById('theme-choose').click()")
	b.until("the toast", "[...document.querySelectorAll('[data-testid=toast]')].some((e) => e.textContent.includes('Changed the theme for new pages to ink'))")
	// Saved, back on the list: its row of the theme told anew and focused, the toast in the modal, which the top layer shows
	out = append(out, b.eval(seen), b.eval("document.getElementById('settings-theme-now').textContent"), b.eval(focused),
		b.eval("document.getElementById('settings').contains(document.getElementById('toasts'))"), strings.TrimSpace(s.floe(t, "theme", "default")))
	closeSettings(b)
	out = append(out, b.until("the toasts back", "!document.getElementById('toasts').closest('dialog')"))
	// Escape from a part closes the modal, the focus back on its button
	b.eval("document.getElementById('settings-open').focus(); document.getElementById('settings-open').click()")
	b.until("the list's values", "document.getElementById('settings-mode-now').textContent !== ''")
	b.eval("document.querySelector('[data-testid=settings-item][data-panel=mode]').click()")
	b.pressKey(kb.Escape)
	b.until("closed by Escape", "!document.getElementById('settings').open")
	out = append(out, b.eval(focused))
	// The task mode on: written alone, the theme kept, and floe guide prints its Tasks section's Ask after publishing
	b.eval("document.getElementById('settings-open').click()")
	b.until("the list's values", "document.getElementById('settings-mode-now').textContent !== ''")
	b.eval("document.querySelector('[data-testid=settings-item][data-panel=mode]').click()")
	out = append(out, b.eval("document.getElementById('task-mode').checked"))
	b.eval("document.getElementById('task-mode').click(); document.getElementById('mode-save').click()")
	b.until("the mode's toast", "[...document.querySelectorAll('[data-testid=toast]')].some((e) => e.textContent.includes('Put pages on tasks is now on'))")
	set, err := os.ReadFile(filepath.Join(s.Env["FLOE_DIR"], "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	out = append(out, b.eval(seen), b.eval("document.getElementById('settings-mode-now').textContent"), b.eval(focused),
		strings.TrimSpace(string(set)), strconv.FormatBool(strings.Contains(s.floe(t, "guide"), "\n### Ask after publishing\n")))
	closeSettings(b)
	// The mode's part opened before the settings are read: not checked as off, nor saved, till they are; read, it is on
	const mode = "document.getElementById('task-mode').checked + ' ' + document.getElementById('mode-save').matches(':disabled')"
	b.eval(`window.realFetch ??= window.fetch; window.held = null;
		window.fetch = (u, i) => (String(u).startsWith('/api/themes') && !i?.method ? new Promise((go) => { window.held = () => go(window.realFetch(u, i)); }) : window.realFetch(u, i));
		document.getElementById('settings-open').click(); document.querySelector('[data-testid=settings-item][data-panel=mode]').click()`)
	b.until("the read held", "window.held !== null")
	out = append(out, b.eval(mode))
	b.eval("window.held()")
	b.until("the mode read", "document.getElementById('task-mode').checked")
	out = append(out, b.eval(mode))
	closeSettings(b)
	// Not read at all: the list's values are dashes, and the mode is not to be saved
	b.eval(`window.fetch = (u, i) => (String(u).startsWith('/api/themes') && !i?.method ? Promise.reject(new TypeError('Failed to fetch')) : window.realFetch(u, i));
		document.getElementById('settings-open').click()`)
	b.until("the failure", "document.getElementById('settings-theme-now').textContent === '—'")
	out = append(out, b.eval("[document.getElementById('settings-mode-now').textContent, document.getElementById('settings-broken').textContent].join(' / ')"))
	b.eval("document.querySelector('[data-testid=settings-item][data-panel=mode]').click()")
	out = append(out, b.eval(mode), b.eval("document.getElementById('settings-broken').hidden + ' / ' + document.getElementById('settings-broken').textContent"))
	// Back on the list, the failure is still said
	b.eval("document.getElementById('settings-back').click()")
	out = append(out, b.eval("document.getElementById('settings-broken').hidden + ' / ' + document.getElementById('settings-broken').textContent"))
	b.eval("window.fetch = window.realFetch")
	closeSettings(b)
	// A read answered after the modal was closed and opened again: the modal open now keeps what it read itself
	b.eval(`window.held = null; window.fetch = (u, i) => (String(u).startsWith('/api/themes') && !i?.method && !window.heldOnce
		? (window.heldOnce = true, new Promise((go) => { window.held = () => go({ ok: true, json: async () => { window.staleRead = true; return { themes: [], default: 'stale', taskMode: false }; } }); }))
		: window.realFetch(u, i));
		document.getElementById('settings-open').click()`)
	b.until("the read held", "window.held !== null")
	closeSettings(b)
	b.eval("document.getElementById('settings-open').click()")
	b.until("read again", "document.getElementById('settings-mode-now').textContent === 'On'")
	b.eval("window.held()")
	// Read by the opening before; what it does after comes in the same task, before this is read again
	b.until("the old read answered", "window.staleRead === true")
	out = append(out, b.eval("[document.getElementById('settings-theme-now').textContent, document.getElementById('settings-mode-now').textContent, document.querySelectorAll('#theme-grid [data-testid=theme-card]').length >= 12].join(' / ')"))
	b.eval("window.fetch = window.realFetch")
	closeSettings(b)
	// A save held: the modal holds still, nothing closes it nor goes back to the list, till it is answered and told
	b.eval("window.saveThrown = 0; addEventListener('error', () => { saveThrown++; })")
	for _, c := range []struct{ part, save, told string }{
		{"theme", "document.getElementById('theme-choose').click()", "Changed the theme for new pages to ink"},
		{"mode", "document.getElementById('mode-save').click()", "Put pages on tasks is now on"},
	} {
		b.eval("document.getElementById('settings-open').click()")
		b.until("the list's values", "document.getElementById('settings-mode-now').textContent === 'On'")
		b.eval(`window.held = null; window.fetch = (u, i) => (i?.method === 'PUT' ? new Promise((go) => { window.held = () => go(window.realFetch(u, i)); }) : window.realFetch(u, i));
			document.querySelector('[data-testid=settings-item][data-panel=` + c.part + `]').click()`)
		b.until("the "+c.part+" panel", "document.getElementById('settings').dataset.panel === "+js(c.part))
		if c.part == "theme" {
			b.pressed("document.querySelector('#theme-grid input[value=ink]').click()", "ink chosen", "document.querySelector('#theme-grid input[value=ink]').checked")
		}
		b.eval(c.save)
		b.until("the save held", "window.held !== null")
		b.pressKey(kb.Escape)
		b.eval("document.getElementById('settings-back').click(); document.getElementById('settings').dispatchEvent(new PointerEvent('pointerdown', { bubbles: true })); document.getElementById('settings').dispatchEvent(new MouseEvent('click', { bubbles: true }))")
		out = append(out, b.eval("[document.getElementById('settings').open, document.getElementById('settings').dataset.panel, document.getElementById('settings-back').matches(':disabled')].join(' ')"))
		b.eval("window.fetch = window.realFetch")
		b.eval("window.toldBefore = [...document.querySelectorAll('[data-testid=toast]')]; window.held()")
		b.until("the save told", "[...document.querySelectorAll('[data-testid=toast]')].some((e) => e.textContent.includes("+js(c.told)+") && !window.toldBefore.includes(e))")
		out = append(out, b.eval("[document.getElementById('settings').dataset.panel, document.getElementById('settings').getAttribute('closedby'), saveThrown].join(' ')"))
		closeSettings(b)
	}
	// A page stored now is drawn in ink.
	s.floe(t, "publish", s.page(t, "new.yaml", "New", ""))
	out = append(out, b.eval("fetch('/a/new/?raw').then((r) => r.text()).then((t) => t.includes('--accent: #2b3a67'))"))
	// settings.json broken: said, and mended by choosing. Broken, which the API refuses to write.
	if err := os.WriteFile(filepath.Join(s.Env["FLOE_DIR"], "settings.json"), []byte(`{"theme": 1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	b.eval("document.getElementById('settings-open').click()")
	b.until("the cards again", "document.getElementById('settings').open && document.querySelectorAll('#theme-grid [data-testid=theme-card]').length >= 12")
	out = append(out, b.eval("[document.getElementById('settings-broken').textContent, document.getElementById('settings-theme-now').textContent].join(' / ')"))
	b.eval("document.querySelector('[data-testid=settings-item][data-panel=theme]').click()")
	// Said in the box in the line's place
	out = append(out, b.eval("document.getElementById('theme-now').hidden + ' / ' + document.querySelector('#theme-now + *').textContent"))
	b.eval("document.querySelector('#theme-grid input[value=washi]').click(); document.getElementById('theme-choose').click()")
	b.until("mended", "document.getElementById('settings').dataset.panel === 'list' && document.getElementById('settings-theme-now').textContent === 'washi'")
	out = append(out, b.eval("document.getElementById('settings-broken').hidden"))
	out = append(out, strings.TrimSpace(s.floe(t, "theme", "default")))
	check(t, "settings", out, strings.Join([]string{
		"true true", "false true",
		"list / Settings / true / Close / false / true / true", "default / Off",
		"mode / Put pages on tasks / false / Cancel / true / true / false", "settings-title",
		"list / Settings / true / Close / false / true / true", "mode",
		"theme / Theme for new pages / false / Cancel / true / false / true", "settings-title",
		"true",
		"Set now: default", "true / The pages there are now keep their themes", "default", "true",
		"Ink on paper: near black, an indigo ink for emphasis, its sections ruled in the ink",
		"list / Settings / true / Close / false / true / true", "ink", "theme", "true", "ink", "true",
		"settings-open",
		"false", "list / Settings / true / Close / false / true / true", "On", "mode", `{"theme":"ink","taskMode":true}`, "true",
		"false true", "true false",
		"— / Failed to load the themes: Failed to fetch", "false true", "false / Failed to load the themes: Failed to fetch",
		"false / Failed to load the themes: Failed to fetch",
		"ink / On / true",
		"true theme true", "list closerequest 0", "true mode true", "list closerequest 0",
		"true",
		"Failed to read the settings. Saving one writes them again / —",
		"true / Failed to read the settings. Choosing a theme writes them again",
		"true", "washi",
	}, "|"))
}

// TestUIPageTheme opens a page's themes from its row's menu, the page's theme checked and no card that takes it off,
// picks one, which draws the page in it and stays checked, the focus back on the menu; a refusal is said in the modal's
// words, and a theme of the page that is gone is told.
func TestUIPageTheme(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	b := s.b
	s.floe(t, "publish", s.page(t, "p.yaml", "P", ""))
	b.size(1440, 900, false)
	defer b.unsize()
	b.navigate("/")
	b.until("the row", "document.querySelector('#list li[data-slug=p] [data-testid=more]')")
	open := func() {
		t.Helper()
		openPageThemes(b, "p")
		b.until("the cards", "document.querySelectorAll('#theme-grid [data-testid=theme-card]').length >= 12")
	}
	// The icon seen at the head of the modal
	const icon = "[...document.querySelectorAll('#settings [data-testid=modal-head] svg')].filter((e) => e.getClientRects().length).map((e) => e.dataset.testid).join()"
	open()
	out := make([]string, 0, 16)
	out = append(out,
		b.eval("[document.getElementById('settings-title').textContent, document.getElementById('theme-page').textContent, document.getElementById('theme-now').textContent].join(' / ')"),
		// No card takes the page's theme off: each is a theme
		b.eval("[...document.querySelectorAll('#theme-grid input')].some((i) => i.value === '')"),
		b.eval("JSON.stringify(document.querySelector('#theme-grid input:checked').value)"),
		b.eval(icon),
		// A page's theme is that page's alone: no word of the pages there are now
		b.eval("document.getElementById('theme-keep').checkVisibility()"),
	)
	b.eval("document.querySelector('#theme-grid input[value=ink]').click()")
	// Listed anew, read after the write, for the next opening to show the theme picked
	begun := b.acted("document.getElementById('theme-choose').click()")
	b.until("the toast", "[...document.querySelectorAll('[data-testid=toast]')].some((e) => e.textContent.includes(\"Changed this page's theme to ink\"))")
	b.untilRead(begun, "listed", "true")
	out = append(out,
		b.eval("document.getElementById('settings').open"),
		b.until("the focus back", "document.activeElement.matches('#list li[data-slug=p] summary')"),
		b.eval("fetch('/a/p/?raw').then((r) => r.text()).then((t) => t.includes('--accent: #2b3a67'))"),
	)
	open()
	out = append(out, b.eval("document.querySelector('#theme-grid input:checked').value"))
	// Refused: changed meanwhile, or not drawn; the modal stays open
	for _, code := range []string{"409", "400"} {
		b.eval(`window.realFetch ??= window.fetch; window.fetch = (u, i) => (i?.method === 'PUT' ? Promise.resolve(new Response('{}', { status: ` + code + ` })) : window.realFetch(u, i));
			document.querySelector('#theme-grid input[value=washi]').click(); document.getElementById('theme-choose').click()`)
		out = append(out, b.until("the refusal", "[...document.querySelectorAll('[data-testid=toast]')].map((e) => e.textContent).find((x) => x.startsWith(\"Failed to change this page's theme\") && x.length > 40 && !window.seen?.includes(x)) ?? ''"))
		b.eval("window.seen = [...(window.seen ?? []), " + js(out[len(out)-1]) + "]")
		out = append(out, b.eval("document.getElementById('settings').open"))
	}
	b.eval("window.fetch = window.realFetch")
	closeSettings(b)
	// A theme picked that is gone: the list read says so of the page
	b.eval(`window.fetch = (u, i) => (!i?.method && new URL(u, location.href).pathname === '/api/pages'
		? window.realFetch(u, i).then((r) => r.json()).then((list) => new Response(JSON.stringify(list.map((a) => (a.slug === 'p' ? { ...a, theme: 'acme' } : a)))))
		: window.realFetch(u, i))`)
	b.untilRead(b.reread(), "the list with the theme gone", "true")
	open()
	b.eval("window.fetch = window.realFetch")
	out = append(out, b.eval("document.getElementById('theme-now').textContent"), b.eval("String(document.querySelector('#theme-grid input:checked'))"))
	// The settings again, after a page's: of their own head
	closeSettings(b)
	b.eval("document.getElementById('settings-open').click()")
	b.until("the settings", "document.getElementById('settings').open")
	out = append(out, b.eval("[document.getElementById('settings-title').textContent, document.getElementById('theme-page').hidden, document.getElementById('settings-list').hidden].join(' / ')"), b.eval(icon))
	check(t, "page theme", out, strings.Join([]string{
		"This page's theme / P / Choosing draws the latest version of this page again in it. It stays until the data's theme: changes and the page is published.",
		"false",
		`"default"`, "page-icon", "false",
		"false", "true", "true",
		"ink",
		"Failed to change this page's theme: the page changed meanwhile. Choose again", "true",
		"Failed to change this page's theme: it was not drawn, and the page keeps its look", "true",
		"Chosen: acme (not found). Choose another theme.", "null",
		"Settings / true / false", "settings-icon",
	}, "|"))
}

// TestUIThemesFit: the themes modal, of the settings and of a page, keeps its head and its buttons in the window, wide and
// narrow, tall and low, and only its cards scroll: 4 across wide, 2 narrow. Closed, no sample's frame is left, and
// opened again, its cards are drawn anew.
func TestUIThemesFit(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	b := s.b
	s.floe(t, "publish", s.page(t, "p.yaml", "P", ""))
	defer b.unsize()
	const fits = `(() => {
		const m = document.getElementById('settings').getBoundingClientRect(), grid = document.getElementById('theme-grid');
		const seen = (e) => { const r = e.getBoundingClientRect(); return r.top >= m.top && r.bottom <= m.bottom && r.top >= 0 && r.bottom <= innerHeight; };
		return [seen(document.querySelector('#settings [data-testid=modal-head]')), seen(document.getElementById('theme-choose')),
			seen(document.querySelector('#settings [data-close]')), grid.scrollHeight > grid.clientHeight,
			getComputedStyle(grid).gridTemplateColumns.split(' ').length].join(' ');
	})()`
	out := make([]string, 0, 8)
	left := make([]string, 0, 8)
	for _, size := range [][2]int64{{1440, 900}, {1440, 700}, {390, 844}, {390, 640}} {
		b.navigate("/")
		b.size(size[0], size[1], size[0] < 600)
		b.until("the row", "document.querySelector('#list li[data-slug=p]')")
		for _, open := range []func(){
			func() {
				b.eval("document.getElementById('settings-open').click()")
				b.until("the list", "document.getElementById('settings').open")
				b.eval("document.querySelector('[data-testid=settings-item][data-panel=theme]').click()")
			},
			func() { openPageThemes(b, "p") },
		} {
			open()
			b.until("the cards", "document.querySelectorAll('#theme-grid [data-testid=theme-card]').length >= 12")
			out = append(out, b.settled(fits))
			closeSettings(b)
			left = append(left, b.eval("document.querySelectorAll('#settings iframe').length"))
		}
	}
	check(t, "frames left closed", left, strings.Repeat("0|", 7)+"0")
	check(t, "themes fit", out, strings.Repeat("true true true true 4|", 4)+strings.Repeat("true true true true 2|", 3)+"true true true true 2")
}

// TestUIThemeCardEdge: a theme card is chosen by a press anywhere on it, its edge inside its frame too, and its link to
// the sample larger, pressed, chooses nothing.
func TestUIThemeCardEdge(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	b := s.b
	b.size(1440, 900, false)
	defer b.unsize()
	b.navigate("/")
	b.eval("document.getElementById('settings-open').click()")
	b.until("the list", "document.getElementById('settings').open")
	b.eval("document.querySelector('[data-testid=settings-item][data-panel=theme]').click()")
	b.until("the cards", "document.querySelectorAll('#theme-grid [data-testid=theme-card]').length >= 12")
	// at is a point of the card of the theme name, as "x y": where says where in it
	at := func(name, where string) (float64, float64) {
		t.Helper()
		got := strings.Fields(b.eval("(() => { const c = document.querySelector('#theme-grid [data-testid=theme-card]:has(input[value=" +
			name + "])'); c.scrollIntoView({ block: 'center' }); " + where + " })()"))
		x, errX := strconv.ParseFloat(got[0], 64)
		y, errY := strconv.ParseFloat(got[1], 64)
		if errX != nil || errY != nil {
			t.Fatalf("no point of %s: %v", name, got)
		}
		return x, y
	}
	const chosen = "document.querySelector('#theme-grid input:checked').value"
	out := make([]string, 0, 4)

	// The edge: 3px inside the frame, at the left and at the bottom
	x, y := at("ink", "const r = c.getBoundingClientRect(); return (r.left + 3) + ' ' + (r.top + r.height / 2);")
	b.click(x, y)
	b.until("ink chosen", chosen+" === 'ink'")
	x, y = at("swiss", "const r = c.getBoundingClientRect(); return (r.left + r.width / 2) + ' ' + (r.bottom - 3);")
	b.click(x, y)
	b.until("swiss chosen", chosen+" === 'swiss'")
	out = append(out, b.eval(chosen))

	// The link of another card: the sample opens (its tab kept from opening here), and swiss stays chosen
	x, y = at("ink", "const a = c.querySelector('[data-testid=sample-larger]'); "+
		"a.addEventListener('click', (e) => { window.opened = a.href; e.preventDefault(); }, { once: true }); "+
		"const r = a.getBoundingClientRect(); return (r.left + r.width / 2) + ' ' + (r.top + r.height / 2);")
	b.click(x, y)
	b.until("the link pressed", "Boolean(window.opened)")
	out = append(out, b.eval("new URL(window.opened).pathname"), b.settled(chosen))
	closeSettings(b)

	check(t, "theme card edge", out, "swiss|/api/themes/ink/sample|swiss")
}
