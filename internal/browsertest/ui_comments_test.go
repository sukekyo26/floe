package browsertest_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/chromedp/chromedp/kb"
)

// commentsPage asks a question and has places to comment on: a note, a text with a link to the list, and more under
// it, for the page to scroll.
const commentsPage = `template: report
lang: en
title: Comments
sections:
  - parts:
      - asks:
          - {id: layout, question: Which layout?, options: [One, Two]}
      - note: {title: Mind, text: Ask the password again first.}
      - text: 'A link [to the list](/) in a paragraph.'
      - html: '<div style="height: 2000px"></div>'
`

// commentsSite is a site with commentsPage published as comments, its tab as wide as the pane goes beside the page.
func commentsSite(t *testing.T) *site {
	t.Helper()

	s := newSite(t)
	s.floe(t, "publish", s.write(t, "comments.yaml", commentsPage), "--slug", "comments")
	s.b.size(1280, 800, false)
	return s
}

// noteBox is the place of the note in the page in the frame.
const noteBox = "document.querySelector('[data-floe-at$=\"/note\"]')"

// clickInFrame clicks the middle of what expr is in the page in the frame, as a mouse does.
func (b *browser) clickInFrame(what, expr string) {
	b.t.Helper()

	b.untilInFrame(what, expr+" !== null")
	b.inFrame(expr + ".scrollIntoView({ block: 'center' })")
	var r rect
	if err := json.Unmarshal([]byte(b.inFrame("JSON.stringify("+expr+".getBoundingClientRect())")), &r); err != nil {
		b.t.Fatal(err)
	}
	box := b.rect("document.getElementById('frame')")
	b.click(box.X+r.X+r.Width/2, box.Y+r.Y+r.Height/2)
}

// comments is what floe answers prints of the comments of the page slug: each its pointer and words.
func (s *site) comments(t *testing.T, slug string) string {
	t.Helper()

	var got struct {
		Comments []struct{ Pointer, Text string }
	}
	if err := json.Unmarshal([]byte(s.floe(t, "answers", slug)), &got); err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(got.Comments))
	for _, c := range got.Comments {
		out = append(out, c.Pointer+"="+c.Text)
	}
	return strings.Join(out, " ")
}

