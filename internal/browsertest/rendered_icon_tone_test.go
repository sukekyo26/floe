package browsertest_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"testing"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

const iconTonePage = `template: report
lang: en
title: Icon tones
sections:
  - heading: Icons
    parts:
      - diagram:
          title: Lucide icons
          parts:
            - icon: { name: a, x: 20, y: 20, icon: lucide/database, tone: bad }
            - icon: { name: b, x: 120, y: 20, icon: lucide/server }
            - frame: { x: 220, y: 10, w: 200, h: 100, icon: lucide/cloud, label: Frame }
            - graph: { x: 20, y: 140, nodes: [ { icon: { name: g, icon: lucide/users, tone: good } } ] }
            - icon: { name: s, x: 220, y: 140, icon: simple-icons/github, tone: warn }
            - icon: { name: d, x: 320, y: 140, icon: simple-icons/datadog }
`

// simpleIcons is a set of Simple Icons as floe icons fetch keeps it: its logos of GitHub and Datadog, shapes of one
// colour, and the brands' colours.
var simpleIcons = map[string]string{
	"icons/simple-icons/index.json": `{"version": "16.39.0", "sources": [], "icons": {"github": {"category": "", "colour": "181717"},` +
		` "datadog": {"category": "", "colour": "632CA6"}}}`,
	"icons/simple-icons/datadog.svg": `<svg role="img" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><title>Datadog</title><path d="M2 2h20v20H2z"/></svg>`,
	"icons/simple-icons/github.svg":  `<svg role="img" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><title>GitHub</title><path d="M12 .297c-6.63 0-12 5.373-12 12 0 5.303 3.438 9.8 8.205 11.385.6.113.82-.258.82-.577 0-.285-.01-1.04-.015-2.04-3.338.724-4.042-1.61-4.042-1.61C4.422 18.07 3.633 17.7 3.633 17.7c-1.087-.744.084-.729.084-.729 1.205.084 1.838 1.236 1.838 1.236 1.07 1.835 2.809 1.305 3.495.998.108-.776.417-1.305.76-1.605-2.665-.3-5.466-1.332-5.466-5.93 0-1.31.465-2.38 1.235-3.22-.135-.303-.54-1.523.105-3.176 0 0 1.005-.322 3.3 1.23.96-.267 1.98-.399 3-.405 1.02.006 2.04.138 3 .405 2.28-1.552 3.285-1.23 3.285-1.23.645 1.653.24 2.873.12 3.176.765.84 1.23 1.91 1.23 3.22 0 4.61-2.805 5.625-5.475 5.92.42.36.81 1.096.81 2.22 0 1.606-.015 2.896-.015 3.286 0 .315.21.69.825.57C20.565 22.092 24 17.592 24 12.297c0-6.627-5.373-12-12-12"/></svg>`,
}

// iconInks tells, as JSON, each icon <use> of the first diagram as [its box in the window, the colour its color is]:
// the colour the mask over currentColor paints its lines; tone is its tone, or "brand" for one in its brand's colour.
const iconInks = `(() => {
  const out = [];
  for (const u of document.querySelector('svg.dg').querySelectorAll('use.icon')) {
    const r = u.getBoundingClientRect(), c = getComputedStyle(u).color.match(/\d+/g).map(Number);
    out.push({x: r.x, y: r.y, w: r.width, h: r.height, rgb: c.slice(0, 3), tone: u.dataset.floeTone || (u.classList.contains('brand') ? 'brand' : '')});
  }
  return JSON.stringify(out);
})()`

type iconInk struct {
	X, Y, W, H float64
	RGB        [3]int
	Tone       string
}

// TestRenderedIconTone draws lucide icons as an icon part, a frame's corner and a graph's node, and simple-icons
// logos, shapes filled in no colour of their own: each paints in its <use>'s color, which is the tone's, the brand's
// for a logo without a tone, or the text's, on the screen, zoomed in and in print. A mask filled otherwise, or a CSS
// rule that no longer reaches the <use> or loses to another, draws them black or in one colour.
func TestRenderedIconTone(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	s.own(t, simpleIcons)
	s.floe(t, "publish", s.write(t, "icon-tone.yaml", iconTonePage), "--slug", "icon-tone")
	s.b.navigate("/a/icon-tone/?raw")
	s.b.until("the diagram", "document.querySelector('svg.dg use.icon')")
	s.b.eval("document.querySelector('svg.dg').scrollIntoView(), true")
	check := func(when string) {
		t.Helper()
		var inks []iconInk
		if err := json.Unmarshal([]byte(s.b.eval(iconInks)), &inks); err != nil {
			t.Fatal(err)
		}
		if len(inks) != 6 {
			t.Fatalf("%s: %d icons, want 6", when, len(inks))
		}
		shot := screenshot(t, s.b)
		colours := map[string][3]int{}
		for _, ink := range inks {
			// Those of no tone (the part b and the frame's corner) are all in the text's colour.
			if c, ok := colours[ink.Tone]; ok && c != ink.RGB {
				t.Errorf("%s: icons of tone %q in %v and %v", when, ink.Tone, c, ink.RGB)
			}
			colours[ink.Tone] = ink.RGB
			if !inked(shot, ink) {
				t.Errorf("%s: the icon of tone %q at %.0f,%.0f paints no line in its color %v", when, ink.Tone, ink.X, ink.Y, ink.RGB)
			}
		}
		if colours["bad"] == colours[""] || colours["good"] == colours[""] || colours["warn"] == colours[""] {
			t.Errorf("%s: a tone draws in the text's colour: %v", when, colours)
		}
		if colours["brand"] != [3]int{0x63, 0x2c, 0xa6} {
			t.Errorf("%s: the logo without a tone draws in %v, want its brand's #632CA6", when, colours["brand"])
		}
	}
	check("on the screen")
	s.b.eval("document.querySelector('.floe-zoom-tools [data-zoom=\"in\"]').click(), true")
	s.b.still()
	check("zoomed in")
	s.b.media("print")
	defer s.b.media("")
	s.b.still()
	check("in print")
}

func screenshot(t *testing.T, b *browser) image.Image {
	t.Helper()
	shot, err := chromedp.Call(b.ctx, page.CaptureScreenshot, page.CaptureScreenshotParams{})
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(shot.Data))
	if err != nil {
		t.Fatal(fmt.Errorf("the screenshot: %w", err))
	}
	return img
}

// inked reports whether a pixel inside ink's box is its colour, within what antialiasing leaves of a line 2 units
// wide at 48: some pixel of a line is wholly covered.
func inked(img image.Image, ink iconInk) bool {
	for y := int(ink.Y); y < int(ink.Y+ink.H); y++ {
		for x := int(ink.X); x < int(ink.X+ink.W); x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if near(int(r>>8), ink.RGB[0]) && near(int(g>>8), ink.RGB[1]) && near(int(b>>8), ink.RGB[2]) {
				return true
			}
		}
	}
	return false
}

func near(a, b int) bool { return a-b <= 6 && b-a <= 6 }
