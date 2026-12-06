package browsertest_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"

	"floe/internal/store"
)

// A task archived by its own button, of no page, of pages or of pages archived already: its state moves it, whatever its pages, and the same
// button gives it back to done. Its pages are not touched either way. Its head says so where its state was. Of a parent, it is the parent's
// alone. A task forgotten elsewhere is refused and does not come back; a refused write leaves the pages.
func TestUITaskArchive(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	b := s.b
	st := store.New(s.Env["FLOE_DIR"])
	project := "proj"
	page := func(slug string, args ...string) {
		t.Helper()
		s.floe(t, "publish", s.page(t, slug+".yaml", "T "+slug, ""), "--slug", slug)
		if _, err := st.Edit(slug, store.Edit{Project: &project}); err != nil {
			t.Fatal(err)
		}
		s.floe(t, append([]string{"task", "--slug", slug}, args...)...)
	}
	task := func(args ...string) {
		t.Helper()
		s.floe(t, append([]string{"task", "--project", project, "--task"}, args...)...)
	}
	task("#none", "--state", "done", "--title", "no page", "--new")
	page("p1", "--task", "#pages", "--state", "done", "--new")
	page("p2", "--task", "#pages")
	page("m1", "--task", "#marked", "--state", "done", "--new")
	s.floe(t, "archive", "m1")
	page("w1", "--task", "#work", "--state", "doing", "--new")
	s.floe(t, "archive", "w1")
	task("#up", "--state", "done", "--title", "the parent", "--new")
	task("#kid", "--state", "doing", "--parent", "#up", "--new")
	task("#kid2", "--state", "archived", "--parent", "#up", "--new")
	task("#forgot", "--state", "done", "--new")
	page("f1", "--task", "#refused", "--state", "done", "--new")
	defer b.unsize()
	b.size(1440, 900, false)

	var out []string
	open := func(name string) {
		t.Helper()
		b.navigate("/tasks?project=proj&task=" + strings.ReplaceAll(name, "#", "%23"))
		b.until("the head of "+name, "!document.getElementById('task-head').hidden && document.getElementById('task-title').textContent.startsWith("+js(name)+")")
	}
	const button = "document.getElementById('task-archive')"
	head := func(what string) {
		t.Helper()
		out = append(out, what+": "+b.eval(`[`+button+`.hidden ? 'no button' : `+button+`.textContent, document.getElementById('task-state').hidden ? 'no select' : document.getElementById('task-state').value,
			document.getElementById('task-archived').hidden ? 'no word' : document.getElementById('task-archived').textContent,
			'rows ' + [...document.querySelectorAll('#list li[data-slug]')].map((li) => li.dataset.slug + (li.dataset.archived === 'true' ? '*' : '')).join(), document.activeElement.id].join(' | ')`))
	}
	toast := func() string {
		return b.eval("[...document.querySelectorAll('[data-testid=toast]')].at(-1).textContent")
	}
	shelf := func(what string) {
		t.Helper()
		b.navigate("/tasks?project=proj&view=done")
		b.until("the shelf", "document.querySelector('#list li [data-testid=title] [data-testid=tname]')")
		done := b.eval("[...document.querySelectorAll('#list li [data-testid=title] [data-testid=tname]')].map((e) => e.textContent).sort().join()")
		b.navigate("/tasks?project=proj&view=archived")
		b.until("the shelf", "document.querySelector('#list li [data-testid=title] [data-testid=tname]')")
		archived := b.eval("[...document.querySelectorAll('#list li [data-testid=title] [data-testid=tname]')].map((e) => e.textContent).sort().join()")
		out = append(out, what+": done "+done+" | archive "+archived)
	}

	shelf("at first")

	// Of no page: the button is there, and the same button gives it back.
	open("#none")
	head("no page")
	pressTaskArchive(b, "Restore")
	head("no page, archived")
	out = append(out, "said: "+toast())
	out = append(out, "the way up: "+b.eval("document.getElementById('to-tasks').getAttribute('href')"))
	pressTaskArchive(b, "Archive")
	head("no page, given back")
	out = append(out, "said: "+toast())

	// Of no page, drawn by the press itself: the looks at the list answer the tasks as they were, so that none draws it for it.
	task("#still", "--state", "done", "--new")
	open("#still")
	release := b.staleReads("/api/tasks", "")
	begun := b.pollEnded()
	b.eval(button + ".click()")
	b.until("the head drawn by the press", button+".textContent === 'Restore'")
	b.staleOwn(begun)
	release()

	// A double press: the second lands on the button turned the other way, and is no press more.
	task("#double", "--state", "done", "--new")
	open("#double")
	b.eval("window.patches = 0; window.countFetch = fetch; fetch = (u, o) => { if (o?.method === 'PATCH') window.patches++; return countFetch(u, o); }")
	r := b.rect(button)
	x, y := r.X+r.Width/2, r.Y+r.Height/2
	begun = b.pollEnded()
	b.mouse(input.DispatchMouseEventTypeMousePressed, x, y, 1)
	b.mouse(input.DispatchMouseEventTypeMouseReleased, x, y, 1)
	// The press is done with the read after its write
	b.untilRead(begun, "the press done", button+".textContent === 'Restore'")
	b.mouse(input.DispatchMouseEventTypeMousePressed, x, y, 2)
	b.mouse(input.DispatchMouseEventTypeMouseReleased, x, y, 2)
	b.painted()
	b.untilRead(b.reread(), "no press more", "true")
	if got := b.eval("window.patches"); got != "1" {
		t.Errorf("a double press wrote %s times, want 1", got)
	}
	out = append(out, "a double press: "+b.eval(button+".textContent")+" "+taskState(t, st, "#double"))

	// Of pages: the task alone, its pages left as they are, either way.
	open("#pages")
	pressTaskArchive(b, "Restore")
	head("pages, archived")
	shelf("with #pages in the archive")
	open("#pages")
	pressTaskArchive(b, "Archive")
	head("pages, given back")

	// Its pages archived do not move it: it is done, and archived by its button.
	open("#marked")
	head("pages archived by floe archive")
	pressTaskArchive(b, "Restore")
	head("those, archived")

	// A page given back or published again leaves it in the archive, with its unread on its row.
	s.floe(t, "publish", s.page(t, "m1.yaml", "T m1", ""), "--slug", "m1")
	b.navigate("/tasks?project=proj&view=archived")
	b.until("the row", "[...document.querySelectorAll('#list li [data-testid=title] [data-testid=tname]')].some((e) => e.textContent === '#marked')")
	out = append(out, "published again: "+b.eval("[...document.querySelectorAll('#list li')].find((li) => li.querySelector('[data-testid=title] [data-testid=tname]').textContent === '#marked').querySelector('[data-testid=sub]').textContent"))

	// Not done: no button, however its pages are.
	open("#work")
	head("at work, its pages archived")

	// A parent's is its own. Its children keep theirs, the ones at work first.
	open("#up")
	const kids = "[...document.querySelectorAll('#task-family [data-testid=kin-row]')].map((e) => e.dataset.task + ' ' + e.querySelector('[data-testid=kid-state]').textContent).join()"
	b.until("the children", kids)
	out = append(out, "the children: "+b.eval(kids))
	pressTaskArchive(b, "Restore")
	out = append(out, "the parent archived: "+b.eval(kids))
	task("#kid3", "--state", "todo", "--parent", "#up", "--new")
	b.until("a child more", "document.querySelectorAll('#task-family [data-testid=kin-row]').length === 3")
	out = append(out, "a child added: "+b.eval(kids))
	out = append(out, "the child: "+taskState(t, st, "#kid"))
	open("#kid")
	out = append(out, "its parent, from the child: "+b.eval("document.querySelector('#task-family [data-testid=kin-row]').dataset.task"))
	shelf("with the parent in the archive")

	// Forgotten elsewhere: refused, as what was seen is not there, and not made again.
	open("#forgot")
	b.eval("window.pressed = " + button)
	task("#forgot", "--forget")
	b.eval("window.pressed.click()")
	b.until("the refusal", "!document.getElementById('error').hidden")
	out = append(out, "forgotten: "+b.eval("document.getElementById('error').textContent"))
	b.until("read again", "!document.getElementById('task-missing').hidden")
	if tasks, err := st.ReadTasks(); err != nil {
		t.Fatal(err)
	} else if _, there := tasks["proj"]["#forgot"]; there {
		t.Error("the task forgotten was made again")
	}

	// The task's write refused: its pages are not touched.
	open("#refused")
	b.eval(`window.realFetch = fetch; fetch = (u, o) => (o?.method === 'PATCH' && String(u).startsWith('/api/tasks') ? Promise.resolve(new Response('no', { status: 500 })) : realFetch(u, o)); ` + button + `.click()`)
	b.until("the refusal", "!document.getElementById('error').hidden")
	out = append(out, "refused: "+b.eval("document.getElementById('error').textContent"))
	head("refused, as it was")

	// The server not reached: said, and nothing written.
	open("#refused")
	b.eval(`window.realFetch = fetch; fetch = (u, o) => (o?.method === 'PATCH' ? Promise.reject(new Error('no server')) : realFetch(u, o)); ` + button + `.click()`)
	b.until("said", "!document.getElementById('error').hidden")
	out = append(out, "not reached: "+b.eval("document.getElementById('error').textContent + ' | ' + document.getElementById('task-state').value"))

	// Archived elsewhere with the choices open: they stay until closed, and the word takes their place then.
	task("#open", "--state", "done", "--new")
	open("#open")
	r = b.rect("document.getElementById('task-state')")
	b.click(r.X+r.Width/2, r.Y+r.Height/2)
	b.until("the choices", "document.getElementById('task-state').matches(':open')")
	task("#open", "--state", "archived")
	b.untilRead(b.reread(), "read", "true")
	out = append(out, "archived elsewhere, open: "+b.eval("document.getElementById('task-state').hidden + ' ' + document.getElementById('task-archived').hidden"))
	b.pressKey("\x1b")
	b.until("the choices closed", "!document.getElementById('task-state').matches(':open')")
	b.until("the word", "!document.getElementById('task-archived').hidden")
	out = append(out, "closed: "+b.eval("document.getElementById('task-state').hidden + ' ' + document.getElementById('task-archived').hidden"))

	// Archived elsewhere with the focus on the choices, closed: it goes to the button beside the word.
	task("#focused", "--state", "doing", "--new")
	open("#focused")
	b.eval("document.getElementById('task-state').focus()")
	task("#focused", "--state", "archived")
	b.until("the word", "!document.getElementById('task-archived').hidden")
	out = append(out, "the focus on the choices: "+b.eval("document.activeElement.id"))

	// The archive's latest first, by when each went there.
	task("#first", "--state", "archived", "--new")
	time.Sleep(2 * time.Millisecond) // the times are of milliseconds, and the same two go by name
	task("#second", "--state", "archived", "--new")
	b.navigate("/tasks?project=proj&view=archived")
	b.until("the rows", "document.querySelector('#list li [data-testid=title] [data-testid=tname]')")
	out = append(out, "the latest first: "+b.eval("[...document.querySelectorAll('#list li [data-testid=title] [data-testid=tname]')].map((e) => e.textContent).slice(0, 3).join()"))

	// A child added by the button of a parent archived.
	open("#up")
	r = b.rect("document.getElementById('task-child')")
	b.click(r.X+r.Width/2, r.Y+r.Height/2)
	b.until("the dialog", "document.getElementById('kin-dialog').open")
	b.fill("#kin-task", "#added")
	b.fill("#kin-title", "added")
	b.eval("document.getElementById('kin-submit').click()")
	b.until("saved", "!document.getElementById('kin-dialog').open && document.querySelector('#task-family [data-testid=kin-row][data-task=\"#added\"]')")
	out = append(out, "a child by the button: "+b.eval(kids))

	// At every width the word and the button stay in the window.
	open("#none")
	pressTaskArchive(b, "Restore")
	for _, width := range []int64{1440, 1100, 900, 800, 360} {
		b.size(width, 900, width == 360)
		b.until("the width", fmt.Sprintf("innerWidth === %d", width))
		whole := b.eval(`(() => { const word = document.getElementById('task-archived').getBoundingClientRect(); const box = ` + button + `.getBoundingClientRect();
			return [word.width > 0, word.right <= innerWidth, word.height < 24, box.right <= innerWidth, document.documentElement.scrollWidth <= innerWidth].join(' '); })()`)
		if whole != "true true true true true" {
			t.Errorf("width %d: the head is out of shape: %s", width, whole)
		}
	}
	b.size(1440, 900, false)

	if got, want := strings.Join(out, "\n"), taskArchiveWant; got != want {
		t.Errorf("archiving tasks:\n%s\nwant:\n%s", got, want)
	}
}

