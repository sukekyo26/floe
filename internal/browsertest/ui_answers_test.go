package browsertest_test

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// answersPage asks four questions, one decided, and its script tells the frame what only the pane may: an answer, and
// the pane opened at a question it does not show. A place for a button the frame does not name gets none.
const answersPage = `template: report
lang: en
title: Asks
sections:
  - parts:
      - asks:
          - {id: layout, question: Which layout?, options: [One, Two], recommend: One}
          - {id: screens, question: Which screens?, options: [Wide, Narrow], many: true}
          - {id: colors, question: These colours?}
          - {id: day, question: Which day?, options: [Mon, Wed], decided: Wed}
      - html: |
          <span data-floe-ask-open="ghost" data-floe-ask-label="ghost"></span>
          <div style="height: 3000px"></div>
          <script>
            const to = (data) => parent.postMessage({ ...data, pagePath: location.pathname }, '*');
            addEventListener('load', () => {
              to({ answer: { id: 'layout', picked: [1] }, pageAnswer: { id: 'colors' } });
              to({ askOpen: 'day' });
            });
          </script>
`

// answersSite is a site with answersPage published as asks, its tab as wide as the pane goes beside the page.
func answersSite(t *testing.T) *site {
	t.Helper()

	s := newSite(t)
	s.floe(t, "publish", s.write(t, "asks.yaml", answersPage), "--slug", "asks")
	s.b.size(1280, 800, false)
	return s
}

// framed holds the frames' targets attached by inFrame, until the test ends: cancelling one's context closes it.
var framed = map[target.ID]context.Context{}

// inFrame is expr evaluated in the document of the page in the frame (?raw), "" while there is no such page. A page of
// floe is sandboxed, of an origin of its own: Chrome puts it in a target of its own, out of the tab's frame tree.
func (b *browser) inFrame(expr string) string {
	b.t.Helper()

	targets, err := chromedp.Targets(b.ctx)
	if err != nil {
		return ""
	}
	// Chrome is shared: the frames of other tests' tabs are among its targets, in browser contexts of their own.
	own := chromedp.FromContext(b.ctx).BrowserContextID
	for _, info := range targets {
		if info.Type != "iframe" || info.BrowserContextID != own || !strings.Contains(info.URL, "?raw") {
			continue
		}
		ctx, ok := framed[info.TargetID]
		if !ok {
			var cancel context.CancelFunc
			ctx, cancel = chromedp.NewContext(b.ctx, chromedp.WithTargetID(info.TargetID))
			// Attached first on its own context: the first run's context is the one whose end detaches it
			if _, err := chromedp.Run(ctx, chromedp.Evaluate[bool]("true")); err != nil {
				cancel()
				return ""
			}
			framed[info.TargetID] = ctx
			b.t.Cleanup(func() {
				cancel()
				delete(framed, info.TargetID)
			})
		}
		wait, stop := context.WithTimeout(ctx, time.Second)
		got, err := chromedp.Run(wait, chromedp.Evaluate[string]("String("+expr+")"))
		stop()
		if err != nil {
			return ""
		}
		return got
	}
	return ""
}

// untilInFrame waits until inFrame(expr) is true, and returns it.
func (b *browser) untilInFrame(what, expr string) string {
	b.t.Helper()

	var last string
	for deadline := time.Now().Add(waitLimit); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if last = b.inFrame(expr); truthy(last) {
			return last
		}
	}
	b.t.Fatalf("timed out waiting for %s in the frame: last %q", what, last)
	return ""
}

// askAtTop is true in the page when the question id is at the top of its frame, under the room part asks keeps over it,
// some, for its ring to show whole.
func askAtTop(id string) string {
	q := "document.getElementById('ask:" + id + "')"
	return "(() => { const room = parseFloat(getComputedStyle(" + q + ").scrollMarginTop); return room > 4 && " +
		"Math.abs(" + q + ".getBoundingClientRect().top - room) < 2; })()"
}

// askButtons is the ids of the questions whose button the page in the frame shows.
const askButtons = "[...document.querySelectorAll('[data-floe-ask-open]')].filter((e) => e.querySelector('button'))" +
	".map((e) => e.dataset.floeAskOpen).join(',')"

