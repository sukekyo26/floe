package tmpl_test

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"floe/internal/files"
	"floe/internal/i18n"
	"floe/internal/kit"
	"floe/internal/tmpl"
	"floe/internal/usererr"
)

// floeKit returns floe's own parts, themes and templates.
func floeKit(t *testing.T) *kit.Kit {
	t.Helper()
	k, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// exampleImages is the directory of floe's template name, where its example.yaml finds its images, as floe
// template check finds a template's of one's own.
func exampleImages(t *testing.T, name string) *files.Root {
	t.Helper()
	images := files.NewRoot(filepath.Join("..", "kit", "floe", "templates", name))
	t.Cleanup(func() {
		if err := images.Close(); err != nil {
			t.Error(err)
		}
	})
	return images
}

// told words err as the command line does.
func told(err error) string {
	return usererr.Tell(i18n.EnglishCatalog(), err).Render("floe: ")
}

// handoff draws from its date alone: each count of a list left out is 0, and the sections left out are not drawn.
func TestDrawHandoffDateAlone(t *testing.T) {
	t.Parallel()

	src := []byte("template: handoff\nlang: en\ntitle: Quiet day\ndate: 2030-05-14\n")
	page, _, err := tmpl.Draw(floeKit(t), "handoff.yaml", src, tmpl.Options{Theme: "", Untitled: "", Images: nil, ImagesDir: ""})
	if err != nil {
		t.Fatal(told(err))
	}
	for _, id := range []string{"asks", "done", "doing", "next", "notes"} {
		if bytes.Contains(page, []byte(`id="`+id+`"`)) {
			t.Errorf("the section %s, left out, is drawn", id)
		}
	}
	if n := bytes.Count(page, []byte("<b>0</b> ")); n != 4 {
		t.Errorf("%d counts of 0 apart from their words, want 4", n)
	}
}

// handoff's arrow stands between the one who hands over and the one who takes, and only when both are written.
func TestDrawHandoffHands(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct{ hands, want string }{
		{"from: Mina\nto: Kenji\n", `<span class="hands">Mina → Kenji</span>`},
		{"from: Mina\n", `<span class="hands">Mina</span>`},
		{"to: Kenji\n", `<span class="hands">Kenji</span>`},
	} {
		src := []byte("template: handoff\nlang: en\ntitle: x\ndate: 2030-05-14\n" + tt.hands)
		page, _, err := tmpl.Draw(floeKit(t), "handoff.yaml", src, tmpl.Options{Theme: "", Untitled: "", Images: nil, ImagesDir: ""})
		if err != nil {
			t.Fatal(told(err))
		}
		if !bytes.Contains(page, []byte(tt.want)) {
			t.Errorf("%q draws no %s", tt.hands, tt.want)
		}
	}
}

// adr stamps each state in its own class, tone and word, and shows the record that superseded it, in warn, only when
// it is one.
func TestDrawAdrStates(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct{ lang, state, tone, word, by string }{
		{"en", "proposed", ` data-floe-tone="warn"`, "Proposed", ""},
		{"en", "accepted", ` data-floe-tone="good"`, "Accepted", ""},
		{"en", "rejected", ` data-floe-tone="bad"`, "Rejected", ""},
		{"en", "deprecated", ` data-floe-tone="muted"`, "Deprecated", ""},
		{"en", "superseded", ` data-floe-tone="muted"`, "Superseded", "Superseded by"},
		{"ja", "proposed", ` data-floe-tone="warn"`, "提案", ""},
		{"ja", "accepted", ` data-floe-tone="good"`, "採用", ""},
		{"ja", "rejected", ` data-floe-tone="bad"`, "却下", ""},
		{"ja", "deprecated", ` data-floe-tone="muted"`, "廃止", ""},
		{"ja", "superseded", ` data-floe-tone="muted"`, "置き換え済み", "置き換えた記録"},
	} {
		src := "template: adr\nlang: " + tt.lang + "\ntitle: x\nstatus: " + tt.state + "\ncontext: c\ndecision: d\n"
		if tt.by != "" {
			src += "superseded_by: ADR 0012\n"
		}
		page, _, err := tmpl.Draw(floeKit(t), "adr.yaml", []byte(src), tmpl.Options{Theme: "", Untitled: "", Images: nil, ImagesDir: ""})
		if err != nil {
			t.Fatal(told(err))
		}
		if want := `<p class="status ` + tt.state + `" data-floe-part="cell"` + tt.tone + `>` + tt.word + `</p>`; !bytes.Contains(page, []byte(want)) {
			t.Errorf("%s %s draws no %s", tt.lang, tt.state, want)
		}
		by := `<div class="superseded-by" data-floe-part="note" data-floe-tone="warn"><p>` + tt.by + `: `
		if got := bytes.Contains(page, []byte(`class="superseded-by"`)); got != (tt.by != "") || got && !bytes.Contains(page, []byte(by)) {
			t.Errorf("%s %s: the record superseding it drawn = %v, want %v as %s", tt.lang, tt.state, got, tt.by != "", by)
		}
	}
}

// postmortem draws each severity and each state of an action in its own class, tone and word.
func TestDrawPostmortem(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct{ lang, level, levelTone, levelWord, state, stateTone, stateWord string }{
		{"en", "high", ` data-floe-tone="bad"`, "High", "todo", ` data-floe-tone="warn"`, "To do"},
		{"en", "medium", ` data-floe-tone="warn"`, "Medium", "doing", "", "In progress"},
		{"en", "low", ` data-floe-tone="muted"`, "Low", "done", ` data-floe-tone="good"`, "Done"},
		{"ja", "high", ` data-floe-tone="bad"`, "重大", "todo", ` data-floe-tone="warn"`, "これから"},
		{"ja", "medium", ` data-floe-tone="warn"`, "中程度", "doing", "", "作業中"},
		{"ja", "low", ` data-floe-tone="muted"`, "軽微", "done", ` data-floe-tone="good"`, "済み"},
	} {
		page := drawPostmortem(t, "lang: "+tt.lang+"\nseverity: "+tt.level+"\nactions: [{what: w, state: "+tt.state+"}]\n")
		for _, want := range []string{
			`<span class="severity ` + tt.level + `" data-floe-part="cell"` + tt.levelTone + `>` + tt.levelWord + `</span>`,
			`<span class="state ` + tt.state + `" data-floe-part="cell"` + tt.stateTone + `>` + tt.stateWord + `</span>`,
		} {
			if !bytes.Contains(page, []byte(want)) {
				t.Errorf("%s %s %s draws no %s", tt.lang, tt.level, tt.state, want)
			}
		}
	}
}

// postmortem draws no badge for a severity left out, and the owner and state columns of its actions only when an
// action has one; an action without a state has an empty cell.
func TestDrawPostmortemLeftOut(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, data string
		want, not  []string
	}{
		{
			"no severity", "lang: en\nactions: [{what: w, state: done}]\n",
			[]string{`<th>State</th>`, `<span class="state done" data-floe-part="cell" data-floe-tone="good">`},
			[]string{`class="severity`, `<th>Owner</th>`},
		},
		{
			"no state", "lang: en\nseverity: low\nactions: [{what: w, owner: o}]\n",
			[]string{`<span class="severity low" data-floe-part="cell" data-floe-tone="muted">`, `<th>Owner</th>`, `<td>o</td>`},
			[]string{`class="state`, `<th>State</th>`},
		},
		{
			"some states", "lang: ja\nactions: [{what: a, state: done}, {what: b}]\n",
			[]string{`<th>状態</th>`, `<td><span class="state done" data-floe-part="cell" data-floe-tone="good">済み</span></td>`, `<td>b</td><td></td>`},
			[]string{`<th>担当</th>`},
		},
	} {
		page := drawPostmortem(t, tt.data)
		for _, want := range tt.want {
			if !bytes.Contains(page, []byte(want)) {
				t.Errorf("%s draws no %s", tt.name, want)
			}
		}
		for _, not := range tt.not {
			if bytes.Contains(page, []byte(not)) {
				t.Errorf("%s draws %s", tt.name, not)
			}
		}
	}
}

