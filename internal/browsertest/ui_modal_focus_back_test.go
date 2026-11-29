package browsertest_test

import (
	"testing"

	"github.com/chromedp/chromedp/kb"

	"floe/internal/store"
)

// stealer is a page that takes the focus when told, as a page may while the user's activation lasts.
const stealer = `<button id="b">b</button><script>addEventListener('message', (e) => { if (e.data === 'steal') { window.focus(); document.getElementById('b').focus(); } });</script>`

// TestUIModalFocusBack: the focus a page takes out of the open modals comes back to the top one, where it was in it, or
// to the modal itself when that is gone; a modal under another takes nothing. A frame inside the modal keeps it.
func TestUIModalFocusBack(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	b := s.b
	s.floe(t, "publish", s.page(t, "own.yaml", "own", stealer), "--slug", "own")
	project := "proj"
	if _, err := store.New(s.Env["FLOE_DIR"]).Edit("own", store.Edit{Project: &project}); err != nil {
		t.Fatal(err)
	}
	s.floe(t, "task", "--slug", "own", "--task", "S300", "--new")
	b.size(1280, 900, false)
	defer b.unsize()
	const active = "document.activeElement.id || document.activeElement.tagName"
	// steal adds a page in a frame of its own, pressed into so that it may take the focus, and has it take the focus
	// once the modals are open
	var r rect
	addFrame := func() {
		t.Helper()
		b.eval("window.other = document.createElement('iframe'); other.id = 'other'; other.onload = () => { window.otherUp = true; }; other.src = '/a/own/?raw'; other.style = 'position: fixed; right: 0; bottom: 0; width: 200px; height: 100px; z-index: 9'; document.body.append(other)")
		b.until("the page", "window.otherUp")
		r = b.rect("document.getElementById('other')")
		b.click(r.X+10, r.Y+10)
	}
	steal := func() {
		t.Helper()
		b.eval("window.blurs = 0; addEventListener('blur', () => { blurs++; }, { once: true }); other.contentWindow.postMessage('steal', '*')")
		b.until("the page took it", "window.blurs > 0")
	}
	out := make([]string, 0, 4)

	// One over another: the top one takes it back, and Escape closes that one alone
	b.navigate("/tasks?project=proj&task=S300")
	b.until("the rows", "document.querySelector('#list li[data-slug]')")
	addFrame()
	b.eval("document.getElementById('task-add-page').focus()")
	b.pressKey(kb.Enter)
	b.until("the add", "document.getElementById('add-page-dialog').open")
	b.eval("document.getElementById('add-category-plus').focus()")
	b.pressKey(kb.Enter)
	b.until("the field", "document.activeElement.id === 'add-category-new'")
	steal()
	b.until("the focus back", "document.activeElement.id === 'add-category-new'")
	b.pressKey(kb.Escape)
	b.until("the top closed", "!document.getElementById('add-category-dialog').open")
	out = append(out, b.eval("document.getElementById('add-page-dialog').open + ' ' + "+active))

	// Where it was is gone: to the modal itself, which Escape still closes
	b.pressKey(kb.Escape)
	b.until("closed", "!document.getElementById('add-page-dialog').open")
	b.click(r.X+10, r.Y+10) // pressed into again, so that the page may still take it (for about 5 s)
	b.eval("document.getElementById('settings-open').focus()")
	b.pressKey("k", kb.ModifierCtrl)
	b.until("the search", "document.getElementById('find').open")
	b.eval("const x = document.createElement('button'); x.id = 'gone'; document.getElementById('find-q').after(x); x.focus(); x.remove()")
	steal()
	b.until("the focus back", "document.getElementById('find').contains(document.activeElement)")
	out = append(out, b.eval(active))
	b.pressKey(kb.Escape)
	b.until("the search closed", "!document.getElementById('find').open")

	// A frame in the modal: the focus in it stays
	b.eval("document.getElementById('settings-open').click()")
	b.until("the settings", "document.getElementById('settings').open")
	b.eval("const f = document.createElement('iframe'); f.id = 'inside'; f.srcdoc = '<button>b</button>'; f.onload = () => { window.insideUp = true; }; document.getElementById('settings-list').append(f)")
	b.until("the frame", "window.insideUp")
	in := b.rect("document.getElementById('inside')")
	b.click(in.X+5, in.Y+5)
	b.until("in the frame", "document.activeElement.id === 'inside'")
	out = append(out, b.eval("new Promise((go) => setTimeout(() => go(document.activeElement.id + ' ' + document.getElementById('settings').open), 100))"))
	check(t, "focus back", out, "true add-category-plus|find|inside true")
}