// untilFocus waits until the element of id has the focus, after what.
func (b *browser) untilFocus(what, id string) {
	b.t.Helper()

	for deadline := time.Now().Add(waitLimit); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if b.eval("document.activeElement.id") == id {
			return
		}
	}
	b.t.Errorf("after %s the focus is on %s, want #%s", what, b.eval("document.activeElement.tagName + '#' + document.activeElement.id"), id)
}

// pressIn focuses the button of words in the element of id and presses it, as a keyboard does.
func (b *browser) pressIn(id, words string) {
	b.t.Helper()

	b.until(words+" in "+id, "[...document.querySelectorAll('#"+id+" button')].some((e) => e.textContent === '"+words+"' && !e.disabled)")
	b.eval("(() => { const e = [...document.querySelectorAll('#" + id + " button')].find((e) => e.textContent === '" + words + "'); e.focus(); e.click(); })()")
}

// refuseAnswers makes the server refuse every write of an answer as of an older version (409), until the returned
// func is called: what a publish between the pane's read and a press does.
func (b *browser) refuseAnswers() func() {
	b.t.Helper()

	b.eval(`(() => {
		const f = window.fetch;
		window.fetch = (url, init) => init?.method && String(url).includes('/answers/') && window.refusing !== false
			? Promise.resolve(new Response('{}', { status: 409 }))
			: f(url, init);
	})()`)
	return func() { b.eval("window.refusing = false") }
}

// pressAsk clicks the button of the question id in the page in the frame, as a mouse does.
func (b *browser) pressAsk(id string) {
	b.t.Helper()

	button := "document.querySelector('[data-floe-ask-open=\"" + id + "\"] button')"
	b.untilInFrame("the button of "+id, button+" !== null")
	b.inFrame(button + ".scrollIntoView({ block: 'center' })")
	var r rect
	if err := json.Unmarshal([]byte(b.inFrame("JSON.stringify("+button+".getBoundingClientRect())")), &r); err != nil {
		b.t.Fatal(err)
	}
	box := b.rect("document.getElementById('frame')")
	b.click(box.X+r.X+r.Width/2, box.Y+r.Y+r.Height/2)
}

// answers is the answer floe answers prints to each question of asks, "-" for none, "~" before a stale one, its text
// in brackets after.
func (s *site) answers(t *testing.T) string {
	t.Helper()

	var got struct {
		Questions []struct {
			ID     string
			Answer *struct {
				Picked []string
				Text   string
				Stale  bool
			}
		}
	}
	if err := json.Unmarshal([]byte(s.floe(t, "answers", "asks")), &got); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, q := range got.Questions {
		switch {
		case q.Answer == nil:
			out = append(out, q.ID+"=-")
		case q.Answer.Stale:
			out = append(out, q.ID+"=~"+strings.Join(q.Answer.Picked, "+"))
		default:
			out = append(out, q.ID+"="+strings.Join(q.Answer.Picked, "+"))
		}
		if q.Answer != nil && q.Answer.Text != "" {
			out[len(out)-1] += "(" + q.Answer.Text + ")"
		}
	}
	return strings.Join(out, " ")
}