// drawPostmortem draws a postmortem of the required keys and data.
func drawPostmortem(t *testing.T, data string) []byte {
	t.Helper()

	src := "template: postmortem\ntitle: x\nsummary: s\ntimeline: [{date: '10:42', title: t}]\ncause: c\n" + data
	page, _, err := tmpl.Draw(floeKit(t), "pm.yaml", []byte(src), tmpl.Options{Theme: "", Untitled: "", Images: nil, ImagesDir: ""})
	if err != nil {
		t.Fatal(told(err))
	}
	return page
}

// runbook draws a step of its rollback as one of its steps, its owner badge beside the heading, which takes its id
// from the title alone; what is left out has no section.
func TestDrawRunbook(t *testing.T) {
	t.Parallel()

	step := "{title: Restart, who: Ops, text: t, run: {steps: [{run: ls}]}, if_fails: f}"
	ids := regexp.MustCompile(` id="[^"]*"`)
	for _, tt := range []struct{ lang, fails string }{{"en", "If it fails"}, {"ja", "失敗したら"}} {
		page := drawRunbook(t, "lang: "+tt.lang+"\nneeds: [n]\ncaution: c\nsteps: ["+step+"]\nrollback: ["+step+"]\n")
		lists := strings.Split(string(page), `<ol class="steps" data-floe-look="numbered">`)
		if len(lists) != 3 {
			t.Fatalf("%s: %d lists of steps, want 2", tt.lang, len(lists)-1)
		}
		steps, _, _ := strings.Cut(lists[1], "</ol>")
		back, _, _ := strings.Cut(lists[2], "</ol>")
		if ids.ReplaceAllString(steps, "") != ids.ReplaceAllString(back, "") {
			t.Errorf("%s: a step of the rollback\n%s\nis not drawn as one of the steps\n%s", tt.lang, back, steps)
		}
		for _, want := range []string{`<h3 id="restart">Restart</h3><span class="who">Ops</span>`, `<div class="fails" data-floe-part="note" data-floe-tone="bad"><strong class="title">` + tt.fails + `</strong>`} {
			if !strings.Contains(steps, want) {
				t.Errorf("%s draws no %s", tt.lang, want)
			}
		}
		for _, want := range []string{`class="needs"`, `class="caution"`} {
			if !bytes.Contains(page, []byte(want)) {
				t.Errorf("%s draws no %s", tt.lang, want)
			}
		}
	}
	page := drawRunbook(t, "lang: en\nsteps: [{title: t}]\n")
	for _, not := range []string{`class="rollback"`, `class="needs"`, `class="caution"`, `class="who"`, `class="fails"`} {
		if bytes.Contains(page, []byte(not)) {
			t.Errorf("left out, %s is drawn", not)
		}
	}
}

