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

// TestUIComments chooses a place of the page by the bar's Comments: a link pressed meanwhile moves nothing, a box
// pressed opens a card on it in the pane's comments' tab, headed by the server's head of it, the box outlined in the
// page; a link pressed is its place's. Sent, it is kept; Show in page lights its box. Escape in the page ends the choosing, the focus back on Comments.
// A send refused as of an older version keeps the words written.
func TestUIComments(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := commentsSite(t)
	b := s.b
	b.navigate("/a/comments/")
	pressed := "document.getElementById('comments-show')?.getAttribute('aria-pressed')"
	b.until("the bar's Comments", pressed+" === 'false'")
	b.eval("document.getElementById('comments-show').click()")
	b.until("choosing", pressed+" === 'true'")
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
	b.until("the new card", "document.getElementById('comment-new') !== null && "+pressed+" === 'false'")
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

	// Escape pressed in the page ends the choosing
	b.eval("document.getElementById('comments-show').click()")
	b.untilInFrame("the page choosing", "document.documentElement.hasAttribute('data-floe-choosing')")
	b.eval("document.getElementById('frame').focus()")
	b.inFrame(noteBox + ".focus()")
	b.pressKey(kb.Escape)
	b.until("choosing ended by Escape", pressed+" === 'false'")
	b.untilFocus("Escape", "comments-show")
	b.untilInFrame("the page not choosing", "!document.documentElement.hasAttribute('data-floe-choosing')")
	if got := b.inFrame("String(document.querySelectorAll('[tabindex], [data-floe-at-tab], [data-floe-at-pointed]').length)"); got != "0" {
		t.Errorf("%s boxes keep the choosing's focus or mark", got)
	}
	// A place named while not choosing opens nothing
	b.inFrame("window.parent.postMessage({ commentOpen: " + noteBox + ".getAttribute('data-floe-at'), pagePath: location.pathname }, '*')")
	never(t, "a card opened not choosing", func() bool {
		return b.eval("String(document.getElementById('comment-new') !== null)") == "true"
	})

	// Escape pressed with the focus on the bar's Comments ends the choosing too
	b.eval("document.getElementById('comments-show').click()")
	b.untilInFrame("the page choosing", "document.documentElement.hasAttribute('data-floe-choosing')")
	b.eval("document.getElementById('comments-show').focus()")
	b.pressKey(kb.Escape)
	b.until("choosing ended by Escape on the button", pressed+" === 'false'")
	b.untilInFrame("the page not choosing", "!document.documentElement.hasAttribute('data-floe-choosing')")

	// The latest no longer taking comments (its places' table gone) ends the choosing, read as the pane waits for the
	// comment's reply
	b.eval("document.getElementById('comments-show').click()")
	b.untilInFrame("the page choosing", "document.documentElement.hasAttribute('data-floe-choosing')")
	kept, err := filepath.Glob(filepath.Join(s.Dir, "store", "comments", "*", "items.json"))
	if err != nil || len(kept) != 1 {
		t.Fatalf("items.json of comments: %v %v", kept, err)
	}
	if err := os.Rename(kept[0], kept[0]+".off"); err != nil {
		t.Fatal(err)
	}
	b.until("the choosing ended as the page takes none", "document.getElementById('comments-show')?.getAttribute('aria-pressed') === null")
	b.untilInFrame("the page not choosing", "!document.documentElement.hasAttribute('data-floe-choosing')")
	if err := os.Rename(kept[0]+".off", kept[0]); err != nil {
		t.Fatal(err)
	}
	b.until("the page taking comments again", pressed+" === 'false'")

	// A send refused as of an older version holds the card, its words kept
	b.eval(`(() => {
		const f = window.fetch;
		window.fetch = (url, init) => init?.method === 'POST' && String(url).endsWith('/comments')
			? Promise.resolve(new Response('{}', { status: 409 }))
			: f(url, init);
	})()`)
	b.eval("document.getElementById('comments-show').click()")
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
	if err := os.Remove(kept[0]); err != nil {
		t.Fatal(err)
	}
	b.navigate("/a/old/")
	b.until("the dimmed Comments", "document.getElementById('comments-show')?.getAttribute('aria-pressed') === null")
	b.eval("document.getElementById('comments-show').click()")
	b.until("why in the pane", "document.getElementById('comments-cannot')?.textContent.includes('floe rebuild')")
	never(t, "choosing on a page of no places kept", func() bool {
		return b.inFrame("document.documentElement.hasAttribute('data-floe-choosing')") == "true"
	})

	b.navigate("/a/comments/?raw")
	b.until("the page alone", "document.readyState === 'complete'")
	b.eval("window.postMessage({ commentMarks: true }, '*')")
	never(t, "choosing in the page alone", func() bool {
		return b.eval("String(document.documentElement.hasAttribute('data-floe-choosing'))") == "true"
	})
}