// TestUIAnswers answers in the pane beside the page whole: a choice and checks once sent, OK as pressed, and a
// clear. The
// page shows a button by each question to answer, none by the one decided; what its script tells (an answer, the pane at
// a question it does not show) does nothing. A publish since the pane read the page is read again without a reload,
// the answer to a question changed then stale.
func TestUIAnswers(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := answersSite(t)
	b := s.b
	b.navigate("/a/asks/")
	b.until("the pane's cards", "document.querySelectorAll('#answers [data-ask]').length === 3")
	if got := b.untilInFrame("the page's buttons", askButtons+" === 'layout,screens,colors' && "+askButtons); got != "layout,screens,colors" {
		t.Errorf("buttons by %s", got)
	}
	if got := b.eval("document.activeElement.id"); strings.HasPrefix(got, "answer-") {
		t.Errorf("the page's askOpen of a question not shown moved the focus to %s", got)
	}

	press := func(sel string) {
		b.until(sel, "document.querySelector("+js(sel)+") !== null")
		// In the pane's middle, clear of a toast at its foot
		b.eval("document.querySelector(" + js(sel) + ").scrollIntoView({ block: 'center' })")
		b.still()
		r := b.rect("document.querySelector(" + js(sel) + ")")
		b.click(r.X+r.Width/2, r.Y+r.Height/2)
	}
	submit := func(id string) {
		b.pressIn("answer-"+id, "Send")
		b.until(id+" kept", "document.querySelector('#answer-"+id+"').dataset.answered === 'true' && !document.querySelector('#answer-"+id+"').dataset.changed")
		if got := b.eval("document.querySelector('#answer-" + id + " [data-done]')?.textContent"); got != "Answered" {
			t.Errorf("%s answered shows %q", id, got)
		}
		b.untilFocus("Send of "+id, "answer-"+id)
	}
	press("#answer-layout label:nth-of-type(2)")
	press("#answer-screens fieldset fieldset > label:nth-of-type(1)")
	press("#answer-screens fieldset fieldset > label:nth-of-type(2)")
	b.until("the choices not kept", "document.querySelectorAll('#answers [data-changed=true]').length === 2")
	if got := s.answers(t); got != "layout=- screens=- colors=- day=-" {
		t.Errorf("kept before Send: %s", got)
	}
	submit("layout")
	submit("screens")
	// The bar's button counts them, of the answers' mark, named with the word answered
	if got := b.eval("const a = document.getElementById('answers-show'); [a.textContent, a.getAttribute('aria-label'), a.querySelector('svg') !== null].join(' / ')"); got != "Answers 2 / 3 / Answers 2 / 3, 2 answered / true" {
		t.Errorf("the bar's button is %q, want Answers 2 / 3 with its mark, named with 2 answered", got)
	}
	// Picked anew, the answer kept stays until Send
	press("#answer-layout label:nth-of-type(1)")
	b.until("the choice changed", "document.querySelector('#answer-layout').dataset.changed === 'true'")
	if got := s.answers(t); got != "layout=Two screens=Wide+Narrow colors=- day=-" {
		t.Errorf("answered %s", got)
	}
	okSend := "[...document.querySelectorAll('#answer-colors button')].find((e) => e.textContent === 'Send')?.disabled"
	if got := b.eval("String(" + okSend + ")"); got != "true" {
		t.Errorf("Send of a question of OK before OK is picked is disabled: %s, want true", got)
	}
	press("#answer-colors label:nth-of-type(1)")
	submit("colors")
	b.pressIn("answer-colors", "Clear")
	b.until("the OK cleared", "document.querySelector('#answer-colors').dataset.answered === 'false'")
	b.untilFocus("Clear", "answer-colors")
	if got := b.eval("String(" + okSend + ")"); got != "true" {
		t.Errorf("Send once cleared is disabled: %s, want true, OK not picked", got)
	}
	if got := b.eval("document.getElementById('answers-said').getBoundingClientRect().width"); got != "1" {
		t.Errorf("the words of a write are %s pixels wide, want read out alone", got)
	}
	b.until("the words read out", "document.getElementById('answers-said').textContent === 'Cleared.'")
	if got := s.answers(t); got != "layout=Two screens=Wide+Narrow colors=- day=-" {
		t.Errorf("after OK and Clear %s", got)
	}

	// Show in page brings the question into sight in the page, the focus left in the pane
	b.pressIn("answer-colors", "Show in page")
	b.untilInFrame("the question in sight", askAtTop("colors"))
	if got := b.eval("document.activeElement.textContent"); got != "Show in page" {
		t.Errorf("the focus went to %q", got)
	}

	// A write refused as of an older version holds the cards: the focus goes to the button that reads the newer one, and
	// from it to the pane's title
	stop := b.refuseAnswers()
	b.pressIn("answer-layout", "Send")
	b.until("the newer version told", "document.getElementById('answers-newer') !== null")
	b.untilFocus("a write refused", "answers-reread")
	b.eval("document.activeElement.click()")
	b.until("the newer version read", "document.getElementById('answers-newer') === null")
	b.untilFocus("the newer version read", "answers-title")
	stop()

	s.floe(t, "publish", s.write(t, "asks.yaml", strings.Replace(answersPage, "[One, Two]", "[One, Two, Three]", 1)), "--slug", "asks")
	b.until("the pane read again", "document.querySelector('#answer-layout').dataset.stale === 'true'")
	if got := s.answers(t); got != "layout=~Two screens=Wide+Narrow colors=- day=-" {
		t.Errorf("after the publish %s", got)
	}
}