// taskState is the state of the task name of proj in the store.
func taskState(t *testing.T, st *store.Store, name string) string {
	t.Helper()

	tasks, err := st.ReadTasks()
	if err != nil {
		t.Fatal(err)
	}
	return tasks["proj"][name].State
}

const taskArchiveWant = `at first: done #forgot,#marked,#none,#pages,#refused,#up | archive #kid2
no page: Archive | done | no word | rows  | 
no page, archived: Restore | no select | Archive | rows  | task-archive
said: Archived #none
the way up: /tasks?project=proj&view=archived
no page, given back: Archive | done | no word | rows  | task-archive
said: Brought #none back from the archive
a double press: Restore archived
pages, archived: Restore | no select | Archive | rows p1,p2 | task-archive
with #pages in the archive: done #forgot,#marked,#none,#refused,#up | archive #double,#kid2,#pages,#still
pages, given back: Archive | done | no word | rows p1,p2 | task-archive
pages archived by floe archive: Archive | done | no word | rows m1* | 
those, archived: Restore | no select | Archive | rows m1* | task-archive
published again: 1 page(s)1 unread
at work, its pages archived: no button | doing | no word | rows w1* | 
the children: #kid In progress,#kid2 Archive
the parent archived: #kid In progress,#kid2 Archive
a child added: #kid3 To do,#kid In progress,#kid2 Archive
the child: doing
its parent, from the child: #up
with the parent in the archive: done #forgot,#none,#pages,#refused | archive #double,#kid2,#marked,#still,#up
forgotten: Failed to save: task #forgot is no longer there; the tasks are read again, so check and save again
refused: Failed to save: no
refused, as it was: Archive | done | no word | rows f1 | 
not reached: Failed to save: no server | done
archived elsewhere, open: false true
closed: true false
the focus on the choices: task-archive
the latest first: #second,#first,#focused
a child by the button: #added To do,#kid3 To do,#kid In progress,#kid2 Archive`

