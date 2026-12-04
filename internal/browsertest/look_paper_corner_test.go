package browsertest_test

import (
	"testing"

	"floe/internal/kit"
)

// measurePaperCorner finds, read with the page drawn for print, each table cell at a round corner of a box around it
// that cuts nothing (on paper no box scrolls), within a px of the box's inner corner, that paints a ground (its own,
// its row's, its row group's or its table's) rounded so little that, toward the corner, it reaches more than a px past
// the box's outer curve: its ground shows past the frame. It returns {seen, amiss}: the corners it measured, and each
// such cell's part and corner.
// LIMIT: a ground of a background image alone is not seen (a theme draws a stroke so, aurora's and washi's under the
// head, which reaches no corner); measure where an image paints when a theme fills a corner cell with one.
const measurePaperCorner = `(() => {
  ` + partOfJS + `
  const painted = (e) => !/^rgba\(.*, 0\)$|^transparent$/.test(getComputedStyle(e).backgroundColor);
  const corners = [['top', 'left'], ['top', 'right'], ['bottom', 'right'], ['bottom', 'left']];
  let seen = 0;
  const amiss = [];
  for (const cell of document.querySelectorAll('th, td')) {
    if (!cell.getClientRects().length) continue;
    const c = cell.getBoundingClientRect(), cs = getComputedStyle(cell);
    const ground = [cell, cell.parentElement, cell.parentElement.parentElement, cell.closest('table')].some(painted);
    for (let box = cell.closest('table').parentElement; box && box !== document.body; box = box.parentElement) {
      const s = getComputedStyle(box);
      if (s.overflowX !== 'visible' || s.overflowY !== 'visible') break;
      const b = box.getBoundingClientRect();
      for (const [v, h] of corners) {
        const r = parseFloat(s['border' + v[0].toUpperCase() + v.slice(1) + h[0].toUpperCase() + h.slice(1) + 'Radius']);
        const bv = parseFloat(s['border' + v[0].toUpperCase() + v.slice(1) + 'Width']), bh = parseFloat(s['border' + h[0].toUpperCase() + h.slice(1) + 'Width']);
        if (r - Math.max(bv, bh) <= 1) continue;
        const y = v === 'top' ? b.top + bv : b.bottom - bv, x = h === 'left' ? b.left + bh : b.right - bh;
        if (Math.abs(c[v] - y) > 1 || Math.abs(c[h] - x) > 1) continue;
        seen++;
        const own = parseFloat(cs['border' + v[0].toUpperCase() + v.slice(1) + h[0].toUpperCase() + h.slice(1) + 'Radius']);
        const past = r * (Math.SQRT2 - 1) - Math.max(bv, bh) * Math.SQRT2 - own * (Math.SQRT2 - 1);
        if (ground && past > 1) amiss.push({ at: partOf(cell), text: 'a ' + cell.tagName.toLowerCase() + ' at the ' + v + ' ' + h + ' corner, rounded ' + own + 'px, paints ' + past.toFixed(1) + 'px past a frame rounded ' + r + 'px' });
      }
    }
  }
  return JSON.stringify({ seen, amiss });
})()`

// cornerPage holds the tables whose corners S299 found painted past the frame on paper: a table part with a head and
// four rows (the last one striped where a theme stripes the even rows), Markdown's table in a text, and fields.
const cornerPage = `template: report
lang: en
title: Print
sections:
  - heading: Print
    parts:
      - table:
          columns: [Name, Owner, Pages]
          rows:
            - [Wiki, Ops, '120']
            - [Docs, Web, '48']
            - [Blog, Web, '12']
            - [Help, Support, '30']
      - text: |
          | Step | Who |
          | --- | --- |
          | Copy | Ops |
          | Check | Web |
      - fields:
          - { name: read_only, type: bool, required: true, text: Refuses edits, default: false }
          - { name: banner, type: string, text: Shown on every page }
`

const lookPaperCornerFix = "on paper, where no box cuts a table to its round corners, round a cell that paints a ground at a box's corner " +
	"by var(--radius)"

// lookPaperCorner measures, on paper (measurePaperCorner), cornerPage in every theme and every page of floePages.
func lookPaperCorner(t *testing.T, s *site) measured {
	t.Helper()

	onPaper(t, s)
	k, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	_, _, themes, _ := k.Names()
	var m measured
	page := s.write(t, "corner.yaml", cornerPage)
	for _, theme := range themes {
		s.floe(t, "publish", page, "--slug", "corner-"+theme, "--theme", theme)
		s.b.navigate("/a/corner-" + theme + "/?raw")
		m.add(s.b.measure("cornerPage in "+theme, measurePaperCorner))
	}
	s.floePages(t, func(what string) {
		m.add(s.b.measure(what, measurePaperCorner))
	})
	return m
}

// brokenPaperCorner draws a part of one's own whose round box holds a table with a painted head.
func brokenPaperCorner(t *testing.T, s *site) (string, measured) {
	t.Helper()

	html := `<div data-floe-part="framed"><table><thead><tr><th>One</th><th>Two</th></tr></thead>` +
		`<tbody><tr><td>1</td><td>2</td></tr></tbody></table></div>`
	css := ":scope { border: 1px solid; border-radius: 12px; }\n:scope table { border-collapse: collapse; width: 100%; }\n" +
		":scope th { background: black; color: white; }\n"
	onPaper(t, s)
	s.brokenPage(t, ownPart("framed", html, css), htmlPage(html))
	return "framed", s.b.measure("broken", measurePaperCorner)
}