// TestUIAnswersShowHidden brings into sight, by Show in page, a question in a details closed, which it opens, and one
// in a tab not picked, which it picks, as a press of its title does; the question shown first was hidden there. The
// question shown is marked lit a moment, the one shown before it no more.
func TestUIAnswersShowHidden(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	s.floe(t, "publish", s.write(t, "hid.yaml", `template: report
lang: en
title: Hidden
sections:
  - parts:
      - tabs:
          - {title: One, parts: [{asks: [{id: one, question: In one?}]}]}
          - {title: Two, parts: [{asks: [{id: two, question: In two?}]}]}
      - details: {title: Folded, parts: [{details: {title: Inner, parts: [{asks: [{id: fold, question: Folded?}]}]}}]}
      - html: '<div style="height: 3000px"></div>'
`), "--slug", "hid")
	b := s.b
	b.size(1280, 800, false)
	b.navigate("/a/hid/")
	b.until("the pane's cards", "document.querySelectorAll('#answers [data-ask]').length === 3")
	b.untilInFrame("the page's buttons", "document.querySelectorAll('[data-floe-ask-open] > button').length > 0")
	if got := b.inFrame("['fold', 'two'].map((id) => document.getElementById('ask:' + id).checkVisibility()).join()"); got != "false,false" {
		t.Fatalf("the questions in a details closed and a tab not picked are seen: %s, want false,false", got)
	}
	lit := "[...document.querySelectorAll('[data-floe-ask-lit]')].map((e) => e.id).join()"
	for _, id := range []string{"fold", "two"} {
		b.pressIn("answer-"+id, "Show in page")
		b.untilInFrame(id+" in sight and lit alone", askAtTop(id)+" && "+
			lit+" === 'ask:"+id+"'")
	}
	b.untilInFrame("the question unlit", lit+" === ''")
	if got := b.untilInFrame("the details and the tab", "[...document.querySelectorAll('details')].map((d) => d.open).join() + ' ' + "+
		"document.querySelector('[data-floe-part=tabs] > label:has(:checked)').textContent"); got != "true,true Two" {
		t.Errorf("details open and the tab picked: %s, want true,true Two", got)
	}
}

