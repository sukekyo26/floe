package browsertest_test

import (
	"image"
	"testing"

	"github.com/chromedp/cdproto/emulation"
)

// TestUIBoxesForced checks Other's radio, an option's check box and the radio OK of the answer pane, and leaves an
// option of each not checked: in forced colours each checked one is painted unlike the one not. Their mark is drawn
// as a ground there, which forced colours drop, so the browser must draw the boxes itself.
func TestUIBoxesForced(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := answersSite(t)
	b := s.b
	b.navigate("/a/asks/")
	b.until("the pane's cards", "document.querySelectorAll('#answers [data-ask]').length === 3")
	// The checked box of each, and one not (input 0 of screens, many, is its radio Answer)
	checked := map[string]string{"layout": "2", "screens": "1", "colors": "0"}
	other := map[string]string{"layout": "0", "screens": "2", "colors": "1"}
	for id, i := range checked {
		box := "document.querySelectorAll('#answer-" + id + " input')[" + i + "]"
		// In the pane's middle: the last card's box may stand past the window's foot
		b.eval(box + ".scrollIntoView({ block: 'center' })")
		b.still()
		r := b.rect(box)
		b.click(r.X+r.Width/2, r.Y+r.Height/2)
		b.until(id+" checked", box+".checked")
	}
	b.media("", &emulation.MediaFeature{Name: "forced-colors", Value: "active"})
	defer b.media("")
	for _, id := range []string{"layout", "screens", "colors"} {
		box := func(i string) rect {
			return b.rect("document.querySelectorAll('#answer-" + id + " input')[" + i + "]")
		}
		// The cards stand taller than the window: each is brought into sight for its shot
		b.eval("document.querySelectorAll('#answer-" + id + " input')[" + checked[id] + "].scrollIntoView({ block: 'center' })")
		b.still()
		shot := screenshot(t, b)
		if alike(shot, box(checked[id]), box(other[id])) {
			t.Errorf("in forced colours the box checked of %s is painted as one not checked", id)
		}
	}
}

// alike tells whether the pixels inside the frames of a and of b, boxes of the same size, are near alike: a mark a
// shade off the ground (a white tick on a white ground) is not seen. The frames are left out, as the boxes stand at
// other fractions of a pixel.
func alike(img image.Image, a, b rect) bool {
	const frame = 4
	for y := frame; y < int(a.Height)-frame; y++ {
		for x := frame; x < int(a.Width)-frame; x++ {
			r1, g1, b1, _ := img.At(int(a.X)+x, int(a.Y)+y).RGBA()
			r2, g2, b2, _ := img.At(int(b.X)+x, int(b.Y)+y).RGBA()
			for _, d := range []int{int(r1>>8) - int(r2>>8), int(g1>>8) - int(g2>>8), int(b1>>8) - int(b2>>8)} {
				if d > 48 || d < -48 {
					return false
				}
			}
		}
	}
	return true
}