// drawRunbook draws a runbook of data.
func drawRunbook(t *testing.T, data string) []byte {
	t.Helper()

	page, _, err := tmpl.Draw(floeKit(t), "rb.yaml", []byte("template: runbook\ntitle: x\n"+data), tmpl.Options{Theme: "", Untitled: "", Images: nil, ImagesDir: ""})
	if err != nil {
		t.Fatal(told(err))
	}
	return page
}

// slides draws a slide without parts as a divider on the band, the cover on the band too, each slide first with its
// number from 1 and the count of them as text, the / hidden from a screen reader and the words read for it in the
// page's language, and the hint in the page's language.
func TestDrawSlides(t *testing.T) {
	t.Parallel()

	slide := regexp.MustCompile(`<li class="slide[^"]*"[^>]*>\n<p class="number">.*</p>`)
	number := func(slide, n, total, of string) string {
		return `<p class="number"><span class="floe-hidden">` + slide + ` </span>` + n +
			`<span aria-hidden="true"> / </span><span class="floe-hidden"> ` + of + ` </span>` + total + `</p>`
	}
	for _, tt := range []struct{ lang, direction, html, hint, slide, of string }{
		{"en", "", `<html lang="en">`, "Scroll for the next slide", "Slide", "of"},
		{"ja", "", `<html lang="ja">`, "スクロールで次へ", "スライド", "、全"},
		{"en", "down", `<html lang="en" data-direction="down">`, "Scroll for the next slide", "Slide", "of"},
		{"en", "across", `<html lang="en" data-direction="across">`, "Click, then → for the next slide; on a phone, swipe", "Slide", "of"},
		{"ja", "across", `<html lang="ja" data-direction="across">`, "クリックして → で次へ。スマホはなぞる", "スライド", "、全"},
	} {
		src := "template: slides\nlang: " + tt.lang + "\ntitle: x\n"
		if tt.direction != "" {
			src += "direction: " + tt.direction + "\n"
		}
		src += "slides:\n  - {heading: a, parts: [{text: t}]}\n  - {heading: b}\n  - {heading: c, parts: [{text: u}]}\n"
		page, _, err := tmpl.Draw(floeKit(t), "sl.yaml", []byte(src), tmpl.Options{Theme: "", Untitled: "", Images: nil, ImagesDir: ""})
		if err != nil {
			t.Fatal(told(err))
		}
		got := strings.Join(slide.FindAllString(string(page), -1), "\n")
		want := `<li class="slide">` + "\n" + number(tt.slide, "1", "3", tt.of) + "\n" +
			`<li class="slide divider" data-floe-look="band">` + "\n" + number(tt.slide, "2", "3", tt.of) + "\n" +
			`<li class="slide">` + "\n" + number(tt.slide, "3", "3", tt.of)
		if got != want {
			t.Errorf("%s %s: slides\n%s\nwant\n%s", tt.lang, tt.direction, got, want)
		}
		for _, want := range []string{tt.html, `<header class="slide cover" data-floe-look="band">`, `<p class="hint">` + tt.hint + `</p>`} {
			if !bytes.Contains(page, []byte(want)) {
				t.Errorf("%s %s draws no %s", tt.lang, tt.direction, want)
			}
		}
	}
	page, _, err := tmpl.Draw(floeKit(t), "sl.yaml", []byte("template: slides\nlang: en\ntitle: x\nslides: [{heading: a}]\n"), tmpl.Options{Theme: "", Untitled: "", Images: nil, ImagesDir: ""})
	if want := `<li class="slide divider" data-floe-look="band">` + "\n" + number("Slide", "1", "1", "of"); err != nil || !bytes.Contains(page, []byte(want)) {
		t.Errorf("one slide draws no %s\n%s", want, told(err))
	}
}