// TestUIAnswersOpen opens and closes the pane by the bar's button, the focus going to the pane's title and back to the
// button, and nothing left under the page; widens it by its edge, kept for the next page; and presses a question's
// button in the page, with the mouse and with the keyboard: the folded pane opens at its card, which takes the focus. In a
// narrow window the pane is over the page under the bar, with no edge, and Show in page closes it.
func TestUIAnswersOpen(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := answersSite(t)
	b := s.b
	b.navigate("/a/asks/")
	b.until("the pane", "document.getElementById('answers') !== null")
	// The pane's title and its close button stand on the line of the tag line beside them
	mid := func(expr string) float64 { r := b.rect(expr); return r.Y + r.Height/2 }
	tags := mid("document.querySelector('#frame-tags > span')")
	if title, hide := mid("document.getElementById('answers-title')"), mid("document.getElementById('answers-hide')"); math.Abs(title-tags) > 1 || math.Abs(hide-tags) > 1 {
		t.Errorf("the pane's title at %v and its close button at %v, the tag line at %v", title, hide, tags)
	}
	// As much space over the title, from the bar's line, as under the words under the state's line, to their line
	bar, head := b.rect("document.querySelector('header')"), b.rect("document.getElementById('answers-title')")
	confirm, words := b.rect("document.getElementById('answers-confirm')"), b.rect("document.querySelector('#answers-confirm > :last-child')")
	if over, under := head.Y-(bar.Y+bar.Height), confirm.Y+confirm.Height-1-(words.Y+words.Height); math.Abs(over-under) > 1 {
		t.Errorf("%v over the pane's title, %v under the words over the cards", over, under)
	}
	shown := "document.getElementById('answers-show').getAttribute('aria-expanded')"
	controls := "String(document.getElementById('answers-show').getAttribute('aria-controls'))"
	if got := b.eval(shown + " + ' ' + " + controls); got != "true answers" {
		t.Errorf("the bar's button of the pane open is aria-expanded aria-controls %s", got)
	}
	b.eval("document.getElementById('answers-hide').focus()")
	b.eval("document.getElementById('answers-hide').click()")
	b.until("the pane folded", "document.getElementById('answers') === null && "+shown+" === 'false'")
	b.untilFocus("the pane folded", "answers-show")
	// The page's buttons, of the same mark, show the pane folded as the bar's button does
	b.untilInFrame("the page's buttons folded", "[...document.querySelectorAll('[data-floe-ask-open] > button')].every((b) => !b.hasAttribute('data-floe-pane-open') && b.querySelector('svg'))")
	if got := b.eval(controls); got != "null" {
		t.Errorf("the bar's button of the pane folded controls %s, which is not there", got)
	}
	if got := b.eval("document.getElementById('frame').getBoundingClientRect().bottom === innerHeight"); got != "true" {
		t.Error("something is left under the page of the pane folded")
	}
	b.eval("document.activeElement.click()")
	b.untilFocus("the pane opened by the bar's button", "answers-title")
	b.untilInFrame("the page's buttons expanded", "[...document.querySelectorAll('[data-floe-ask-open] > button')].every((b) => b.hasAttribute('data-floe-pane-open'))")
	b.eval("document.getElementById('answers-show').focus()")
	b.eval("document.getElementById('answers-show').click()")
	b.until("the pane folded by the bar's button", "document.getElementById('answers') === null")
	b.untilFocus("the pane folded by the bar's button", "answers-show")
	// The page is laid out anew as wide as the pane leaves it: its buttons move
	b.until("the page widened", "document.getElementById('frame').getBoundingClientRect().width === document.documentElement.clientWidth")
	b.untilInFrame("the page widened", "innerWidth === "+b.eval("document.documentElement.clientWidth"))

	b.pressAsk("screens")
	b.until("the pane at screens", "document.activeElement.id === 'answer-screens'")
	// Its card comes to the top of the pane's scrolled box, lit a moment
	atTop := "(() => { const c = document.getElementById('answer-screens'), box = c.parentElement.getBoundingClientRect(), top = c.getBoundingClientRect().top; return [Math.round(top - box.top), c.dataset.lit].join(' '); })()"
	if got := b.eval(atTop); got != "8 true" {
		t.Errorf("the card of screens is (px under the pane's top, lit) %s, want 8 (its scroll margin, the box's top padding) and lit", got)
	}

	// Its edge widens it by the left arrow, the page narrowing by as much, kept for the next page
	b.eval("document.getElementById('answers-grip').focus()")
	b.pressKey(kb.ArrowLeft)
	b.until("the pane widened", "document.getElementById('answers').getBoundingClientRect().width === 356 && document.getElementById('answers-grip').getAttribute('aria-valuenow') === '356'")
	b.until("the page narrowed", "getComputedStyle(document.documentElement).getPropertyValue('--ask') === '356px'")
	b.navigate("/a/asks/")
	b.until("the width kept", "document.getElementById('answers')?.getBoundingClientRect().width === 356")

	b.eval("document.getElementById('answers-hide').click()")
	b.until("the pane folded", "document.getElementById('answers') === null")
	b.untilInFrame("the button of colors", "document.querySelector('[data-floe-ask-open=\"colors\"] button') !== null")
	b.eval("document.getElementById('frame').focus()")
	b.inFrame("document.querySelector('[data-floe-ask-open=\"colors\"] button').focus()")
	b.pressKey(kb.Enter)
	b.until("the pane at colors", "document.activeElement.id === 'answer-colors'")

	b.size(390, 800, false)
	b.until("the pane closed in a narrow window", "document.getElementById('answers') === null && "+shown+" === 'false'")
	b.untilInFrame("the page laid out narrow", "innerWidth === 390")
	b.pressAsk("layout")
	b.until("the pane over the page at layout", "document.activeElement.id === 'answer-layout'")
	over := "[getComputedStyle(document.getElementById('answers')).left, document.getElementById('answers').getBoundingClientRect().top === document.querySelector('[data-testid=bar-inner]').getBoundingClientRect().bottom, document.getElementById('answers').getBoundingClientRect().bottom === innerHeight, document.getElementById('answers-grip') === null || document.getElementById('answers-grip').hidden].join(' ')"
	if got := b.eval(over); got != "0px true true true" {
		t.Errorf("the narrow pane (left, under the bar, to the foot, no edge) is %s, want over the page under the bar", got)
	}
	// Show in page closes it for the question to be seen, the focus on the bar's button
	b.pressIn("answer-layout", "Show in page")
	b.until("the pane closed for the page", "document.getElementById('answers') === null")
	b.untilFocus("the pane closed for the page", "answers-show")
	b.untilInFrame("the question in sight", askAtTop("layout"))
}

