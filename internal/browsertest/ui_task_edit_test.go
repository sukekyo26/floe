package browsertest_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"floe/internal/store"
)

// A task's page edits the task's own fields in one dialog: its title, URLs and the order of its categories, sending what was changed alone,
// with the rev it showed: of the URLs, those added and those taken off. The categories are reordered, their names kept, by buttons that keep the focus and say where a category went, or by a
// drag of a grip that a screen without hover does not show. Refused as stale, what was changed stays and the rest is read again; a task
// removed meanwhile is not made again. A new ID takes the tab to the task's page under it, in place of the old one's.
func TestUITaskEdit(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	b := s.b
	st := store.New(s.Env["FLOE_DIR"])
	project := "proj"
	for i, p := range [][2]string{{"plan-a", "案"}, {"design-a", "設計"}, {"build-a", "実装"}, {"review-a", "レビュー"}, {"gone-a", ""}} {
		s.floe(t, "publish", s.page(t, p[0]+".yaml", "T "+p[0], ""), "--slug", p[0])
		if _, err := st.Edit(p[0], store.Edit{Project: &project}); err != nil {
			t.Fatal(err)
		}
		if p[1] != "" {
			args := []string{"task", "--slug", p[0], "--task", "S300", "--category", p[1]}
			if i == 0 {
				args = append(args, "--new")
			}
			s.floe(t, args...)
		}
	}
	s.floe(t, "task", "--project", "proj", "--task", "S300", "--title", "Edit the task", "--url", "https://example.com/489", "--categories", "案", "--categories", "設計", "--categories", "実装", "--categories", "リリース", "--categories", "レビュー")
	s.floe(t, "task", "--slug", "gone-a", "--task", "G1", "--category", "x", "--new")
	b.size(1400, 900, false)
	defer b.unsize()

	var out []string
	say := func(what, expr string) {
		t.Helper()
		out = append(out, what+": "+b.eval(expr))
	}
	row := func(name string) string {
		t.Helper()
		all, err := st.ReadTasks()
		if err != nil {
			t.Fatal(err)
		}
		r, ok := all["proj"][name]
		if !ok {
			return "none"
		}
		return strconv.Itoa(r.Rev) + " " + r.Title + " " + strings.Join(r.URLs, ",") + " [" + strings.Join(r.Categories, ",") + "]"
	}
	const categories = "[...document.querySelectorAll('#edit-categories li')].map((li) => li.querySelector('[data-testid=category-name]').textContent + (li.querySelector('[data-testid=category-up]').matches(':disabled') ? '^' : '') + (li.querySelector('[data-testid=category-down]').matches(':disabled') ? 'v' : '')).join(',')"
	const urls = "[...document.querySelectorAll('#edit-urls li')].map((li) => li.dataset.url).join(',')"
	const fields = "[document.getElementById('edit-task-title').value, " + urls + "].join(' / ') + ' / ' + " + categories
	const errorText = "(document.getElementById('edit-task-error').hidden ? '-' : document.getElementById('edit-task-error').textContent)"
	open := func(task string) {
		t.Helper()
		b.navigate("/tasks?project=proj&task=" + task)
		b.until("the task's head", "!document.getElementById('task-head').hidden && document.getElementById('task-title').textContent.includes("+js(task)+")")
		// The bodies of the task's writes, as sent, and counted answered; cut, when set, has them not reach the server
		b.eval(`window.sent = []; window.answered = 0; window.cut = false; window.realFetch ??= window.fetch;
			window.fetch = (url, init) => {
				if (!String(url).includes('/api/tasks') || init?.method !== 'PATCH') return window.realFetch(url, init);
				window.sent.push(init.body);
				return (window.cut ? Promise.reject(new TypeError('Failed to fetch')) : window.realFetch(url, init)).finally(() => { window.answered++; });
			}`)
		b.eval("document.getElementById('task-edit').focus(); document.getElementById('task-edit').click()")
		b.until("the dialog", "document.getElementById('edit-task-dialog').open")
	}
	field := func(id, value string) {
		t.Helper()
		b.fill("#"+id, value)
	}
	// Types a URL in the add modal, opened by the button under the box if it is not open, and presses Enter
	enterURL := func(url string) {
		t.Helper()
		b.eval("if (!document.getElementById('edit-add-dialog').open) document.getElementById('edit-url-plus').click()")
		b.until("the add modal", "document.getElementById('edit-add-dialog').open && document.activeElement.id === 'edit-add-new'")
		field("edit-add-new", url)
		b.pressKey(kb.Enter)
	}
	// enterURL, and the add modal closed as the URL is added
	addURL := func(url string) {
		t.Helper()
		enterURL(url)
		b.until("added "+url, "!document.getElementById('edit-add-dialog').open")
	}
	// enterURL, refused: said under the add modal's field; Escape then closes the add modal alone
	refuseURL := func(url string) {
		t.Helper()
		enterURL(url)
		b.until("refused "+url, "document.getElementById('edit-add-new-said').textContent !== ''")
	}
	escapeAdd := func() {
		t.Helper()
		b.pressKey(kb.Escape)
		b.until("the add modal closed", "!document.getElementById('edit-add-dialog').open && document.getElementById('edit-task-dialog').open")
	}
	dropURL := func(url string) {
		t.Helper()
		b.eval("[...document.querySelectorAll('#edit-urls li')].find((li) => li.dataset.url === " + js(url) + ").querySelector('[data-testid=url-drop]').click()")
	}
	press := func(category, dir string) {
		t.Helper()
		b.eval("[...document.querySelectorAll('#edit-categories li')].find((li) => li.dataset.category === " + js(category) + ").querySelector('[data-testid=category-" + dir + "]').click()")
	}
	// Saves, until the dialog closes or its write is answered and the dialog let go
	save := func(what string) {
		t.Helper()
		n := b.eval("window.answered")
		b.eval("document.getElementById('edit-task-submit').click()")
		b.until(what, "!document.getElementById('edit-task-dialog').open || (window.answered > "+n+" && !document.getElementById('edit-task-title').matches(':disabled'))")
	}
	closed := func(what string) {
		t.Helper()
		b.until(what, "!document.getElementById('edit-task-dialog').open")
	}
	// A drag of a category's grip onto another category, in its upper half or its lower one, as a browser sends it
	drag := func(from, onto string, after bool) {
		t.Helper()
		b.eval(`(() => {
			const rows = [...document.querySelectorAll('#edit-categories li')];
			const li = rows.find((x) => x.dataset.category === ` + js(from) + `), to = rows.find((x) => x.dataset.category === ` + js(onto) + `);
			const box = to.getBoundingClientRect(), y = ` + strconv.FormatBool(after) + ` ? box.bottom - 2 : box.top + 2;
			const data = new DataTransfer();
			li.querySelector('[data-testid=category-grip]').dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
			li.dispatchEvent(new DragEvent('dragstart', { bubbles: true, dataTransfer: data }));
			to.dispatchEvent(new DragEvent('dragover', { bubbles: true, cancelable: true, dataTransfer: data, clientY: y }));
			to.dispatchEvent(new DragEvent('drop', { bubbles: true, cancelable: true, dataTransfer: data, clientY: y }));
			li.dispatchEvent(new DragEvent('dragend', { bubbles: true, dataTransfer: data }));
		})()`)
	}

	// Opened: the title, URL and categories written in order, those of no page marked, then those of pages alone; the ends move no further.
	open("S300")
	say("button", "document.getElementById('task-edit').getAttribute('aria-label') + ' / ' + document.getElementById('task-edit').textContent.trim()")
	say("opened", fields)
	say("no page", "[...document.querySelectorAll('#edit-categories li')].filter((li) => li.querySelector('[data-testid=category-name] small')).map((li) => li.dataset.category).join(',')")
	say("described", "document.getElementById('edit-categories').getAttribute('aria-describedby') + ' ' + document.getElementById('edit-task-error').getAttribute('role')")
	// Nothing changed, nothing is sent; moved and moved back is no change.
	save("closed unchanged")
	out = append(out, "unchanged: "+row("S300"))
	b.eval("document.getElementById('task-edit').click()")
	b.until("the dialog", "document.getElementById('edit-task-dialog').open")
	press("レビュー", "up")
	say("moved up", categories+" + ' / ' + document.activeElement.getAttribute('aria-label') + ' / ' + document.getElementById('edit-categories-told').textContent")
	press("レビュー", "down")
	save("closed moved back")
	out = append(out, "moved back: "+row("S300"))
	say("sent unchanged", "sent.length")
	// Escape closes it, the focus back on its button.
	b.eval("document.getElementById('task-edit').click()")
	b.until("the dialog", "document.getElementById('edit-task-dialog').open")
	b.pressKey(kb.Escape)
	closed("closed by Escape")
	say("focus back", "document.activeElement.id")

	// A category at the top, its up gone: the focus goes to its down.
	open("S300")
	press("設計", "up")
	say("at the top", categories+" + ' / ' + document.activeElement.getAttribute('aria-label')")
	b.pressKey(kb.Escape)
	closed("closed")

	// The title alone changed is sent alone.
	open("S300")
	field("edit-task-title", "New title")
	save("saved the title")
	closed("closed")
	out = append(out, "title: "+row("S300"))
	say("sent the title", "sent.join(' ; ')")
	// Reordered by buttons: the pages' categories follow, and a category of pages alone is written too.
	open("S300")
	press("レビュー", "up")
	press("レビュー", "up")
	save("saved the order")
	closed("closed")
	out = append(out, "order: "+row("S300"))
	say("sent the order", "sent.join(' ; ')")
	say("groups", "[...document.querySelectorAll('#list [data-testid=group]')].map((li) => li.textContent.trim()).join(',')")
	// Reordered by a drag: before a category in its upper half, after it in its lower one.
	open("S300")
	drag("リリース", "案", false)
	drag("案", "実装", true)
	say("dragged", categories)
	// A grip pressed and let go without a drag leaves its row no drag from anywhere; a drag of words selected, from a text node, moves nothing
	// and throws nothing.
	b.eval(`(() => {
		const li = document.querySelector('#edit-categories li');
		li.querySelector('[data-testid=category-grip]').dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
		li.dispatchEvent(new PointerEvent('pointerup', { bubbles: true }));
	})()`)
	say("let go", "[...document.querySelectorAll('#edit-categories li')].some((li) => li.draggable)")
	b.eval(`(() => {
		window.dragThrown = 0;
		addEventListener('error', () => { dragThrown++; });
		const word = document.querySelectorAll('#edit-categories [data-testid=category-name]')[1].firstChild;
		const data = new DataTransfer();
		word.dispatchEvent(new DragEvent('dragstart', { bubbles: true, dataTransfer: data }));
		const to = document.querySelector('#edit-categories li');
		to.dispatchEvent(new DragEvent('drop', { bubbles: true, cancelable: true, dataTransfer: data, clientY: to.getBoundingClientRect().top + 2 }));
	})()`)
	say("words dragged", "dragThrown + ' / ' + "+categories)
	// A screen without hover (a touch screen) shows no grip, which one with hover shows.
	const grip = "document.querySelector('#edit-categories [data-testid=category-grip]').checkVisibility()"
	withHover := b.eval(grip)
	if _, err := chromedp.Call(b.ctx, emulation.SetTouchEmulationEnabled, emulation.SetTouchEmulationEnabledParams{Enabled: true}); err != nil {
		t.Fatal(err)
	}
	withoutHover := b.eval(grip)
	if _, err := chromedp.Call(b.ctx, emulation.SetTouchEmulationEnabled, emulation.SetTouchEmulationEnabledParams{Enabled: false}); err != nil {
		t.Fatal(err)
	}
	save("saved the drag")
	closed("closed")
	out = append(out, "drag: "+row("S300"), "no grip without hover: "+strconv.FormatBool(withHover == "true" && withoutHover == "false"))

	// URLs: one added and one taken off are sent as such, and the page shows a link of each. A URL there already, or not an http or https
	// one, is said under the add modal's field, the modal open, and not added.
	open("S300")
	addURL("https://example.com/pull/9")
	refuseURL("https://example.com/pull/9")
	say("added twice", urls+" + ' / ' + document.getElementById('edit-add-new-said').textContent + ' / ' + document.activeElement.id")
	escapeAdd()
	refuseURL("ftp://x")
	say("not a link", urls+" + ' / ' + document.getElementById('edit-add-new-said').textContent")
	escapeAdd()
	// A URL's row and a category's are taken off by one icon, drawn alike
	say("one x", `(() => {
		const d = (on) => [...document.querySelectorAll(on + ' svg path')].map((p) => p.getAttribute('d')).join(' ');
		const url = document.querySelector('#edit-urls [data-testid=url-drop] svg'), category = document.querySelector('#edit-categories [data-testid=category-drop] svg');
		return [d('#edit-urls li:first-child [data-testid=url-drop]') === d('#edit-categories li:first-child [data-testid=category-drop]'), url.getAttribute('stroke-width') === category.getAttribute('stroke-width')].join(' ');
	})()`)
	dropURL("https://example.com/489")
	say("dropped", urls+" + ' / ' + document.activeElement.getAttribute('aria-label') + ' / ' + document.getElementById('edit-urls-told').textContent")
	addURL("https://example.com/489")
	save("saved the URLs")
	closed("closed")
	out = append(out, "urls: "+row("S300"))
	say("sent the URLs", "sent.join(' ; ')")
	b.until("the links", "document.querySelectorAll('#task-link a').length === 2")
	say("links", "[...document.querySelectorAll('#task-link a')].map((a) => a.href + ' ' + a.textContent).join(',')")
	// Under the state's line, one a line, at one left edge
	say("links stacked", `(() => {
		const r = [...document.querySelectorAll('#task-link a')].map((a) => a.getBoundingClientRect()), state = document.querySelector('#task-head [data-testid=tstate]').getBoundingClientRect();
		return [r[0].top >= state.bottom, r[1].top >= r[0].bottom, r[0].left === r[1].left, document.getElementById('task-link').hidden].join(' ');
	})()`)
	// One longer than the head wraps in its line, all its words there: none cut, none past the head's edge
	say("a long link wraps", `(() => {
		const head = document.getElementById('task-head');
		head.style.width = '9rem';
		const a = document.querySelector('#task-link a'), r = a.getBoundingClientRect(), edge = document.getElementById('task-link').getBoundingClientRect().right;
		const said = [r.height > 2 * parseFloat(getComputedStyle(a).fontSize), r.right <= edge, a.scrollWidth <= a.clientWidth, a.textContent === a.href].join(' ');
		head.style.width = '';
		return said;
	})()`)

	// URLs are reordered as the categories are, by their buttons and by a drag of the grip, the ends moving no further; saving sends the
	// order whole, and the task's page shows them in it (the list's row, as tasks.json has them: TestUITaskList). A row of one list dropped on the other moves nothing.
	const urlRows = "[...document.querySelectorAll('#edit-urls li')].map((li) => li.dataset.url.slice(20) + (li.querySelector('[data-testid=category-up]').matches(':disabled') ? '^' : '') + (li.querySelector('[data-testid=category-down]').matches(':disabled') ? 'v' : '')).join(',')"
	const urlSaid = "document.getElementById('edit-urls-told').textContent"
	urlRow := func(url string) string {
		return "[...document.querySelectorAll('#edit-urls li')].find((li) => li.dataset.url === " + js(url) + ")"
	}
	categoryRow := func(name string) string {
		return "[...document.querySelectorAll('#edit-categories li')].find((li) => li.dataset.category === " + js(name) + ")"
	}
	// A drag of a row's grip onto another row, each a JS expression of its li, as a browser sends it
	dragRow := func(from, onto string, after bool) {
		t.Helper()
		b.eval(`(() => {
			const li = ` + from + `, to = ` + onto + `;
			const box = to.getBoundingClientRect(), y = ` + strconv.FormatBool(after) + ` ? box.bottom - 2 : box.top + 2;
			const data = new DataTransfer();
			li.querySelector('[data-testid=category-grip]').dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
			li.dispatchEvent(new DragEvent('dragstart', { bubbles: true, dataTransfer: data }));
			to.dispatchEvent(new DragEvent('dragover', { bubbles: true, cancelable: true, dataTransfer: data, clientY: y }));
			to.dispatchEvent(new DragEvent('drop', { bubbles: true, cancelable: true, dataTransfer: data, clientY: y }));
			li.dispatchEvent(new DragEvent('dragend', { bubbles: true, dataTransfer: data }));
		})()`)
	}
	open("S300")
	addURL("https://example.com/c")
	say("url ends", urlRows+" + ' / ' + document.getElementById('edit-urls-hint').textContent")
	b.eval(urlRow("https://example.com/c") + ".querySelector('[data-testid=category-up]').click()")
	say("url moved up", urlRows+" + ' / ' + document.activeElement.getAttribute('aria-label') + ' / ' + "+urlSaid)
	b.eval(urlRow("https://example.com/c") + ".querySelector('[data-testid=category-up]').click()")
	say("url at the top", urlRows+" + ' / ' + document.activeElement.getAttribute('aria-label')")
	dragRow(urlRow("https://example.com/489"), urlRow("https://example.com/c"), false)
	say("url dragged", urlRows+" + ' / ' + "+urlSaid)
	dragRow(categoryRow("案"), urlRow("https://example.com/c"), false)
	dragRow(urlRow("https://example.com/c"), categoryRow("案"), true)
	say("across the lists", urlRows+" + ' / ' + "+categories)
	// A URL's grip pressed and let go over the categories leaves no row of its list draggable
	b.eval(urlRow("https://example.com/c") + ".querySelector('[data-testid=category-grip]').dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))")
	b.eval(categoryRow("案") + ".dispatchEvent(new PointerEvent('pointerup', { bubbles: true }))")
	say("let go elsewhere", "[...document.querySelectorAll('#edit-urls li')].some((li) => li.draggable)")
	save("saved the URL order")
	closed("closed")
	out = append(out, "url order: "+row("S300"))
	say("sent the URL order", "sent.join(' ; ')")
	b.until("the links in order", "[...document.querySelectorAll('#task-link a')].map((a) => a.href).join(',') === 'https://example.com/489,https://example.com/c,https://example.com/pull/9'")
	// Added alone, the order is not sent; taken off, the focus goes to the next row's x
	open("S300")
	addURL("https://example.com/d")
	save("saved one added")
	closed("closed")
	say("sent one added", "sent.join(' ; ')")
	open("S300")
	dropURL("https://example.com/c")
	say("dropped, the focus", "document.activeElement.dataset.testid + ' / ' + document.activeElement.getAttribute('aria-label') + ' / ' + "+urlRows)
	dropURL("https://example.com/d")
	save("saved two off")
	closed("closed")
	// Added alone while another reordered them: read again as the other ordered them, with the one added last, and no order sent
	open("S300")
	addURL("https://example.com/e")
	reordered := store.URLsEdit{Order: []string{"https://example.com/pull/9"}}
	if _, err := st.ChangeTasks(store.TaskChange{URLs: &reordered, TaskProject: &project, Task: new("S300")}); err != nil {
		t.Fatal(err)
	}
	save("stale while reordered")
	say("read again, reordered", urlRows+" + ' / ' + "+errorText)
	save("saved after reordered")
	closed("closed")
	say("sent after reordered", "sent.join(' ; ')")
	out = append(out, "kept their order: "+row("S300"))
	open("S300")
	dropURL("https://example.com/e")
	save("saved e off")
	closed("closed")
	// At 10, the button opens no add modal: it says so under the box
	open("S300")
	for i := 3; i <= 10; i++ {
		addURL("https://example.com/more/" + strconv.Itoa(i))
	}
	b.eval("document.getElementById('edit-url-plus').click()")
	b.until("said at 10", "document.getElementById('edit-urls-said').textContent !== ''")
	say("an 11th", "document.querySelectorAll('#edit-urls li').length + ' / ' + document.getElementById('edit-add-dialog').open + ' / ' + document.getElementById('edit-urls-said').textContent + ' / ' + document.getElementById('edit-urls-hint').textContent")
	b.pressKey(kb.Escape)
	closed("closed")

	// Refused by the store, which reads http:foo as no link where the browser mends it: the dialog stays open with its words.
	open("S300")
	addURL("http:foo")
	save("refused")
	say("refused", errorText+" + ' / ' + document.getElementById('edit-task-dialog').open")
	// Not reached: said as a save that failed, not as the browser's words alone.
	b.eval("window.cut = true")
	save("not reached")
	say("not reached", errorText+" + ' / ' + document.getElementById('edit-task-dialog').open")
	b.eval("window.cut = false")
	dropURL("http:foo")
	dropURL("https://example.com/pull/9")
	dropURL("https://example.com/489")
	field("edit-task-title", "")
	save("saved empty")
	closed("closed")
	out = append(out, "emptied: "+row("S300"))
	b.until("no links", "document.getElementById('task-link').hidden && document.getElementById('task-link').getClientRects().length === 0")
	// Opened over the task drawn before the tasks were read again: its rev is of the one the page has now, not of what was drawn. The
	// page's own write of the state has it first, by its answer, while the read after it, held, would draw it.
	release := b.holdReads(unsent, "/api/tasks")
	n, err := strconv.Atoi(b.eval("window.answered"))
	if err != nil {
		t.Fatal(err)
	}
	chooseValue(b, "task-state", "doing")
	b.until("the state written", "window.answered > "+strconv.Itoa(n)+" && document.getElementById('task-state').dataset.state === 'doing'")
	b.eval("document.getElementById('task-edit').click()")
	b.until("the dialog", "document.getElementById('edit-task-dialog').open")
	field("edit-task-title", "Later")
	b.eval("document.getElementById('edit-task-submit').click()")
	b.until("the title written", "window.answered > "+strconv.Itoa(n+1))
	release()
	closed("closed")
	say("opened over the drawn task", "window.sent.at(-1)")

	// Stale: what was changed stays, the rest is read again, and the second save sends the change alone.
	open("S300")
	s.floe(t, "task", "--project", "proj", "--task", "S300", "--url", "https://example.com/new")
	field("edit-task-title", "Typed")
	save("stale")
	say("stale", fields+" + ' / ' + "+errorText)
	save("saved again")
	closed("closed")
	out = append(out, "again: "+row("S300"))
	say("sent stale and again", "sent.join(' ; ')")
	// URLs changed elsewhere meanwhile: the one added there is kept, the one taken off there stays off, and only the person's own is sent.
	open("S300")
	addURL("https://example.com/mine")
	s.floe(t, "task", "--project", "proj", "--task", "S300", "--url", "https://example.com/theirs", "--remove-url", "https://example.com/new")
	save("stale URLs")
	say("stale URLs", urls)
	save("saved the URLs again")
	closed("closed")
	out = append(out, "urls again: "+row("S300"))
	say("sent the URLs again", "sent.join(' ; ')")
	// Reordered while a category of no page was taken off: the order stays, without it.
	open("S300")
	press("実装", "down")
	s.floe(t, "task", "--project", "proj", "--task", "S300", "--categories", "案", "--categories", "設計", "--categories", "実装", "--categories", "レビュー")
	save("stale order")
	say("stale order", categories)
	save("saved the order again")
	closed("closed")
	out = append(out, "order again: "+row("S300"))

	// Removed meanwhile: not made again.
	open("G1")
	s.floe(t, "task", "--slug", "gone-a", "--clear")
	s.floe(t, "task", "--project", "proj", "--task", "G1", "--forget")
	field("edit-task-title", "Again")
	save("gone")
	say("gone", errorText+" + ' / ' + document.getElementById('edit-task-submit').matches(':disabled')")
	field("edit-task-title", "Again and again")
	say("gone, typed", errorText)
	out = append(out, "G1: "+row("G1"))

	// A narrow screen: the dialog fits, and its buttons reorder.
	b.size(390, 844, true)
	open("S300")
	say("narrow", "document.getElementById('edit-task').scrollWidth <= document.getElementById('edit-task').clientWidth")
	press("設計", "down")
	say("narrow moved", categories)
	// A new ID: the tab goes to the task's page under it in place of the old one's, which the history no longer holds.
	before := b.eval("history.length")
	field("edit-task-name", "S301")
	b.moving("document.getElementById('edit-task-submit').click()")
	b.until("the new ID's page", "new URLSearchParams(location.search).get('task') === 'S301' && !document.getElementById('task-head').hidden")
	say("new ID", "history.length - "+before)

	check(t, "task edit", out, strings.Join([]string{
		"button: Edit S300 / Edit",
		"opened: Edit the task / https://example.com/489 / 案^,設計,実装,リリース no page,レビューv",
		"no page: リリース",
		"described: edit-categories-said edit-categories-hint alert",
		"unchanged: 5 Edit the task https://example.com/489 [案,設計,実装,リリース,レビュー]",
		"moved up: 案^,設計,実装,レビュー,リリース no pagev / Move レビュー up / Moved レビュー to 4 of 5",
		"moved back: 5 Edit the task https://example.com/489 [案,設計,実装,リリース,レビュー]",
		"sent unchanged: 0",
		"focus back: task-edit",
		"at the top: 設計^,案,実装,リリース no page,レビューv / Move 設計 down",
		"title: 6 New title https://example.com/489 [案,設計,実装,リリース,レビュー]",
		`sent the title: {"taskProject":"proj","task":"S300","new":false,"rev":5,"title":"New title"}`,
		"order: 7 New title https://example.com/489 [案,設計,レビュー,実装,リリース]",
		`sent the order: {"taskProject":"proj","task":"S300","new":false,"rev":6,"categories":["案","設計","レビュー","実装","リリース"]}`,
		"groups: 案,設計,レビュー,実装,リリースNo pages yet",
		"dragged: リリース no page^,設計,レビュー,実装,案v",
		"let go: false",
		"words dragged: 0 / リリース no page^,設計,レビュー,実装,案v",
		"drag: 8 New title https://example.com/489 [リリース,設計,レビュー,実装,案]",
		"no grip without hover: true",
		"added twice: https://example.com/489,https://example.com/pull/9 / https://example.com/pull/9 is already among the URLs / edit-add-new",
		`not a link: https://example.com/489,https://example.com/pull/9 / "ftp://x" is not an http or https URL`,
		"one x: true true",
		"dropped: https://example.com/pull/9 / Take off https://example.com/pull/9 / Took off https://example.com/489",
		"urls: 9 New title https://example.com/pull/9,https://example.com/489 [リリース,設計,レビュー,実装,案]",
		`sent the URLs: {"taskProject":"proj","task":"S300","new":false,"rev":8,"urls":{"add":["https://example.com/pull/9"],"order":["https://example.com/pull/9","https://example.com/489"]}}`,
		"links: https://example.com/pull/9 https://example.com/pull/9,https://example.com/489 https://example.com/489",
		"links stacked: true true true false",
		"a long link wraps: true true true true",
		"url ends: pull/9^,489,cv / Drag, or use ↑ and ↓, to reorder; http or https URLs, 10 at most",
		"url moved up: pull/9^,c,489v / Move https://example.com/c up / Moved https://example.com/c to 2 of 3",
		"url at the top: c^,pull/9,489v / Move https://example.com/c down",
		"url dragged: 489^,c,pull/9v / Moved https://example.com/489 to 1 of 3",
		"across the lists: 489^,c,pull/9v / リリース no page^,設計,レビュー,実装,案v",
		"let go elsewhere: false",
		"url order: 10 New title https://example.com/489,https://example.com/c,https://example.com/pull/9 [リリース,設計,レビュー,実装,案]",
		`sent the URL order: {"taskProject":"proj","task":"S300","new":false,"rev":9,"urls":{"add":["https://example.com/c"],"order":["https://example.com/489","https://example.com/c","https://example.com/pull/9"]}}`,
		`sent one added: {"taskProject":"proj","task":"S300","new":false,"rev":10,"urls":{"add":["https://example.com/d"]}}`,
		"dropped, the focus: url-drop / Take off https://example.com/pull/9 / 489^,pull/9,dv",
		"read again, reordered: pull/9^,489,ev / Failed to save: task S300 has changed since it was read; the tasks are read again, so check and save again",
		`sent after reordered: {"taskProject":"proj","task":"S300","new":false,"rev":12,"urls":{"add":["https://example.com/e"]}} ; {"taskProject":"proj","task":"S300","new":false,"rev":13,"urls":{"add":["https://example.com/e"]}}`,
		"kept their order: 14 New title https://example.com/pull/9,https://example.com/489,https://example.com/e [リリース,設計,レビュー,実装,案]",
		"an 11th: 10 / false / A task holds 10 URLs at most: take one off first / Drag, or use ↑ and ↓, to reorder; http or https URLs, 10 at most",
		`refused: Failed to save: "http:foo" is not an http or https URL / true`,
		"not reached: Failed to save: Failed to fetch / true",
		"emptied: 16   [リリース,設計,レビュー,実装,案]",
		`opened over the drawn task: {"taskProject":"proj","task":"S300","new":false,"rev":17,"title":"Later"}`,
		"stale: Typed / https://example.com/new / リリース no page^,設計,レビュー,実装,案v / Failed to save: task S300 has changed since it was read; the tasks are read again, so check and save again",
		"again: 20 Typed https://example.com/new [リリース,設計,レビュー,実装,案]",
		`sent stale and again: {"taskProject":"proj","task":"S300","new":false,"rev":18,"title":"Typed"} ; {"taskProject":"proj","task":"S300","new":false,"rev":19,"title":"Typed"}`,
		"stale URLs: https://example.com/theirs,https://example.com/mine",
		"urls again: 22 Typed https://example.com/theirs,https://example.com/mine [リリース,設計,レビュー,実装,案]",
		`sent the URLs again: {"taskProject":"proj","task":"S300","new":false,"rev":20,"urls":{"add":["https://example.com/mine"]}} ; {"taskProject":"proj","task":"S300","new":false,"rev":21,"urls":{"add":["https://example.com/mine"]}}`,
		"stale order: 設計^,レビュー,案,実装v",
		"order again: 24 Typed https://example.com/theirs,https://example.com/mine [設計,レビュー,案,実装]",
		"gone: This task was deleted elsewhere: close this and look at the task list / true",
		"gone, typed: This task was deleted elsewhere: close this and look at the task list",
		"G1: none",
		"narrow: true",
		"narrow moved: レビュー^,設計,案,実装v",
		"new ID: 0",
	}, "|"))
}