// TestUIComments comments on a page with a question: the bar's Comments opens the pane at the comments, choosing
// nothing, and the pane's Add a comment chooses a place of the page: a link pressed meanwhile moves nothing, choosing
// its place; a box pressed opens a card on it, headed by the server's head of it, the box outlined in the page. Sent,
// it is kept, the pane not scrolled; Show in page lights its box. Escape, in the page or not, a second press and the
// pane closing end the choosing. A send refused as of an older version keeps the words written.
func TestUIComments(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := commentsSite(t)
	b := s.b
	b.navigate("/a/comments/")
	expanded := "document.getElementById('comments-show')?.getAttribute('aria-expanded')"
	choosing := "document.documentElement.hasAttribute('data-floe-choosing')"
	b.until("the pane at the answers", "document.getElementById('answers-title')?.textContent === 'Answers' && "+expanded+" === 'false'")
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane at the comments", "document.getElementById('comments-add') !== null && document.getElementById('comments-none') !== null && "+expanded+" === 'true'")
	never(t, "Comments chose", func() bool { return b.inFrame("String("+choosing+")") == "true" })
	if got := b.eval("String(document.getElementById('comments-show').getAttribute('aria-pressed'))"); got != "null" {
		t.Errorf("Comments shows pressed: %q", got)
	}
	b.eval("document.getElementById('comments-add').click()")
	b.untilInFrame("the page choosing", choosing)

	b.clickInFrame("the link", "document.querySelector('a[href=\"/\"]')")
	never(t, "a link pressed while choosing moved the frame", func() bool {
		return b.eval("location.pathname") != "/a/comments/" || b.inFrame("location.pathname") != "/a/comments/"
	})
	// The link is in the text's place, which it chooses
	b.until("the card of the text", "document.getElementById('comment-new')?.dataset.commentNew.endsWith('/text')")
	b.pressIn("comment-new", "Cancel")
	b.until("the card given up", "document.getElementById('comment-new') === null")
	b.untilFocus("the card given up in the pane", "answers-title")
	b.eval("document.getElementById('comments-add').click()")
	b.untilInFrame("the page choosing", choosing)

	b.clickInFrame("the note", noteBox)
	b.until("the new card", "document.getElementById('comment-new') !== null && "+expanded+" === 'true'")
	b.untilFocus("a place chosen", "comment-new_text")
	b.until("the pane at the comments", "document.getElementById('answers-title').textContent === 'Comments'")
	pointer := b.inFrame(noteBox + ".getAttribute('data-floe-at')")
	if got := b.eval("document.getElementById('comment-new').dataset.commentNew"); got != pointer {
		t.Errorf("the card is of %q, the note is %q", got, pointer)
	}
	b.until("the place's head", "document.getElementById('comment-new_head').textContent !== ''")
	b.untilInFrame("the note outlined", noteBox+".hasAttribute('data-floe-at-picked') && !document.documentElement.hasAttribute('data-floe-choosing')")

	b.fill("#comment-new_text", "Ask it once")
	b.pressIn("comment-new", "Send")
	b.until("the comment kept", "document.getElementById('comment-new') === null && document.querySelectorAll('#answers [data-comment]').length === 1")
	if got := s.comments(t, "comments"); got != pointer+"=Ask it once" {
		t.Errorf("kept %q", got)
	}
	b.untilInFrame("the outline gone", "!"+noteBox+".hasAttribute('data-floe-at-picked')")
	// The head is the questions' too: one is left to answer, before which nothing is to be told
	b.until("the question left, told over the comments", "document.getElementById('answers-confirm')?.dataset.state === 'todo' && document.getElementById('answers-say') === null")

	b.inFrame("scrollTo(0, document.body.scrollHeight)")
	b.eval("document.querySelector('[data-testid=comment-show]').click()")
	b.untilInFrame("the note lit", noteBox+".hasAttribute('data-floe-at-lit')")

	// Escape pressed in the page ends the choosing Add a comment started
	add := "document.getElementById('comments-add')?.getAttribute('aria-pressed')"
	if got := b.eval("document.getElementById('comments-add').textContent"); got != "Add a comment" {
		t.Errorf("Add a comment reads %q", got)
	}
	b.eval("document.getElementById('comments-add').click()")
	b.until("choosing by Add a comment, its words to stop", add+" === 'true' && document.getElementById('comments-add').textContent === 'Stop choosing'")
	b.untilInFrame("the page choosing", "document.documentElement.hasAttribute('data-floe-choosing')")
	b.eval("document.getElementById('frame').focus()")
	b.inFrame(noteBox + ".focus()")
	b.pressKey(kb.Escape)
	b.until("choosing ended by Escape", add+" === 'false'")
	b.untilFocus("Escape", "comments-add")
	b.untilInFrame("the page not choosing", "!document.documentElement.hasAttribute('data-floe-choosing')")
	if got := b.inFrame("String(document.querySelectorAll('[tabindex], [data-floe-at-tab], [data-floe-at-pointed]').length)"); got != "0" {
		t.Errorf("%s boxes keep the choosing's focus or mark", got)
	}
	// A place named while not choosing opens nothing
	b.inFrame("window.parent.postMessage({ commentOpen: " + noteBox + ".getAttribute('data-floe-at'), pagePath: location.pathname }, '*')")
	never(t, "a card opened not choosing", func() bool {
		return b.eval("String(document.getElementById('comment-new') !== null)") == "true"
	})

	// Escape pressed with the focus on the button ends the choosing too; a second press does as well
	b.eval("document.getElementById('comments-add').click()")
	b.untilInFrame("the page choosing", "document.documentElement.hasAttribute('data-floe-choosing')")
	b.eval("document.getElementById('comments-add').focus()")
	b.pressKey(kb.Escape)
	b.until("choosing ended by Escape on the button", add+" === 'false'")
	b.untilInFrame("the page not choosing", "!document.documentElement.hasAttribute('data-floe-choosing')")
	b.eval("document.getElementById('comments-add').click()")
	b.until("choosing", add+" === 'true'")
	b.eval("document.getElementById('comments-add').click()")
	b.untilInFrame("the choosing ended by a second press", "!document.documentElement.hasAttribute('data-floe-choosing')")

	// In a wide window the pane closing, by Comments or its close button, ends the choosing Add a comment started
	b.eval("document.getElementById('comments-add').click()")
	b.untilInFrame("the page choosing", choosing)
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane closed by Comments", "document.getElementById('answers') === null")
	b.untilInFrame("the choosing ended with the pane", "!"+choosing)
	b.eval("document.getElementById('comments-show').click()")
	b.eval("document.getElementById('comments-add').click()")
	b.untilInFrame("the page choosing", choosing)
	b.eval("document.getElementById('answers-hide').click()")
	b.untilInFrame("the choosing ended with the pane closed", "!"+choosing)
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane", "document.getElementById('comments-add') !== null")
	// The pane turned to the questions by the bar's Answers ends it too, Add a comment gone
	b.eval("document.getElementById('comments-add').click()")
	b.untilInFrame("the page choosing", choosing)
	b.eval("document.getElementById('answers-show').click()")
	b.until("the pane at the answers", "document.getElementById('answers-title')?.textContent === 'Answers'")
	b.untilInFrame("the choosing ended with the comments out of the pane", "!"+choosing)
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane at the comments", add+" === 'false'")

	ans := "document.getElementById('answers-show')?.getAttribute('aria-expanded')"
	// The pane has no tabs: the bar's Answers and Comments switch it between the questions and the comments, the one it
	// shows closing it, the focus then back on it after the close button
	if got := b.eval("String(document.querySelector('#answers [role=tab]'))"); got != "null" {
		t.Errorf("the pane has a tab: %s", got)
	}
	b.eval("document.getElementById('answers-show').click()")
	b.until("the pane switched to the answers", "document.getElementById('answers-title')?.textContent === 'Answers' && "+ans+" === 'true' && "+expanded+" === 'false'")
	b.eval("document.getElementById('answers-hide').click()")
	b.untilFocus("the close of the answers", "answers-show")
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane at the comments", "document.getElementById('answers-title')?.textContent === 'Comments' && "+expanded+" === 'true'")
	b.eval("document.getElementById('answers-show').click()")
	b.until("the pane switched to the answers", "document.getElementById('answers-title')?.textContent === 'Answers'")
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane switched to the comments", "document.getElementById('answers-title')?.textContent === 'Comments' && "+ans+" === 'false'")
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane closed by Comments", "document.getElementById('answers') === null")
	if got := b.inFrame("String(document.documentElement.hasAttribute('data-floe-choosing'))"); got != "false" {
		t.Errorf("Comments of a page with a comment chose: %s", got)
	}
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane at the comments", "document.getElementById('comments-add') !== null")

	// The latest no longer taking comments (its places' table gone) ends the choosing, read as the pane waits for the
	// comment's reply
	b.eval("document.getElementById('comments-add').click()")
	b.untilInFrame("the page choosing", "document.documentElement.hasAttribute('data-floe-choosing')")
	kept, err := filepath.Glob(filepath.Join(s.Dir, "store", "comments", "*", "items.json"))
	if err != nil || len(kept) != 1 {
		t.Fatalf("items.json of comments: %v %v", kept, err)
	}
	if err := os.Rename(kept[0], kept[0]+".off"); err != nil {
		t.Fatal(err)
	}
	b.until("the choosing ended as the page takes none", "document.getElementById('comments-add') === null")
	b.untilInFrame("the page not choosing", "!document.documentElement.hasAttribute('data-floe-choosing')")
	if err := os.Rename(kept[0]+".off", kept[0]); err != nil {
		t.Fatal(err)
	}
	b.until("the page taking comments again", add+" === 'false'")

	// A send refused as of an older version holds the card, its words kept
	b.eval(`(() => {
		const f = window.fetch;
		window.fetch = (url, init) => init?.method === 'POST' && String(url).endsWith('/comments')
			? Promise.resolve(new Response('{}', { status: 409 }))
			: f(url, init);
	})()`)
	b.eval("document.getElementById('comments-add').click()")
	b.clickInFrame("the note", noteBox)
	b.until("the new card", "document.getElementById('comment-new') !== null")
	b.fill("#comment-new_text", "Kept")
	b.pressIn("comment-new", "Send")
	b.until("the newer version asked for", "document.getElementById('answers-newer') !== null")
	if got := b.eval("document.getElementById('comment-new_text').value"); got != "Kept" {
		t.Errorf("the words after a refusal are %q", got)
	}
}