// TestUIAnswersBeside opens the page that asks beside the list: the bar's button counts its answers and leads to the
// page whole, named by both, where the pane kept folded opens once: not again on a reload.
func TestUIAnswersBeside(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := answersSite(t)
	b := s.b
	b.navigate("/a/asks/")
	b.until("the pane", "document.getElementById('answers') !== null")
	b.eval("document.getElementById('answers-hide').click()")
	b.until("the pane folded", "document.getElementById('answers') === null")
	b.navigate("/")
	b.until("the row", "document.querySelector('#list > li[data-slug=asks]') !== null")
	r := b.rect("document.querySelector('#list > li[data-slug=asks]')")
	b.click(r.X+10, r.Y+r.Height/2)
	b.until("the button beside the list", "document.getElementById('read-answers') !== null")
	got := b.eval("const a = document.getElementById('read-answers'); [a.tagName, a.getAttribute('href'), a.getAttribute('aria-label'), a.querySelector('svg') !== null].join(' / ')")
	if want := "A / /a/asks/ / Answers 0 / 3, 0 answered. Answer on the page whole / true"; got != want {
		t.Errorf("the button beside the list is %s, want %s", got, want)
	}
	r = b.rect("document.getElementById('read-answers')")
	b.click(r.X+r.Width/2, r.Y+r.Height/2)
	b.until("the pane open on the page whole", "location.pathname === '/a/asks/' && document.getElementById('answers') !== null")
	b.eval("document.getElementById('answers-hide').click()")
	b.until("the pane folded", "document.getElementById('answers') === null")
	b.navigate("/a/asks/")
	b.until("the bar's button", "document.getElementById('answers-show') !== null")
	never(t, "the pane open again on a reload", func() bool { return b.eval("String(document.getElementById('answers') !== null)") == "true" })
}

// TestUIAnswersNoButtons opens the page where nothing is answered: an older version (the bar's button leads to the
// latest), the page alone, and the frame moved by the page to an older version of itself. None shows a button.
func TestUIAnswersNoButtons(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := answersSite(t)
	b := s.b
	s.floe(t, "publish", s.write(t, "asks.yaml", strings.Replace(answersPage, "Which day?", "What day?", 1)), "--slug", "asks")

	b.navigate("/a/asks/?v=1")
	b.until("the bar's button to the latest", "document.getElementById('answers-show')?.getAttribute('href') === '/a/asks/' && document.getElementById('answers') === null")
	if got := b.eval("document.getElementById('answers-show').getAttribute('aria-label')"); got != "Answers 0 / 3, 0 answered. Answer on the latest version" {
		t.Errorf("the link to the latest is named %q", got)
	}
	b.untilInFrame("the page", "document.readyState === 'complete'")
	never(t, "a button in an older version", func() bool { return b.inFrame(askButtons) != "" })

	b.navigate("/a/asks/?raw")
	b.until("the page alone", "document.readyState === 'complete'")
	never(t, "a button in the page alone", func() bool { return b.eval(askButtons) != "" })

	b.navigate("/a/asks/")
	b.untilInFrame("the buttons", askButtons+" !== ''")
	b.inFrame("location.replace('/a/asks/?raw&v=1')")
	b.untilInFrame("the frame moved", "location.search.includes('v=1') && document.readyState === 'complete'")
	never(t, "a button in the page the frame moved to", func() bool { return b.inFrame(askButtons) != "" })
}