// slides refuses empty parts, a slide without a heading, a key of its own it does not know and a direction of
// none of its own, by its schema.
func TestSlidesRefused(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct{ data, want string }{
		{"slides: [{heading: h, parts: []}]\n", "sl.yaml:4:23: minItems: got 0, want 1"},
		{"slides: [{parts: [{text: t}]}]\n", "sl.yaml:4:10: missing property 'heading'"},
		{"author: a\nslides: [{heading: h}]\n", "sl.yaml:4:9: additional properties 'author' not allowed"},
		{"direction: sideways\nslides: [{heading: h}]\n", "sl.yaml:4:12: value must be one of 'down', 'across'"},
	} {
		_, _, err := tmpl.Draw(floeKit(t), "sl.yaml", []byte("template: slides\nlang: en\ntitle: x\n"+tt.data), tmpl.Options{Theme: "", Untitled: "", Images: nil, ImagesDir: ""})
		if got := told(err); got != tt.want {
			t.Errorf("%q: %s, want %s", tt.data, got, tt.want)
		}
	}
}

// report draws a section's subsections after its parts, each a section of an h3, and a section with no heading.
func TestDrawReportSubsections(t *testing.T) {
	t.Parallel()

	src := "template: report\nlang: en\ntitle: x\nsections:\n" +
		"  - {heading: a, parts: [{text: t}], sections: [{heading: b, parts: [{text: u}]}, {heading: c}]}\n" +
		"  - {parts: [{text: v}]}\n"
	page, _, err := tmpl.Draw(floeKit(t), "r.yaml", []byte(src), tmpl.Options{Theme: "", Untitled: "", Images: nil, ImagesDir: ""})
	if err != nil {
		t.Fatal(told(err))
	}
	got := strings.Join(regexp.MustCompile(`<section[^>]*>|<h[23][^>]*>[^<]*|<p>[^<]*`).FindAllString(string(page), -1), "\n")
	want := "<section>\n<h2 id=\"a\">a\n<p>t\n<section class=\"sub\">\n<h3 id=\"b\">b\n<p>u\n<section class=\"sub\">\n<h3 id=\"c\">c\n<section>\n<p>v"
	if got != want {
		t.Errorf("sections\n%s\nwant\n%s", got, want)
	}
}

