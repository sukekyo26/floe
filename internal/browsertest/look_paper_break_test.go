package browsertest_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"floe/internal/kit"
)

// paperHeight is an A4 sheet's height less Chrome's margins of 1cm, in CSS px: 277mm.
const paperHeight = 1047

// slidesHeight is an A4 sheet's width, in CSS px: slides prints on a landscape sheet with no margin (its @page).
const slidesHeight = 793

// measurePaperBreak lays the page, drawn for print, in columns of a sheet's text (width by height), which Chrome breaks
// as it breaks pages, and moves it down by an empty block from 0 to a sheet's height, 20px a step. At each step it
// tells each element that lies over its sibling before it in the same column further than it does unbroken (where a
// part draws one over another by design), but in a card (cards, any of the elements it picks), as base.css's LIMIT
// tells. It returns {seen, amiss}: the pairs of siblings it measured, and the part each one lain over is in, with how
// far, the most of every step.
func measurePaperBreak(width, height int, cards string) string {
	return fmt.Sprintf(`(() => {
  `+partOfJS+`
  const name = (e) => e.tagName.toLowerCase() + (e.dataset.floePart ? '[' + e.dataset.floePart + ']' : e.classList.length ? '.' + e.classList[0] : '');
  const shown = (e) => { const s = getComputedStyle(e); return e.getClientRects().length && s.position !== 'absolute' && s.position !== 'fixed'; };
  const over = (want) => {
    const found = new Map();
    for (const parent of document.querySelectorAll('body, body *')) {
      if (parent.closest(%[3]q)) continue;
      const kids = [...parent.children].filter((e) => e.id !== 'floe-test-spacer' && shown(e));
      for (let i = 1; i < kids.length; i++) {
        const a = [...kids[i - 1].getClientRects()].at(-1), b = kids[i].getClientRects()[0];
        if (Math.abs(a.left - b.left) > %[1]d / 2 || b.left >= a.right || b.right <= a.left) continue;
        const by = Math.round(a.bottom - b.top);
        const key = name(parent) + ' > ' + name(kids[i - 1]) + ' under ' + name(kids[i]);
        if (by > 1 && b.bottom > a.top && by > (want.get(key)?.by ?? 0)) found.set(key, { at: partOf(kids[i - 1]), by });
        seen++;
      }
    }
    return found;
  };
  let seen = 0;
  const unbroken = over(new Map());
  const style = document.createElement('style');
  style.textContent = 'body { column-width: %[1]dpx; column-gap: 40px; column-fill: auto; width: %[1]dpx; height: %[2]dpx; margin: 0; }';
  const spacer = document.createElement('div');
  spacer.id = 'floe-test-spacer';
  document.head.append(style);
  document.body.prepend(spacer);
  const worst = new Map();
  for (let k = 0; k < %[2]d; k += 20) {
    spacer.style.height = k + 'px';
    for (const [key, v] of over(unbroken)) if (v.by > (worst.get(key)?.by ?? 0)) worst.set(key, v);
  }
  spacer.remove();
  style.remove();
  const amiss = [...worst].map(([key, v]) => ({ at: v.at, text: key + ' by ' + v.by + 'px at a page break' }));
  return JSON.stringify({ seen, amiss });
})()`, width, height, cards)
}

// cardsIn returns a selector of the cards of the parts of k that take the look cards.
func cardsIn(t *testing.T, k *kit.Kit) string {
	t.Helper()

	parts, _, _, _ := k.Names()
	var in []string
	for _, name := range parts {
		p, _ := k.Part(name)
		if slices.Contains(p.Looks(), "cards") {
			in = append(in, `[data-floe-part="`+name+`"] .card`)
		}
	}
	if len(in) == 0 {
		t.Fatal("no part takes the look cards: what measurePaperBreak leaves out is renamed or gone")
	}
	return strings.Join(in, ", ")
}

// breakPage holds what S184 found drawn over at a page's end: code in a card (options sends a card whole to the next
// page), Markdown's code in a text and in a note, each followed by a part.
const breakPage = `template: report
lang: en
title: Print
sections:
  - heading: Print
    parts:
      - options:
          - title: An option
            parts:
              - code: { text: "one\ntwo\nthree\nfour\nfive\n" }
          - { title: Another, text: other }
      - text: |
          Before.

          ` + "```" + `
          one
          two
          three
          four
          five
          ` + "```" + `
      - note:
          text: |
            ` + "```" + `
            one
            two
            three
            four
            five
            ` + "```" + `
      - tree:
          - { path: pages/, note: what export writes }
          - { path: pages/home.md }
`

const lookPaperBreakFix = "on paper (print), stack parts and sections in a column of flex, not in a grid that stands in a grid, " +
	"whose rows Chrome grows not for a box sent on to the next page"

// lookPaperBreak measures, on paper (measurePaperBreak), breakPage in every theme and the example of every template
// in every theme (slides on its landscape sheet).
// LIMIT: every-part is not measured: within a part, a grid in a grid draws over a box breaking in it (checks' items),
// as in a card; measure it when parts stack so on paper too.
func lookPaperBreak(t *testing.T, s *site) measured {
	t.Helper()

	onPaper(t, s)
	var m measured
	page := s.write(t, "break.yaml", breakPage)
	k, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	_, _, themes, _ := k.Names()
	cards := cardsIn(t, k)
	for _, theme := range themes {
		s.floe(t, "publish", page, "--slug", "break-"+theme, "--theme", theme)
		s.b.navigate("/a/break-" + theme + "/?raw")
		m.add(s.b.measure("breakPage in "+theme, measurePaperBreak(paperWidth, paperHeight, cards)))
	}
	s.floePages(t, func(what string) {
		if !strings.Contains(what, " in ") {
			return
		}
		if strings.HasPrefix(what, "slides in ") {
			s.b.size(slidesWidth, 1000, false)
			defer s.b.size(paperWidth, 1000, false)
			m.add(s.b.measure(what, measurePaperBreak(slidesWidth, slidesHeight, cards)))
			return
		}
		m.add(s.b.measure(what, measurePaperBreak(paperWidth, paperHeight, cards)))
	})
	return m
}

// brokenPaperBreak draws a part of one's own that stacks, in a grid that stands in its own grid, a block whose box is
// sent on to the next page (the block starts on the page before), and a line.
func brokenPaperBreak(t *testing.T, s *site) (string, measured) {
	t.Helper()

	html := `<div data-floe-part="stacked"><div class="in"><div><p>one</p><pre>two</pre></div><p>after</p></div></div>`
	css := ":scope, .in { display: grid; gap: 1rem; }\npre { height: 8rem; break-inside: avoid; }\n"
	onPaper(t, s)
	s.brokenPage(t, ownPart("stacked", html, css), htmlPage(html))
	return "stacked", s.b.measure("broken", measurePaperBreak(paperWidth, paperHeight, ".card"))
}