// TestUICommentsNone shows no Comments where the page takes none: a linked HTML page and a linked data file. A page
// stored before its places were kept (no items.json) shows it dimmed, which opens the pane at why. The page alone
// takes no choosing.
func TestUICommentsNone(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := commentsSite(t)
	b := s.b
	s.floe(t, "publish", "--link", s.write(t, "site/h.html", "<!doctype html><title>h</title><p>h</p>"), "--slug", "h")
	s.floe(t, "publish", "--link", s.write(t, "linked/l.yaml", commentsPage), "--slug", "l")
	for _, slug := range []string{"h", "l"} {
		b.navigate("/a/" + slug + "/")
		b.untilInFrame("the page "+slug, "document.readyState === 'complete'")
		never(t, "Comments on "+slug, func() bool {
			return b.eval("String(document.getElementById('comments-show') !== null)") == "true"
		})
	}

	s.floe(t, "publish", s.write(t, "old.yaml", commentsPage), "--slug", "old")
	kept, err := filepath.Glob(filepath.Join(s.Dir, "store", "old", "*", "items.json"))
	if err != nil || len(kept) != 1 {
		t.Fatalf("items.json of old: %v %v", kept, err)
	}
	if err = os.Remove(kept[0]); err != nil {
		t.Fatal(err)
	}
	b.navigate("/a/old/")
	b.until("the dimmed Comments", "document.getElementById('comments-show')?.getAttribute('aria-pressed') === null")
	b.eval("document.getElementById('comments-show').click()")
	b.until("why in the pane", "document.getElementById('comments-cannot')?.textContent.includes('floe rebuild')")
	never(t, "choosing on a page of no places kept", func() bool {
		return b.inFrame("document.documentElement.hasAttribute('data-floe-choosing')") == "true"
	})

	s.floe(t, "publish", s.write(t, "old-alone.yaml", strings.Replace(commentsPage, "      - asks:\n          - {id: layout, question: Which layout?, options: [One, Two]}\n", "", 1)), "--slug", "old-alone")
	kept, err = filepath.Glob(filepath.Join(s.Dir, "store", "old-alone", "*", "items.json"))
	if err != nil || len(kept) != 1 {
		t.Fatalf("items.json of old-alone: %v %v", kept, err)
	}
	if err = os.Remove(kept[0]); err != nil {
		t.Fatal(err)
	}
	b.navigate("/a/old-alone/")
	b.until("the dimmed Comments", "document.getElementById('comments-show')?.getAttribute('aria-pressed') === null")
	if got := b.eval("[document.getElementById('comments-show').getAttribute('aria-expanded'), document.getElementById('comments-show').getAttribute('aria-controls'), document.getElementById('answers')].join(' ')"); got != "false  " {
		t.Errorf("Comments of a page of no pane: expanded, controls and pane %q", got)
	}
	b.eval("document.getElementById('comments-show').click()")
	b.until("why in the pane, Comments expanded", "document.getElementById('comments-cannot') !== null && document.getElementById('comments-show').getAttribute('aria-expanded') === 'true'")

	b.navigate("/a/comments/?raw")
	b.until("the page alone", "document.readyState === 'complete'")
	b.eval("window.postMessage({ commentMarks: true }, '*')")
	never(t, "choosing in the page alone", func() bool {
		return b.eval("String(document.documentElement.hasAttribute('data-floe-choosing'))") == "true"
	})
}