// report refuses, by its schema, no subsections written as [], a subsection without a heading or with an empty one, a subsection's subsections or
// keys it does not know, and subsections of a section with no heading or an empty one: an h3 would stand under the h1.
func TestReportRefused(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct{ data, want string }{
		{"sections: [{heading: a, sections: [{parts: [{text: t}]}]}]\n", "r.yaml:4:36: missing property 'heading'"},
		{"sections: [{heading: a, sections: [{heading: ''}]}]\n", "r.yaml:4:46: minLength: got 0, want 1"},
		{"sections: [{heading: a, sections: [{heading: b, sections: []}]}]\n", "r.yaml:4:49: additional properties 'sections' not allowed"},
		{"sections: [{heading: a, sections: []}]\n", "r.yaml:4:25: minItems: got 0, want 1"},
		{"sections: [{heading: a, sections: [{heading: b, look: c}]}]\n", "r.yaml:4:55: additional properties 'look' not allowed"},
		{"sections: [{sections: [{heading: b}]}]\n", "r.yaml:4:12: properties 'heading' required, if 'sections' exists"},
		{"sections: [{heading: '', sections: [{heading: b}]}]\n", "r.yaml:4:22: minLength: got 0, want 1"},
		{"sections: [{heading: '', parts: [{text: t}]}]\n", "r.yaml:4:22: minLength: got 0, want 1"},
	} {
		_, _, err := tmpl.Draw(floeKit(t), "r.yaml", []byte("template: report\nlang: en\ntitle: x\n"+tt.data), tmpl.Options{Theme: "", Untitled: "", Images: nil, ImagesDir: ""})
		if got := told(err); got != tt.want {
			t.Errorf("%q: %s, want %s", tt.data, got, tt.want)
		}
	}
}

// The example.yaml of each of floe's templates is drawn with every theme of floe. Pages drawn as develop drew
// them are internal/corpus's.
func TestDrawExamples(t *testing.T) {
	t.Parallel()

	k := floeKit(t)
	_, _, themes, templates := k.Names()
	for _, name := range templates {
		tpl, _, err := k.Template(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, theme := range themes {
			if _, _, err := tmpl.Draw(k, name+".yaml", englishExample(tpl), tmpl.Options{Theme: theme, Untitled: "", Images: exampleImages(t, name), ImagesDir: ""}); err != nil {
				t.Errorf("%s in %s: %s", name, theme, told(err))
			}
		}
	}
}

// A page drawn twice from one input is the same bytes, report's example and items of format html, diagrams and
// scripts too: no mark of a drawing is left in it, so that drawing a stored page again keeps it when nothing changed.
func TestDrawTwiceSame(t *testing.T) {
	t.Parallel()

	k := floeKit(t)
	tpl, _, err := k.Template("report")
	if err != nil {
		t.Fatal(err)
	}
	o := tmpl.Options{Theme: "", Untitled: "", Images: nil, ImagesDir: ""}
	for name, data := range map[string][]byte{"report's example": englishExample(tpl), "drawnTwice": []byte(drawnTwice)} {
		first, _, err := tmpl.Draw(k, "report.yaml", data, o)
		if err != nil {
			t.Fatal(told(err))
		}
		second, _, err := tmpl.Draw(k, "report.yaml", data, o)
		if err != nil {
			t.Fatal(told(err))
		}
		if !bytes.Equal(first, second) {
			t.Errorf("two drawings of %s differ", name)
		}
	}
}

// drawnTwice is a report of an html part, a diagram and a script, which report's example has not, for
// TestDrawTwiceSame; the example brings the contents, their ids, subsections, copy buttons and pills.
const drawnTwice = `template: report
lang: en
sections:
  - heading: Twice
    parts:
      - html: <details><summary>What the freeze covers</summary><p>Edits and uploads.</p></details>
      - diagram:
          title: The pages from the old server to the new host
          parts:
            - graph:
                x: 20
                y: 20
                nodes:
                  - box: { name: old, rows: [Old server] }
                  - box: { name: new, rows: [New host] }
                edges:
                  - { from: old, to: new }
      - script:
          data: { pages: 1840 }
          js: |
            function (el, data) { el.textContent = data.pages + ' pages'; }
`

// A page whose data names no title takes Untitled, the slug, as its title, and a title written wins over it.
func TestUntitledTakesSlug(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct{ title, want string }{
		{"", "<title>notes</title>"},
		{"title: Plan\n", "<title>Plan</title>"},
	} {
		page, _, err := tmpl.Draw(floeKit(t), "notes.yaml", []byte("template: report\nlang: en\n"+tt.title),
			tmpl.Options{Theme: "", Untitled: "notes", Images: nil, ImagesDir: ""})
		if err != nil {
			t.Fatal(told(err))
		}
		if !strings.Contains(string(page), tt.want) {
			t.Errorf("%q: the page holds no %s", tt.title, tt.want)
		}
	}
}
