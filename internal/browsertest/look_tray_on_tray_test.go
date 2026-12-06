package browsertest_test

import (
	"strings"
	"testing"

	"floe/internal/kit"
)

// trayPage holds a table and a quote in the Markdown of a timeline and of steps, a table in a timeline within
// details, a table and a quote in a quote, and a table among the parts of a check: boxes that stand on the ground of the
// box around them.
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
      - text: |-
          > A quote.
          >
          > | Name | Value |
          > | --- | --- |
          > | alpha | 12 |
          >
          > > A quote in it.
      - checks:
          - title: A table
            result: ok
            actual: one row
            parts:
              - table: { columns: [Name], rows: [[alpha]] }
`

// trayInnerQuote is trayPage's quote in a quote.
const trayInnerQuote = "          >\n          > > A quote in it.\n"

// trayOpen names the themes whose quote in a quote is not told from it, which draw trayPage without that quote.
// LIMIT: app, ink and soft paint a quote in a quote the outer quote's ground with no frame or shadow (floe-issues
// S611); take a theme off once its quote is told
var trayOpen = map[string]bool{"app": true, "ink": true, "soft": true}

// measureTrayOnTray looks at each table and quote that paints a ground in a part or in a quote: it is amiss when that
// ground is the colour of what is painted under it and no frame, shadow cast outside it or picture of its ground, of
// another colour than that ground, marks it.
const measureTrayOnTray = `(() => {` + colours + `
  const colour = /rgba?\([^)]*\)|color\([^)]*\)/g;
  const key = (c) => c.slice(0, 3).map(Math.round).join(' ');
  const out = { seen: 0, amiss: [] };
  for (const box of document.querySelectorAll('[data-floe-part="table"], blockquote')) {
    const host = box.parentElement.closest('[data-floe-part], blockquote');
    if (host) {
      const s = getComputedStyle(box);
      if (rgba(s.backgroundColor)[3] === 0 && s.backgroundImage === 'none') continue;
      out.seen++;
      const under = ground(box.parentElement).colour;
      const told = (c) => rgba(c)[3] > 0 && key(over(rgba(c), under)) !== key(under);
      const framed = ['Top', 'Right', 'Bottom', 'Left'].some((d) => parseFloat(s['border' + d + 'Width']) > 0 && s['border' + d + 'Style'] !== 'none' && told(s['border' + d + 'Color']));
      const shadowed = s.boxShadow !== 'none' && s.boxShadow.split(/,(?![^(]*\))/).some((l) => {
        const c = l.match(colour);
        return c && !/\binset\b/.test(l) && told(c[0]) && (l.replace(c[0], '').match(/-?[\d.]+px/g) || []).some((n) => parseFloat(n) !== 0);
      });
      const drawn = (s.backgroundImage.match(colour) || []).some(told);
      if (key(ground(box).colour) === key(under) && !framed && !shadowed && !drawn) {
        out.amiss.push({ at: (box.dataset.floePart || 'quote') + ' in ' + (host.dataset.floePart || 'quote'), text: 'its ground is the ground under it, rgb ' + key(under) + ', with no frame, shadow or picture of another colour' });
      }
    }
  }
  return JSON.stringify(out);
})()`

const lookTrayOnTrayFix = "paint a box that stands on a ground of the theme's own in another colour than that ground, or give it a frame or a shadow: " +
	"or paint the part that holds it another ground (default's timeline.css: a face of the surface, as its words hold panels)"

// lookTrayOnTray draws trayPage in every theme, as measureTrayOnTray measures: a table and a quote in a part or in a
// quote are told from the ground they stand on.
func lookTrayOnTray(t *testing.T, s *site) measured {
	t.Helper()

	k, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	_, _, themes, _ := k.Names()
	var m measured
	for _, theme := range themes {
		data := trayPage
		if trayOpen[theme] {
			data = strings.Replace(trayPage, trayInnerQuote, "", 1)
		}
		page := s.write(t, "trays-"+theme+".yaml", data)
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