// TestUICommentsAlone comments on a page of no question: no pane of itself while there is no comment, Comments opening
// it, empty but for Add a comment. A comment begun with words keeps Add a comment from choosing another place: it goes
// back to it. Sent, the focus is on its card where it is, the pane not scrolled, the cards above it in sight. The last
// comment deleted leaves the pane shown, however it was opened; its close button gives the focus back to Comments.
func TestUICommentsAlone(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := commentsSite(t)
	b := s.b
	s.floe(t, "publish", s.write(t, "alone.yaml", strings.Replace(commentsPage, "      - asks:\n          - {id: layout, question: Which layout?, options: [One, Two]}\n", "", 1)), "--slug", "alone")
	b.navigate("/a/alone/")
	expanded := "document.getElementById('comments-show')?.getAttribute('aria-expanded')"
	pane := "document.getElementById('answers') !== null"
	choosing := "document.documentElement.hasAttribute('data-floe-choosing')"
	b.until("the bar's Comments", expanded+" === 'false'")
	never(t, "a pane of no comment", func() bool { return b.eval("String("+pane+")") == "true" })

	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane by Comments", pane+" && document.getElementById('comments-none') !== null && document.getElementById('comments-add') !== null && "+expanded+" === 'true'")
	b.eval("document.getElementById('comments-add').click()")
	b.clickInFrame("the note", noteBox)
	b.untilFocus("a place chosen", "comment-new_text")
	b.pressIn("comment-new", "Cancel")
	b.until("the card given up, the pane kept", "document.getElementById('comment-new') === null && "+pane)
	b.untilFocus("the card given up", "answers-title")

	b.eval("document.getElementById('comments-add').click()")
	b.clickInFrame("the note", noteBox)
	b.untilFocus("a place chosen", "comment-new_text")
	b.fill("#comment-new_text", "Half")
	b.eval("document.getElementById('comment-new_text').blur()")
	b.eval("document.getElementById('comments-add').click()")
	b.untilFocus("back to the comment begun", "comment-new_text")
	b.until("the comment begun read out", "document.getElementById('comments-choosing').textContent.includes('begun')")
	never(t, "choosing with a comment begun", func() bool { return b.inFrame("String("+choosing+")") == "true" })
	b.pressIn("comment-new", "Send")
	b.until("the count", "document.getElementById('comments-show').textContent.includes('1') && "+expanded+" === 'true'")
	b.until("the focus on the card sent", "document.activeElement?.dataset.comment !== undefined")
	b.until("the words to tell the agent", "document.getElementById('answers-confirm')?.dataset.state === 'untold' && document.getElementById('answers-say') !== null")

	// In a window low enough for the pane to scroll under its head, the words to tell the agent in it, a card begun or
	// sent comes whole in sight, its fields and buttons too, the pane scrolled the least for it: not at all where it is
	// in sight, the cards above it staying
	b.size(1280, 520, false)
	whole := func(card string) string {
		return "(() => { const p = document.getElementById('answers-panel').getBoundingClientRect(), r = " + card + ".getBoundingClientRect(); return r.top >= p.top - 1 && r.bottom <= p.bottom + 1; })()"
	}
	last := "[...document.querySelectorAll('#answers [data-comment]')].at(-1)"
	scrollTop := "String(document.getElementById('answers-panel').scrollTop)"
	for i, place := range []string{"/text", "/note", "/text"} {
		before := b.eval(scrollTop)
		b.eval("document.getElementById('comments-add').click()")
		b.clickInFrame("a place", "document.querySelector('[data-floe-at$=\""+place+"\"]')")
		b.untilFocus("a place chosen", "comment-new_text")
		b.until("the place's head", "document.getElementById('comment-new_head').textContent !== ''")
		b.until("the card begun whole in sight", whole("document.getElementById('comment-new')"))
		// The least: not scrolled, or to the card's foot over the pane's by the gap of the cards, not touching it
		if got := b.eval("(() => { const p = document.getElementById('answers-panel'), c = document.getElementById('comment-new'), gap = p.getBoundingClientRect().bottom - c.getBoundingClientRect().bottom, margin = parseFloat(getComputedStyle(c).scrollMarginBottom); return String(p.scrollTop === " + before + " || (margin >= 8 && Math.abs(gap - margin) <= 2)); })()"); got != "true" {
			t.Errorf("the card begun scrolled more than the least from %s: %s", before, b.eval(scrollTop))
		}
		b.fill("#comment-new_text", "More "+strconv.Itoa(i))
		at := b.eval(scrollTop)
		b.pressIn("comment-new", "Send")
		b.until("the card sent", "document.querySelectorAll('#answers [data-comment]').length === "+strconv.Itoa(i+2)+" && document.activeElement === "+last)
		b.until("the card sent whole in sight", whole(last))
		// In sight as the card begun was, the pane not scrolled; held back only where the pane's end, shorter by the
		// card than by the comment written, comes up
		if got := b.eval(scrollTop); b.eval(got+" > "+at+" || "+got+" < "+at+" - 2") == "true" {
			t.Errorf("the pane scrolled from %s to %s as a comment was sent", at, got)
		}
	}
	if got := b.eval("const p = document.getElementById('answers-panel'); String(p.scrollTop > 0)"); got != "true" {
		t.Errorf("the pane never scrolled to a card: %s", got)
	}
	// Add a comment is over the cards, in sight as they scroll
	b.eval("const p = document.getElementById('answers-panel'); p.scrollTop = p.scrollHeight")
	if got := b.eval("const a = document.getElementById('comments-add'), r = a.getBoundingClientRect(); String(a.closest('#answers-panel') === null && r.top >= 0 && r.bottom <= innerHeight && a.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)))"); got != "true" {
		t.Errorf("Add a comment is out of sight as the cards scroll: %s", got)
	}
	b.size(1280, 800, false)

	// The last comment deleted leaves the pane the user opened, at Add a comment and the empty text, opened by Comments
	// or by a load of the page with the pane open
	deleteFirst := func() {
		b.eval("(() => { const e = [...document.querySelectorAll('#answers [data-comment] button')].find((e) => e.textContent === 'Delete'); e.focus(); e.click(); })()")
	}
	for n := 3; n >= 1; n-- {
		deleteFirst()
		b.until("a card fewer", "document.querySelectorAll('#answers [data-comment]').length === "+strconv.Itoa(n))
	}
	b.navigate("/a/alone/")
	b.until("the pane of the page loaded", pane+" && document.querySelectorAll('#answers [data-comment]').length === 1")
	deleteFirst()
	b.until("the pane kept empty", pane+" && document.getElementById('comments-none') !== null && document.getElementById('comments-add') !== null")
	b.untilFocus("the last gone", "answers-title")
	b.eval("document.getElementById('comments-add').click()")
	b.clickInFrame("the note", noteBox)
	b.untilFocus("a place chosen", "comment-new_text")
	b.fill("#comment-new_text", "Again")
	b.pressIn("comment-new", "Send")
	b.until("the card sent", "document.querySelectorAll('#answers [data-comment]').length === 1")
	b.navigate("/a/alone/")
	b.until("the pane of the page loaded", "document.querySelectorAll('#answers [data-comment]').length === 1")
	b.eval("document.getElementById('answers-hide').click()")
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane by Comments", pane)
	deleteFirst()
	b.until("the pane kept empty", pane+" && document.getElementById('comments-none') !== null")

	b.eval("document.getElementById('answers-hide').click()")
	b.until("the pane closed", "!("+pane+") && "+expanded+" === 'false'")
	b.untilFocus("the close", "comments-show")
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane at the comments", pane+" && "+expanded+" === 'true'")
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane closed by Comments", "!("+pane+")")
}