// TestUICommentsAlone comments on a page of no question: no pane till a place is chosen, and none again as the card is
// given up; a comment sent keeps it, and the count beside Comments opens and closes it, the focus back on the count as
// its close button closes it. A comment begun with words keeps Comments from choosing another place: it goes back to it.
func TestUICommentsAlone(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := commentsSite(t)
	b := s.b
	s.floe(t, "publish", s.write(t, "alone.yaml", strings.Replace(commentsPage, "      - asks:\n          - {id: layout, question: Which layout?, options: [One, Two]}\n", "", 1)), "--slug", "alone")
	b.navigate("/a/alone/")
	pressed := "document.getElementById('comments-show')?.getAttribute('aria-pressed')"
	pane := "document.getElementById('answers') !== null"
	b.until("the bar's Comments", pressed+" === 'false'")
	never(t, "a pane of no comment", func() bool { return b.eval("String("+pane+")") == "true" })
	if got := b.eval("String(document.getElementById('comments-open'))"); got != "null" {
		t.Errorf("the count of no comment: %s", got)
	}

	b.eval("document.getElementById('comments-show').click()")
	b.clickInFrame("the note", noteBox)
	b.untilFocus("a place chosen", "comment-new_text")
	b.pressIn("comment-new", "Cancel")
	b.until("no pane as the card is given up", "!("+pane+")")
	b.untilFocus("the card given up with the pane", "comments-show")

	b.eval("document.getElementById('comments-show').click()")
	b.clickInFrame("the note", noteBox)
	b.untilFocus("a place chosen", "comment-new_text")
	b.fill("#comment-new_text", "Half")
	b.eval("document.getElementById('comments-show').click()")
	never(t, "choosing with a comment begun", func() bool {
		return b.inFrame("String(document.documentElement.hasAttribute('data-floe-choosing'))") == "true"
	})
	b.untilFocus("back to the comment begun", "comment-new_text")
	b.pressIn("comment-new", "Send")
	b.until("the count", "document.getElementById('comments-open')?.textContent === '1' && document.getElementById('comments-open').getAttribute('aria-expanded') === 'true'")
	b.until("the focus on the card sent", "document.activeElement?.dataset.comment !== undefined")

	b.eval("document.getElementById('answers-hide').click()")
	b.until("the pane closed", "!("+pane+")")
	b.untilFocus("the close", "comments-open")
	b.eval("document.getElementById('comments-open').click()")
	b.until("the pane at the comments", pane+" && document.getElementById('comments-open').getAttribute('aria-expanded') === 'true' && document.querySelectorAll('#answers [data-comment]').length === 1")
	b.eval("document.getElementById('comments-open').click()")
	b.until("the pane closed by the count", "!("+pane+")")

	// The last comment deleted takes the pane with it, the focus back on Comments
	b.eval("document.getElementById('comments-open').click()")
	b.until("the pane at the comments", pane)
	b.pressIn("answers", "Delete")
	b.until("no pane of no comment", "!("+pane+") && document.getElementById('comments-open') === null")
	b.untilFocus("the last comment deleted", "comments-show")
}

// TestUICommentsNarrow chooses a place in a narrow window, where the page's menu holds Comments: it closes the pane
// over the page, shows pressed in the menu while choosing, ends by a second press or Escape, the focus then back on the
// menu's button, and a place chosen opens the pane at its card.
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

	// The count's item in the menu opens the pane at the comments
	b.eval(menu + ".click()")
	see := "document.querySelector('[data-testid=comment-see-item]')"
	b.until("the count in the menu", see+" !== null")
	b.eval(see + ".click()")
	b.until("the pane at the comments", "document.getElementById('answers') !== null && document.getElementById('answers-tab-comments')?.getAttribute('aria-selected') === 'true'")
}
