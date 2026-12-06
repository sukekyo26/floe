package browsertest_test

import (
	"testing"

	"floe/internal/kit"
)

// trayPage holds a table and a quote in the Markdown of a timeline and of steps, and a table in a timeline within
// details: boxes that stand on the ground of the part around them.
const trayPage = `template: report
lang: en
title: Trays
sections:
  - heading: Trays
    parts:
      - timeline:
          - date: '2030-01-01'
            title: A table and a quote
            text: |-
              Words.

              | Name | Value |
              | --- | --- |
              | alpha | 12 |

              > A quote.
      - steps:
          - title: A table and a quote
            text: |-
              Words.

              | Name | Value |
              | --- | --- |
              | alpha | 12 |

              > A quote.
      - details:
          title: Within details
          parts:
            - timeline:
                - date: '2030-01-02'
                  title: A table
                  text: |-
                    | Name | Value |
                    | --- | --- |
                    | alpha | 12 |
`

// measureTrayOnTray looks at each table and quote that paints a ground in a timeline or steps: it is amiss when that
// ground is the colour of what is painted under it and no frame, shadow cast outside it or picture of its ground, of
// another colour than that ground, marks it. What stands in a quote is left out: a theme's quote may hold a table or a quote of
// its own ground (the LIMIT of default's and pebble's markdown.css).
const measureTrayOnTray = `(() => {
  const cv = document.createElement('canvas').getContext('2d', { willReadFrequently: true });
  const rgba = (c) => { cv.clearRect(0, 0, 1, 1); cv.fillStyle = c; cv.fillRect(0, 0, 1, 1); return [...cv.getImageData(0, 0, 1, 1).data]; };
  const over = (top, under) => [0, 1, 2].map((i) => Math.round(top[i] * top[3] / 255 + under[i] * (1 - top[3] / 255))).concat(255);
  const ground = (e) => {
    const stack = [];
    for (let n = e; n; n = n.parentElement) { const p = rgba(getComputedStyle(n).backgroundColor); if (p[3] > 0) stack.push(p); if (p[3] === 255) break; }
    return stack.reverse().reduce((c, p) => over(p, c), [255, 255, 255, 255]).join(' ');
  };
  const out = { seen: 0, amiss: [] };
  for (const host of document.querySelectorAll('[data-floe-part="timeline"], [data-floe-part="steps"]')) {
    for (const box of host.querySelectorAll('[data-floe-part="table"], blockquote')) {
      if (box.parentElement.closest('blockquote')) continue;
      const s = getComputedStyle(box);
      if (rgba(s.backgroundColor)[3] === 0 && s.backgroundImage === 'none') continue;
      out.seen++;
      const under = ground(box.parentElement);
      const framed = ['Top', 'Right', 'Bottom', 'Left'].some((d) => parseFloat(s['border' + d + 'Width']) > 0 && s['border' + d + 'Style'] !== 'none' &&
        rgba(s['border' + d + 'Color'])[3] > 0 && over(rgba(s['border' + d + 'Color']), under.split(' ').map(Number)).join(' ') !== under);
      const shadowed = s.boxShadow !== 'none' && s.boxShadow.split(/,(?![^(]*\))/).some((l) => {
        const c = l.match(/rgba?\([^)]*\)/);
        return c && !/\binset\b/.test(l) && over(rgba(c[0]), under.split(' ').map(Number)).join(' ') !== under &&
          (l.replace(c[0], '').match(/-?[\d.]+px/g) || []).some((n) => parseFloat(n) !== 0);
      });
      const drawn = (s.backgroundImage.match(/rgba?\([^)]*\)/g) || []).some((c) => over(rgba(c), under.split(' ').map(Number)).join(' ') !== under);
      if (ground(box) === under && !framed && !shadowed && !drawn) {
        out.amiss.push({ at: (box.dataset.floePart || 'quote') + ' in ' + host.dataset.floePart, text: 'its ground is the ground under it, rgb ' + under + ', with no frame, shadow or picture of another colour' });
      }
    }
  }
  return JSON.stringify(out);
})()`

const lookTrayOnTrayFix = "paint a box that stands on a ground of the theme's own in another colour than that ground, or give it a frame or a shadow: " +
	"or paint the part that holds it another ground (default's timeline.css: a face of the surface, as its words hold panels)"

// lookTrayOnTray draws trayPage in every theme, as measureTrayOnTray measures: a table and a quote in a timeline or
// steps are told from the ground they stand on.
func lookTrayOnTray(t *testing.T, s *site) measured {
	t.Helper()

	k, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	_, _, themes, _ := k.Names()
	page := s.write(t, "trays.yaml", trayPage)
	var m measured
	for _, theme := range themes {
		s.floe(t, "publish", page, "--slug", "trays-"+theme, "--theme", theme)
		s.b.navigate("/a/trays-" + theme + "/?raw")
		m.add(s.b.measure("trayPage in "+theme, measureTrayOnTray))
	}
	return m
}

// brokenTrayOnTray draws trayPage in a theme of one's own that paints a timeline and a table one ground, without a
// frame: the table in the timeline is not told from it.
func brokenTrayOnTray(t *testing.T, s *site) (string, measured) {
	t.Helper()

	s.brokenPage(t, map[string]string{
		"themes/flat/timeline.css": ":scope { background: #eee; border: 0; }\n",
		"themes/flat/table.css":    ":scope { background: #eee; border: 0; }\n",
	}, trayPage+"theme: flat\n")
	return "table in timeline", s.b.measure("broken", measureTrayOnTray)
}