// TestUICommentsBeside opens a page of comments alone beside the list: the bar's Comments, named for the page whole,
// leads there, where the pane opens at the comments, of none yet.
func TestUICommentsBeside(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := commentsSite(t)
	b := s.b
	s.floe(t, "publish", s.write(t, "alone.yaml", strings.Replace(commentsPage, "      - asks:\n          - {id: layout, question: Which layout?, options: [One, Two]}\n", "", 1)), "--slug", "alone")
	b.navigate("/")
	b.until("the row", "document.querySelector('#list > li[data-slug=alone]') !== null")
	r := b.rect("document.querySelector('#list > li[data-slug=alone]')")
	b.click(r.X+10, r.Y+r.Height/2)
	b.until("Comments beside the list", "document.getElementById('read-comments') !== null")
	got := b.eval("const a = document.getElementById('read-comments'); [a.tagName, a.getAttribute('href'), a.getAttribute('aria-label'), String(document.getElementById('read-answers'))].join(' / ')")
	if want := "A / /a/alone/ / Comments 0. Comment on the page whole / null"; got != want {
		t.Errorf("Comments beside the list is %s, want %s", got, want)
	}
	r = b.rect("document.getElementById('read-comments')")
	b.click(r.X+r.Width/2, r.Y+r.Height/2)
	b.until("the pane at the comments on the page whole", "location.pathname === '/a/alone/' && document.getElementById('comments-add') !== null && document.getElementById('comments-none') !== null")
}