// never fails when happened comes true within half a second: what a message sent late would show.
func never(t *testing.T, what string, happened func() bool) {
	t.Helper()

	for end := time.Now().Add(500 * time.Millisecond); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if happened() {
			t.Errorf("%s", what)
			return
		}
	}
}

// TestUIAnswersConfirm confirms the answers while agents wait for them: the head over the cards asks for every
// question to be answered, shows the button once they are, then Confirmed. A change before floe answers reads them
// takes the confirming away unasked; after, it asks first. An answer changed after asks first: No keeps the confirming and the card's choice, Yes writes
// it and takes the confirming away.
// TestUIAnswersTold shows, while the user tells the agent, nothing of a read before floe answers reads the answers,
// then that the agent read them, which the pane sees as it reads them again, and once one changed since, what to tell
// the agent, the page's slug in bold.
func TestUIAnswersTold(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := answersSite(t)
	b := s.b
	pick := func(n string) {
		sel := "#answer-layout label:nth-of-type(" + n + ")"
		b.until(sel, "document.querySelector("+js(sel)+") !== null")
		b.eval("document.querySelector(" + js(sel) + ").scrollIntoView({ block: 'center' })")
		b.still()
		r := b.rect("document.querySelector(" + js(sel) + ")")
		b.click(r.X+r.Width/2, r.Y+r.Height/2)
		b.pressIn("answer-layout", "Send")
		b.until("sent", "!document.querySelector('#answer-layout').dataset.changed")
	}
	row := "document.getElementById('answers-confirm')"
	b.navigate("/a/asks/")
	b.until("the head", row+" !== null")
	pick("2")
	if got := b.eval(row + ".dataset.read + ' ' + String(document.getElementById('answers-changed') === null)"); got != " true" {
		t.Errorf("before floe answers reads the answers: read %q", got)
	}
	s.floe(t, "answers", "asks")
	b.until("read by the agent", row+".dataset.read === 'read'")
	pick("1")
	b.until("changed since", row+".dataset.read === 'changed' && document.getElementById('answers-changed') !== null")
	say := "document.getElementById('answers-changed-say')"
	if got := b.eval(say + ".textContent + ' ' + getComputedStyle(" + say + ").fontWeight"); got != "“I changed my answers on the floe page asks; read them again” 700" {
		t.Errorf("what to tell the agent: %q", got)
	}
	s.floe(t, "answers", "asks")
	b.until("read again", row+".dataset.read === 'read' && document.getElementById('answers-changed') === null")
}