// The state changed on a task forgotten elsewhere is refused as what was seen is not there, says so and reads the tasks again, and does
// not make the task again; a task a page names with no row, as a hand edit leaves, is not there either.
func TestUITaskStateGone(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	b := s.b
	st := store.New(s.Env["FLOE_DIR"])
	project := "proj"
	s.floe(t, "task", "--project", project, "--task", "#gone", "--state", "done", "--new")
	s.floe(t, "publish", s.page(t, "p.yaml", "T p", ""), "--slug", "p")
	if _, err := st.Edit("p", store.Edit{Project: &project}); err != nil {
		t.Fatal(err)
	}
	s.floe(t, "task", "--slug", "p", "--task", "#pages", "--new")
	// No row for #pages, which the command made.
	if err := os.WriteFile(filepath.Join(s.Env["FLOE_DIR"], "tasks.json"), []byte(`{"proj": {"#gone": {"state": "done", "at": "2026-01-01T00:00:00Z"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	b.navigate("/tasks?project=proj&task=%23gone")
	b.until("the head", "!document.getElementById('task-head').hidden")
	s.floe(t, "task", "--project", project, "--task", "#gone", "--forget")
	chooseValue(b, "task-state", "doing")
	b.until("the refusal", "!document.getElementById('error').hidden")
	b.until("read again", "!document.getElementById('task-missing').hidden")
	if got, want := b.eval("document.getElementById('error').textContent"), "Failed to change the state: task #gone is no longer there; the tasks are read again, so check and save again"; got != want {
		t.Errorf("forgotten: %q, want %q", got, want)
	}
	tasks, err := st.ReadTasks()
	if err != nil {
		t.Fatal(err)
	}
	if _, there := tasks["proj"]["#gone"]; there {
		t.Error("the task forgotten was made again")
	}

	// A write refused by anything else reads the tasks: the page shows the state another session wrote since, with the looks at the list
	// answered the tasks as they were so that none draws them for it, and the refusal stays.
	const refuse = "window.realFetch = fetch; fetch = (u, o) => (o?.method === 'PATCH' ? Promise.resolve(new Response('no', { status: 500 })) : realFetch(u, o))"
	s.floe(t, "task", "--project", project, "--task", "#other", "--state", "done", "--new")
	b.navigate("/tasks?project=proj&task=%23other")
	b.until("the state", "document.getElementById('task-state').value === 'done'")
	b.eval(refuse)
	release := b.staleReads("/api/tasks", "")
	s.floe(t, "task", "--project", project, "--task", "#other", "--state", "todo")
	begun := b.pollEnded()
	chooseValue(b, "task-state", "doing")
	// Read as the refusal's own read drew it, before a poll draws the tasks as they were again
	b.until("the refusal", "!document.getElementById('error').hidden && document.getElementById('task-state').value === 'todo'")
	b.staleOwn(begun)
	release()
	if got, want := b.eval("document.getElementById('task-state').value + ' | ' + document.getElementById('error').textContent"), "todo | Failed to change the state: no"; got != want {
		t.Errorf("refused by another reason: %q, want %q", got, want)
	}

	// The archive button the same.
	s.floe(t, "task", "--project", project, "--task", "#other", "--state", "done")
	b.navigate("/tasks?project=proj&task=%23other")
	b.until("the button", "!document.getElementById('task-archive').hidden")
	b.eval(refuse)
	release = b.staleReads("/api/tasks", "")
	s.floe(t, "task", "--project", project, "--task", "#other", "--state", "todo")
	begun = b.pollEnded()
	b.eval("document.getElementById('task-archive').click()")
	b.until("the refusal", "!document.getElementById('error').hidden && document.getElementById('task-archive').hidden")
	b.staleOwn(begun)
	release()
	if got, want := b.eval("document.getElementById('task-archive').hidden + ' | ' + document.getElementById('error').textContent"), "true | Failed to save: no"; got != want {
		t.Errorf("the button refused by another reason: %q, want %q", got, want)
	}

	// A task a page names with no row is not there: its page says so, and has no state to change.
	b.navigate("/tasks?project=proj&task=%23pages")
	b.until("not there", "!document.getElementById('task-missing').hidden")
	if tasks, err = st.ReadTasks(); err != nil || tasks["proj"]["#pages"].State != "" {
		t.Errorf("a page's task of no row was made: %v, %v", tasks, err)
	}
}