// TestUICommentsNarrow comments in a narrow window, where the page's menu holds Comments: it opens the pane over the
// page at the comments, and Add a comment closes it to choose; the menu's Comments shows the choosing pressed and ends
// it, opening nothing, as Escape does, the focus then on the menu's button; a place chosen opens the pane at its card.
// Narrowed while choosing in a wide window, the choosing stays, shown in the menu.
func TestUICommentsNarrow(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := commentsSite(t)
	b := s.b
	b.size(390, 800, false)
	b.navigate("/a/comments/")
	menu := "document.querySelector('[data-menu-id=\"bar:frame-actions\"] > summary')"
	item := "document.querySelector('[data-testid=comment-item]')"
	choosing := "document.documentElement.hasAttribute('data-floe-choosing')"
	pane := "document.getElementById('answers') !== null"
	b.until("the bar's menu", menu+" !== null && document.getElementById('answers-show') !== null")
	if got := b.eval("String(document.getElementById('comments-show')?.getClientRects().length)"); got != "0" {
		t.Errorf("the bar's Comments shows in a narrow window: %s", got)
	}
	fromMenu := func() {
		b.eval(menu + ".click()")
		b.until("Comments in the menu", item+" !== null")
		b.eval(item + ".click()")
	}
	add := func() {
		fromMenu()
		b.until("the pane at the comments", pane+" && document.getElementById('comments-add') !== null")
		never(t, "the menu's Comments chose", func() bool { return b.inFrame("String("+choosing+")") == "true" })
		b.eval("document.getElementById('comments-add').click()")
		b.until("the pane closed to choose", "!("+pane+")")
		b.untilInFrame("the page choosing", choosing)
	}
	add()
	b.eval(menu + ".click()")
	b.until("Comments pressed in the menu", item+"?.getAttribute('aria-pressed') === 'true'")
	b.eval(item + ".click()")
	b.untilInFrame("the choosing ended by the menu", "!"+choosing)
	never(t, "the pane opened by ending the choosing", func() bool { return b.eval("String("+pane+")") == "true" })

	add()
	b.eval("document.getElementById('frame').focus()")
	b.inFrame(noteBox + ".focus()")
	b.pressKey(kb.Escape)
	b.untilInFrame("the choosing ended by Escape", "!"+choosing)
	b.until("the focus on the menu's button", "document.activeElement === "+menu)

	add()
	b.clickInFrame("the note", noteBox)
	b.until("the pane at the new card", pane+" && document.getElementById('comment-new') !== null")
	b.fill("#comment-new_text", "Narrow")
	b.pressIn("comment-new", "Send")
	b.until("the comment kept", "document.querySelectorAll('#answers [data-comment]').length === 1")
	b.eval("document.getElementById('answers-hide').click()")
	b.until("the pane closed", "!("+pane+")")
	b.eval(menu + ".click()")
	b.until("Comments 1 in the menu", item+"?.textContent.includes('1') && "+item+".getAttribute('aria-pressed') === null")
	b.eval(menu + ".click()")

	// Narrowed while choosing in a wide window, the choosing stays, shown in the menu
	b.size(1280, 800, false)
	b.until("wide", "innerWidth === 1280")
	// The pane beside keeps its own open or closed, which a narrow window does not touch
	b.eval("document.getElementById('comments-add') ?? document.getElementById('comments-show').click()")
	b.until("the pane beside", "document.getElementById('comments-add') !== null")
	b.eval("document.getElementById('comments-add').click()")
	b.untilInFrame("the page choosing", choosing)
	b.size(390, 800, false)
	b.eval(menu + ".click()")
	b.until("Comments pressed in the menu", item+"?.getAttribute('aria-pressed') === 'true'")
	b.eval(item + ".click()")
	b.untilInFrame("the choosing ended by the menu", "!"+choosing)
}