func TestUIAnswersConfirm(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := answersSite(t)
	b := s.b
	if err := os.WriteFile(filepath.Join(s.Env["FLOE_DIR"], "settings.json"), []byte(`{"waitAnswers":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	confirmed := func() string {
		var got struct{ Confirmed bool }
		if err := json.Unmarshal([]byte(s.floe(t, "answers", "asks")), &got); err != nil {
			t.Fatal(err)
		}
		return strconv.FormatBool(got.Confirmed)
	}
	press := func(sel string) {
		b.until(sel, "document.querySelector("+js(sel)+") !== null")
		// The cards scroll under the head: the one pressed is brought into sight first
		b.eval("document.querySelector(" + js(sel) + ").scrollIntoView({ block: 'center' })")
		b.still()
		r := b.rect("document.querySelector(" + js(sel) + ")")
		b.click(r.X+r.Width/2, r.Y+r.Height/2)
	}
	button := "document.getElementById('answers-confirm-button')"

	b.navigate("/a/asks/")
	b.until("the head", "document.getElementById('answers-confirm') !== null")
	// Over the cards, out of what scrolls: right under the pane's title
	if got := b.eval("const c = document.getElementById('answers-confirm'); [String(" + button + " === null), c.parentElement.id, c.previousElementSibling.contains(document.getElementById('answers-title'))].join(' ')"); got != "true answers true" {
		t.Errorf("before an answer, the button is none, the head is in, under: %q, want true answers true", got)
	}
	send := func(id string) {
		b.pressIn("answer-"+id, "Send")
		b.until(id+" kept", "document.querySelector('#answer-"+id+"').dataset.answered === 'true' && !document.querySelector('#answer-"+id+"').dataset.changed")
	}
	press("#answer-layout label:nth-of-type(2)")
	send("layout")
	press("#answer-screens fieldset fieldset > label:nth-of-type(1)")
	send("screens")
	if got := b.eval("String(" + button + " === null)"); got != "true" {
		t.Errorf("the button shows with a question left to answer")
	}
	press("#answer-colors label:nth-of-type(1)")
	send("colors")
	b.until("the button once every question is answered", button+" !== null")
	b.eval(button + ".click()")
	b.until("confirmed", "document.getElementById('answers-confirm').dataset.confirmed === 'true'")
	dialog := "document.getElementById('unconfirm-dialog').open"
	// Not read by the agent yet: a change takes the confirming away unasked
	press("#answer-layout label:nth-of-type(1)")
	b.pressIn("answer-layout", "Send")
	b.until("unconfirmed unasked", "document.getElementById('answers-confirm').dataset.confirmed === 'false' && "+button+" !== null")
	if got := b.eval("String(" + dialog + ")"); got != "false" {
		t.Errorf("asked before the agent read the answers")
	}
	press("#answer-layout label:nth-of-type(2)")
	send("layout")
	b.until("the button again", button+" !== null")
	b.eval(button + ".click()")
	b.until("confirmed again", "document.getElementById('answers-confirm').dataset.confirmed === 'true'")
	// floe answers reads them, which the pane sees as it reads them again
	if got := confirmed(); got != "true" {
		t.Errorf("floe answers says confirmed %s after Confirm", got)
	}
	b.until("read by the agent", "document.getElementById('answers-confirm').dataset.read === 'read'")

	press("#answer-layout label:nth-of-type(1)")
	b.pressIn("answer-layout", "Send")
	b.until("the question", dialog)
	// What the change does, then what to do after it
	if got := b.eval("document.getElementById('unconfirm-lead').innerText"); got != "The agent has read these answers already. An answer changed after this reaches the agent only when it next reads the answers. "+
		"Once you have changed it, confirm again, then tell the agent:\n\n“I changed my answers on the floe page asks; read them again”" {
		t.Errorf("the question says %q", got)
	}
	// The words to tell stand out, and are read out as a part of the question
	if got := b.eval("String(getComputedStyle(document.getElementById('unconfirm-say')).fontWeight >= 700 && document.getElementById('unconfirm-dialog').getAttribute('aria-describedby') === 'unconfirm-lead')"); got != "true" {
		t.Errorf("the words to tell are not bold in the lead the question is described by")
	}
	b.untilFocus("the question", "unconfirm-no")
	b.eval("document.activeElement.click()")
	b.until("the question closed", "!"+dialog)
	if got := b.eval("[document.getElementById('answers-confirm').dataset.confirmed, document.querySelector('#answer-layout').dataset.changed].join(' ')"); got != "true true" {
		t.Errorf("after No the confirming and the card's change are %q, want both kept", got)
	}
	if got := s.answers(t); got != "layout=Two screens=Wide colors= day=-" {
		t.Errorf("after No %s", got)
	}

	b.pressIn("answer-layout", "Send")
	b.until("the question again", dialog)
	b.eval("document.getElementById('unconfirm-yes').click()")
	b.until("unconfirmed", "document.getElementById('answers-confirm').dataset.confirmed === 'false' && "+button+" !== null")
	if got := s.answers(t) + " " + confirmed(); got != "layout=One screens=Wide colors= day=- false" {
		t.Errorf("after Yes %s", got)
	}
}
