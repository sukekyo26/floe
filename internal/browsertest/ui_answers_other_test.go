package browsertest_test

import (
	"strings"
	"testing"

	"github.com/chromedp/chromedp/kb"
)

// TestUIAnswersOther answers by Other, with real keys and presses. The keyboard passes Other's box on to Send, the
// option picked kept; typing chooses Other in place of it, sent trimmed and in the box once read again. Picking an
// option again leaves the words unsent, and Clear takes back what was not sent too. A press on Other of many goes on
// to its box; a question of OK is answered by Other's words in place of OK, and by its option OK, the words left. A
// newer version keeps what was not sent while the question's words stay.
func TestUIAnswersOther(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := answersSite(t)
	b := s.b
	b.navigate("/a/asks/")
	b.until("the pane's cards", "document.querySelectorAll('#answers [data-ask]').length === 3")
	radios := "[...document.querySelectorAll('#answer-layout input')].map((e) => e.checked ? 'x' : '.').join('')"
	send := "[...document.querySelectorAll('#answer-layout button')].find((e) => e.textContent === 'Send').disabled"
	pressBox := func(sel string) {
		b.until(sel, "document.querySelector("+js(sel)+") !== null")
		// The cards stand taller than the window: the one pressed is brought into sight first
		b.eval("document.querySelector(" + js(sel) + ").scrollIntoView({ block: 'center' })")
		b.still()
		r := b.rect("document.querySelector(" + js(sel) + ")")
		b.click(r.X+r.Width/2, r.Y+r.Height/2)
	}

	pressBox("#answer-layout input")
	b.until("One picked", radios+" === 'x...'")
	b.pressKey(kb.Tab)
	b.untilFocus("a Tab from the options", "answer-layout_text")
	b.pressKey(kb.Tab)
	if got := b.eval(radios + " + ' ' + String(" + send + ")"); got != "x... false" {
		t.Errorf("passing Other's box by the keys, the boxes and Send disabled are %s, want One kept and Send pressable", got)
	}

	b.fill("#answer-layout_text", "  Black\n")
	b.until("Other chosen by typing", radios+" === '..x.'")
	b.pressIn("answer-layout", "Send")
	b.until("layout kept", "document.querySelector('#answer-layout').dataset.answered === 'true'")
	if got := s.answers(t); got != "layout=(Black) screens=- colors=- day=-" {
		t.Errorf("answered by Other %s", got)
	}
	b.navigate("/a/asks/")
	b.until("Other read again", radios+" === '..x.' && document.getElementById('answer-layout_text').value === 'Black'")

	pressBox("#answer-layout label:nth-of-type(2) input")
	b.until("Two picked, the words kept unsent", radios+" === '.x..' && document.getElementById('answer-layout_text').value === 'Black'")
	b.pressIn("answer-layout", "Clear")
	b.until("the card emptied", "document.querySelector('#answer-layout').dataset.answered === 'false' && "+radios+" === '....' && document.getElementById('answer-layout_text').value === ''")
	if got := b.eval("String(" + send + ")"); got != "true" {
		t.Errorf("Send once cleared is disabled: %s, want true", got)
	}

	pressBox("#answer-screens_other")
	b.untilFocus("a press on Other of many", "answer-screens_text")

	b.fill("#answer-colors_text", "Wait")
	b.pressIn("answer-colors", "Send")
	b.until("colors kept", "document.querySelector('#answer-colors').dataset.answered === 'true'")
	if got := s.answers(t); got != "layout=- screens=- colors=(Wait) day=-" {
		t.Errorf("answered in place of OK %s", got)
	}
	pressBox("#answer-colors label:nth-of-type(1) input")
	b.until("the words left unsent", "document.querySelector('#answer-colors').dataset.changed === 'true'")
	b.pressIn("answer-colors", "Send")
	b.until("OK kept", "document.querySelector('#answer-colors').dataset.changed === undefined")
	if got := s.answers(t); got != "layout=- screens=- colors=(OK) day=-" {
		t.Errorf("answered by OK %s", got)
	}

	// A newer version read keeps what is written and not sent while the question's words stay, and starts it anew once
	// they change
	b.fill("#answer-layout_text", "Tiles")
	b.until("Other chosen by typing", radios+" === '..x.'")
	s.floe(t, "publish", s.write(t, "asks.yaml", strings.Replace(answersPage, "These colours?", "These colours now?", 1)), "--slug", "asks")
	b.until("the newer version read", "document.querySelector('#answer-colors').dataset.stale === 'true'")
	if got := b.eval(radios + " + ' ' + document.getElementById('answer-layout_text').value"); got != "..x. Tiles" {
		t.Errorf("after a newer version asked the same, layout holds %q, want Other and Tiles kept", got)
	}
	s.floe(t, "publish", s.write(t, "asks.yaml", strings.Replace(answersPage, "[One, Two]", "[One, Two, Three]", 1)), "--slug", "asks")
	b.until("the options read anew", "document.querySelectorAll('#answer-layout input').length === 5")
	if got := b.eval(radios + " + ' ' + document.getElementById('answer-layout_text').value"); got != "..... " {
		t.Errorf("after a newer version with other options, layout holds %q, want nothing", got)
	}
}
