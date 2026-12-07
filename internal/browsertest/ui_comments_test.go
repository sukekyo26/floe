package browsertest_test

import (
	"encoding/json"
	"os"
	"path/filepath"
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

// TestUIComments chooses a place of the page by the bar's Comments of a page of no comment: a link pressed meanwhile
// moves nothing, choosing its place; a box pressed opens a card on it in the pane's comments' tab, headed by the
// server's head of it, the box outlined in the page. Sent, it is kept; Show in page lights its box. Comments then opens
// the comments, and the pane's Add a comment chooses, which Escape, in the page or not, and a second press end.
// A send refused as of an older version keeps the words written.
func TestUIComments(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := commentsSite(t)
	b := s.b
	b.navigate("/a/comments/")
	pressed := "document.getElementById('comments-show')?.getAttribute('aria-pressed')"
	b.until("the bar's Comments", pressed+" === 'false'")
	// Started by the bar's Comments, Escape gives the focus back to it, Add a comment in sight in the pane or not
	b.eval("document.getElementById('answers-tab-comments').click()")
	b.until("Add a comment", "document.getElementById('comments-add') !== null")
	b.eval("document.getElementById('comments-show').click()")
	b.until("choosing", pressed+" === 'true'")
	b.untilInFrame("the page choosing", "document.documentElement.hasAttribute('data-floe-choosing')")
	b.eval("document.getElementById('frame').focus()")
	b.inFrame(noteBox + ".focus()")
	b.pressKey(kb.Escape)
	b.untilFocus("Escape of a choosing the bar started", "comments-show")
	b.eval("document.getElementById('comments-show').click()")
	b.untilInFrame("the page choosing", "document.documentElement.hasAttribute('data-floe-choosing')")

	b.clickInFrame("the link", "document.querySelector('a[href=\"/\"]')")
	never(t, "a link pressed while choosing moved the frame", func() bool {
		return b.eval("location.pathname") != "/a/comments/" || b.inFrame("location.pathname") != "/a/comments/"
	})
	// The link is in the text's place, which it chooses
	b.until("the card of the text", "document.getElementById('comment-new')?.dataset.commentNew.endsWith('/text')")
	b.pressIn("comment-new", "Cancel")
	b.until("the card given up", "document.getElementById('comment-new') === null")
	b.untilFocus("the card given up in the pane", "answers-title")
	b.eval("document.getElementById('comments-show').click()")
	b.untilInFrame("the page choosing", "document.documentElement.hasAttribute('data-floe-choosing')")

	b.clickInFrame("the note", noteBox)
	// Once a comment is begun, Comments opens and closes the pane at the comments, and Add a comment chooses
	b.until("the new card", "document.getElementById('comment-new') !== null && "+pressed+" === null && document.getElementById('comments-show').getAttribute('aria-expanded') === 'true'")
	b.untilFocus("a place chosen", "comment-new_text")
	b.until("the tab of comments", "document.getElementById('answers-tab-comments')?.getAttribute('aria-selected') === 'true' && document.getElementById('answers-title').textContent === 'Comments'")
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

	b.inFrame("scrollTo(0, document.body.scrollHeight)")
	b.eval("document.querySelector('[data-testid=comment-show]').click()")
	b.untilInFrame("the note lit", noteBox+".hasAttribute('data-floe-at-lit')")

	// Escape pressed in the page ends the choosing Add a comment started
	add := "document.getElementById('comments-add')?.getAttribute('aria-pressed')"
	b.eval("document.getElementById('comments-add').click()")
	b.until("choosing by Add a comment", add+" === 'true'")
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
	choosing := "document.documentElement.hasAttribute('data-floe-choosing')"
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

	// Comments of a page with a comment opens and closes the pane at the comments, choosing nothing
	b.eval("document.getElementById('answers-tab-answers').click()")
	b.eval("document.getElementById('comments-show').click()")
	b.until("the comments' tab by Comments", "document.getElementById('answers-tab-comments')?.getAttribute('aria-selected') === 'true' && document.getElementById('comments-show').getAttribute('aria-expanded') === 'true'")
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

// TestUICommentsAlone comments on a page of no question: no pane till a place is chosen, and none again as the card is
// given up, the focus back on Comments. A comment begun with words keeps Add a comment from choosing another place: it
// goes back to it. Sent, the focus is on its card, and Comments, with its count, opens and closes the pane, the focus
// back on it as the pane's close button closes it; the last comment deleted takes the pane with it.
func TestUICommentsAlone(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := commentsSite(t)
	b := s.b
	s.floe(t, "publish", s.write(t, "alone.yaml", strings.Replace(commentsPage, "      - asks:\n          - {id: layout, question: Which layout?, options: [One, Two]}\n", "", 1)), "--slug", "alone")
	b.navigate("/a/alone/")
	pressed := "document.getElementById('comments-show')?.getAttribute('aria-pressed')"
	expanded := "document.getElementById('comments-show')?.getAttribute('aria-expanded')"
	pane := "document.getElementById('answers') !== null"
	b.until("the bar's Comments", pressed+" === 'false'")
	never(t, "a pane of no comment", func() bool { return b.eval("String("+pane+")") == "true" })

	b.eval("document.getElementById('comments-show').click()")
	b.clickInFrame("the note", noteBox)
	b.untilFocus("a place chosen", "comment-new_text")
	b.pressIn("comment-new", "Cancel")
	b.until("no pane as the card is given up", "!("+pane+") && "+pressed+" === 'false'")
	b.untilFocus("the card given up with the pane", "comments-show")

	b.eval("document.getElementById('comments-show').click()")
	b.clickInFrame("the note", noteBox)
	b.untilFocus("a place chosen", "comment-new_text")
	b.fill("#comment-new_text", "Half")
	b.eval("document.getElementById('comment-new_text').blur()")
	b.eval("document.getElementById('comments-add').click()")
	b.untilFocus("back to the comment begun", "comment-new_text")
	b.until("the comment begun read out", "document.getElementById('comments-choosing').textContent.includes('begun')")
	never(t, "choosing with a comment begun", func() bool {
		return b.inFrame("String(document.documentElement.hasAttribute('data-floe-choosing'))") == "true"
	})
	b.pressIn("comment-new", "Send")
	b.until("the count", "document.getElementById('comments-show').textContent.includes('1') && "+expanded+" === 'true' && "+pressed+" === null")
	b.until("the focus on the card sent", "document.activeElement?.dataset.comment !== undefined")

	b.eval("document.getElementById('answers-hide').click()")
	b.until("the pane closed", "!("+pane+") && "+expanded+" === 'false'")
	b.untilFocus("the close", "comments-show")
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane at the comments", pane+" && "+expanded+" === 'true' && document.querySelectorAll('#answers [data-comment]').length === 1")
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane closed by Comments", "!("+pane+")")

	// The last comment deleted takes the pane with it, the focus back on Comments, which chooses again
	b.eval("document.getElementById('comments-show').click()")
	b.until("the pane at the comments", pane)
	b.pressIn("answers", "Delete")
	b.until("no pane of no comment", "!("+pane+") && "+pressed+" === 'false'")
	b.untilFocus("the last comment deleted", "comments-show")
}

// TestUICommentsNarrow chooses a place in a narrow window, where the page's menu holds Comments: it closes the pane
// over the page, shows pressed in the menu while choosing, ends by a second press or Escape, the focus then back on the
// menu's button, and a place chosen opens the pane at its card. Once there is a comment, the menu's Comments opens the
// pane at the comments.
func TestUICommentsNarrow(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := commentsSite(t)
	b := s.b
	b.size(390, 800, false)
	b.navigate("/a/comments/")
	menu := "document.querySelector('[data-menu-id=\"bar:frame-actions\"] > summary')"
	item := "document.querySelector('[data-testid=comment-item]')"
	choosing := "document.documentElement.hasAttribute('data-floe-choosing')"
	b.until("the bar's menu", menu+" !== null && document.getElementById('answers-show') !== null")
	if got := b.eval("String(document.getElementById('comments-show')?.getClientRects().length)"); got != "0" {
		t.Errorf("the bar's Comments shows in a narrow window: %s", got)
	}
	pick := func() {
		b.eval(menu + ".click()")
		b.until("Comments in the menu", item+" !== null")
		b.eval(item + ".click()")
	}
	b.eval("document.getElementById('answers-show').click()")
	b.until("the pane over the page", "document.getElementById('answers') !== null")
	pick()
	b.until("the pane closed to choose", "document.getElementById('answers') === null")
	b.untilInFrame("the page choosing", choosing)
	b.eval(menu + ".click()")
	b.until("Comments pressed in the menu", item+"?.getAttribute('aria-pressed') === 'true'")
	b.eval(item + ".click()")
	b.untilInFrame("the choosing ended by a second press", "!"+choosing)

	pick()
	b.untilInFrame("the page choosing", choosing)
	b.eval("document.getElementById('frame').focus()")
	b.inFrame(noteBox + ".focus()")
	b.pressKey(kb.Escape)
	b.untilInFrame("the choosing ended by Escape", "!"+choosing)
	b.until("the focus on the menu's button", "document.activeElement === "+menu)

	pick()
	b.clickInFrame("the note", noteBox)
	b.until("the pane at the new card", "document.getElementById('answers') !== null && document.getElementById('comment-new') !== null")
	b.fill("#comment-new_text", "Narrow")
	b.pressIn("comment-new", "Send")
	b.until("the comment kept", "document.querySelectorAll('#answers [data-comment]').length === 1")
	b.eval("document.getElementById('answers-hide').click()")
	b.until("the pane closed", "document.getElementById('answers') === null")

	// The menu's Comments then opens the pane at the comments, where Add a comment closes it to choose
	b.eval(menu + ".click()")
	b.until("Comments 1 in the menu", item+"?.textContent.includes('1') && "+item+".getAttribute('aria-pressed') === null")
	b.eval(item + ".click()")
	b.until("the pane at the comments", "document.getElementById('answers') !== null && document.getElementById('answers-tab-comments')?.getAttribute('aria-selected') === 'true'")
	b.eval("document.getElementById('comments-add').click()")
	b.until("the pane closed to choose", "document.getElementById('answers') === null")
	b.untilInFrame("the page choosing", choosing)
	// The menu's Comments shows the choosing pressed, and ends it, opening nothing
	b.eval(menu + ".click()")
	b.until("Comments pressed in the menu", item+"?.getAttribute('aria-pressed') === 'true'")
	b.eval(item + ".click()")
	b.untilInFrame("the choosing ended by the menu", "!"+choosing)
	never(t, "the pane opened by ending the choosing", func() bool {
		return b.eval("String(document.getElementById('answers') !== null)") == "true"
	})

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