// TestUICommentsTemplateField comments on a field a template draws itself, an item of handoff's next: chosen, it opens
// a card on its pointer and is outlined, and the comment is kept on it.
func TestUICommentsTemplateField(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	s.floe(t, "publish", s.write(t, "handoff.yaml",
		"template: handoff\nlang: en\ntitle: Handoff\ndate: 2026-12-08\nnext: [Ship it, Tell sales]\n"), "--slug", "handoff")
	s.b.size(1280, 800, false)
	b := s.b
	b.navigate("/a/handoff/")
	item := "document.querySelector('li[data-floe-at=\"#/next/0\"]')"
	b.until("the bar's Comments", "document.getElementById('comments-show') !== null")
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane at the comments", "document.getElementById('comments-add') !== null")
	b.eval("document.getElementById('comments-add').click()")
	b.untilInFrame("the page choosing", "document.documentElement.hasAttribute('data-floe-choosing')")
	b.clickInFrame("the item of next", item)
	b.until("the card of the item", "document.getElementById('comment-new')?.dataset.commentNew === '#/next/0'")
	b.untilInFrame("the item outlined", item+".hasAttribute('data-floe-at-picked')")
	b.until("the item's head", "document.getElementById('comment-new_head').textContent === 'Ship it'")
	b.fill("#comment-new_text", "Ship it on Monday")
	b.pressIn("comment-new", "Send")
	b.until("the comment kept", "document.getElementById('comment-new') === null")
	if got := s.comments(t, "handoff"); got != "#/next/0=Ship it on Monday" {
		t.Errorf("kept %q", got)
	}
}
