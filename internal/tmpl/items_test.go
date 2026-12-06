package tmpl_test

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"floe/internal/files"
	"floe/internal/kit"
	"floe/internal/testfs"
	"floe/internal/tmpl"
	"floe/internal/usererr"
)

// htmlSchema is a template's schema of an item h of format html, and t of plain text.
const htmlSchema = `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object",
"properties": {"h": {"type": "string", "format": "html"}, "g": {"type": "string", "format": "html"}, "t": {}}}`

// htmlPage is a page that draws h in a section's div, as report does.
func htmlPage(body string) string {
	return "<!doctype html>\n<html lang=\"{{.Lang}}\"><head><title>{{.Title}}</title></head>\n<body>\n" + body +
		"\n</body></html>\n"
}

// quoted is s in YAML's double quotes.
func quoted(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// An item of format html that changes the page drawn around it is refused at it, saying what to close; one that
// changes none is drawn as written, with no mark of floe's left in the page. In a table, text page.html writes
// beside an item is moved before the table alone, and the item is not refused for it.
func TestHTMLItems(t *testing.T) {
	t.Parallel()

	section := htmlPage("<section><div>{{.Data.h}}</div><p>after</p></section>")
	for _, tt := range []struct {
		page, h, want string
	}{
		{section, `<p>a <b>b</b></p><svg viewBox="0 0 1 1"><path d="M0 0"/></svg><br><img src="x">`, ""},
		{section, "<DIV>x</div>", ""},
		{section, "<table><tr><td>x</table>", ""},
		{section, "<ul><li>a<li>b</ul>", ""},
		{section, "<b><i>x</b></i>", ""},
		{section, "</br>", ""},
		{section, "<template><b></template>", ""},
		{section, "<image src=x>", ""},
		{section, `<svg><circle r="1"/><foreignObject><div>x</div></foreignObject></svg>`, ""},
		{section, "<textarea><b></textarea>", ""},
		{section, "<script>console.log(1)</script>", ""},
		{section, "x <", ""},
		{section, `<!-- <meta charset="utf-8"> -->`, ""},
		{section, `<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter">`, ""},
		{section, "<div><b>x</div>", "d.yaml:3:4: HTML changes the page around it at <b>: close in it each element and comment it opens, and close no element it did not open"},
		{section, "<p><b>x</p>", "d.yaml:3:4: HTML changes the page around it at <b>: close in it each element and comment it opens, and close no element it did not open"},
		{section, "<div/>x", "d.yaml:3:4: HTML changes the page around it at <div>: close in it each element and comment it opens, and close no element it did not open"},
		{section, "x</section>", "d.yaml:3:4: HTML changes the page around it at </div> </section>: close in it each element and comment it opens, and close no element it did not open"},
		{section, "x <!-- y", "d.yaml:3:4: HTML changes the page around it at <!--: close in it each element and comment it opens, and close no element it did not open"},
		{section, `<b class="x>y</b>`, "d.yaml:3:4: HTML changes the page around it at <b class=\"x>y</b>: close in it each element and comment it opens, and close no element it did not open"},
		{section, "<script>x", "d.yaml:3:4: HTML changes the page around it at <script>: close in it each element and comment it opens, and close no element it did not open"},
		{section, "<svg><![CDATA[></svg>", "d.yaml:3:4: HTML changes the page around it at <svg>: close in it each element and comment it opens, and close no element it did not open"},
		{section, "<svg><title><!--</title></svg>", "d.yaml:3:4: HTML changes the page around it at <!--: close in it each element and comment it opens, and close no element it did not open"},
		{section, "<svg><script></section></script></svg>", "d.yaml:3:4: HTML changes the page around it at </div> </section>: close in it each element and comment it opens, and close no element it did not open"},
		{section, "<svg><title><b>x</title></svg>", "d.yaml:3:4: HTML changes the page around it at <svg> <title> <b>: close in it each element and comment it opens, and close no element it did not open"},
		{section, "a</b", "d.yaml:3:4: HTML changes the page around it at </b: close in it each element and comment it opens, and close no element it did not open"},
		{section, "<!DOCTYPE x", "d.yaml:3:4: HTML changes the page around it at <!DOCTYPE x: close in it each element and comment it opens, and close no element it did not open"},
		{section, `<META http-equiv="refresh" content="0">`, `d.yaml:2:11: the page drawn from this file has <meta http-equiv="refresh" content="0"/>, which page.html, a part's part.html or an item of format html writes: a page floe draws is static, and takes a <meta> for its charset or its viewport alone; leave it out`},
		{section, `<svg><title><meta http-equiv="refresh" content="0"></title></svg>`, `d.yaml:2:11: the page drawn from this file has <meta http-equiv="refresh" content="0"/>, which page.html, a part's part.html or an item of format html writes: a page floe draws is static, and takes a <meta> for its charset or its viewport alone; leave it out`},
		{section, "<style>p{}</style>", "d.yaml:2:11: the page drawn from this file has a <style>, which page.html, a part's part.html or an item of format html writes: write the CSS in the template's page.css, which floe puts into the page in a layer under the parts' and the theme's, or in the part's part.css"},
		{section, "<noscript><p>x</p></noscript>", "d.yaml:2:11: the page drawn from this file has a <noscript>, which page.html, a part's part.html or an item of format html writes: floe does not check what it holds, which works where scripts are off; leave it out"},
		{section, `<span data-floe-part="nope">x</span>`, "d.yaml:3:4: the page drawn from this file names nope in data-floe-part, which there is none of; use "},
		{htmlPage("<p>{{.Data.h}}</p>"), "<table><tr><td>x</td></tr></table>", "d.yaml:3:4: HTML changes the page around it at </p>: close in it each element and comment it opens, and close no element it did not open"},
		{htmlPage("<p><b>{{.Data.t}}</p><div>{{.Data.h}}</div>"), "plain", ""},
		{htmlPage("<table><tbody>{{.Data.h}}</tbody></table>"), "<tr><td>x</td></tr>", ""},
		{htmlPage("<table><tbody>{{.Data.h}}x</tbody></table>"), "<tr><td>x</td></tr>", ""},
		{htmlPage("<table><thead>{{.Data.h}}x</thead></table>"), "<tr><th>x</th></tr>", ""},
		{htmlPage("<table><tfoot>{{.Data.h}}x</tfoot></table>"), "<tr><td>x</td></tr>", ""},
		{htmlPage("<table>{{.Data.h}}x</table>"), "<tbody><tr><td>x</td></tr></tbody>", ""},
		{htmlPage("<table><tr>{{.Data.h}}x</tr></table>"), "<td>x</td>", ""},
		{htmlPage("<table><tbody>{{.Data.h}} x </tbody></table>"), "<tr><td>x</td></tr>", ""},
		{htmlPage("<table><tbody>{{.Data.h}}{{.Data.t}}</tbody></table>"), "<tr><td>x</td></tr>", ""},
		{htmlPage("<table><tbody>{{.Data.h}}x</tbody></table>"), "<tr><td><b>x</td></tr>", ""},
		{htmlPage("<table><tbody>x{{.Data.h}}</tbody></table>"), "<tr><td>x</td></tr>", ""},
		{htmlPage("<table><tbody>{{.Data.h}}x</tbody></table>"), "<tr><td>x</td>", changes("3:4", "<tr>")},
		{htmlPage("<table><tbody>{{.Data.h}}x</tbody></table>"), "<td>x</td>", changes("3:4", "<tr>")},
		{htmlPage("<table>{{.Data.h}}x</table>"), "<tr><td>x</td></tr>", changes("3:4", "<tbody>")},
		{htmlPage("<table><tr>{{.Data.h}}x</tr></table>"), "<tr><td>x</td></tr>", changes("3:4", "</tr>")},
		// What an item leaves open in a table, the parser puts before it with the item's end: named by reading the item
		// again in the element its start is in.
		{htmlPage("<table><tbody>{{.Data.h}}</tbody></table>"), "<b>x", changes("3:4", "<b>")},
		{htmlPage("<table><tbody><tr>{{.Data.h}}</tr></tbody></table>"), "<b><i>x", changes("3:4", "<b> <i>")},
		{htmlPage("<table><tbody>{{.Data.h}}</tbody></table>"), "<textarea>x", changes("3:4", "<textarea>")},
		{htmlPage("<table><tbody>{{.Data.h}}</tbody></table>"), "<!--x", changes("3:4", "<!--")},
		{htmlPage("<svg>{{.Data.h}}</svg>"), "<b>x", changes("3:4", "<b> </svg>")},
		{htmlPage("<table><tbody>{{.Data.h}}</tbody></table>"), `<tr><td>x</td></tr><meta http-equiv="refresh" content="0">`, `d.yaml:2:11: the page drawn from this file has <meta http-equiv="refresh" content="0"/>, which page.html, a part's part.html or an item of format html writes: a page floe draws is static, and takes a <meta> for its charset or its viewport alone; leave it out`},
		{htmlPage("<svg><foreignObject>{{.Data.h}}</foreignObject></svg><p>after</p>"), `<meta http-equiv="refresh" content="0">`, `d.yaml:2:11: the page drawn from this file has <meta http-equiv="refresh" content="0"/>, which page.html, a part's part.html or an item of format html writes: a page floe draws is static, and takes a <meta> for its charset or its viewport alone; leave it out`},
		{htmlPage("<textarea>{{.Data.h}}</textarea>"), "<b>x</b>", "d.yaml:2:11: page.html, or the part.html of a part holding it, puts the item h of format html in a text or an attribute of <textarea>, where HTML does not work: put it, or the part holding it, where elements go, or give the item another format"},
		{htmlPage("<xmp>{{.Data.h}}</xmp>"), "</xmp>x", "d.yaml:2:11: page.html, or the part.html of a part holding it, puts the item h of format html in a text or an attribute of <xmp>, where HTML does not work: put it, or the part holding it, where elements go, or give the item another format"},
		{htmlPage(`<div>{{.Data.h | printf "%s"}}</div>`), "<b>x</b>", "d.yaml:2:11: page.html, or the part.html of a part holding it, puts the item h of format html in a text or an attribute of <div>, where HTML does not work: put it, or the part holding it, where elements go, or give the item another format"},
		{htmlPage("<div>{{.Data.h}}</div><div>{{.Data.h}}</div>"), "<b>x</b>", ""},
		{htmlPage(`<a href="{{.Data.h}}">a</a>`), "<b>x</b>", "d.yaml:2:11: page.html, or the part.html of a part holding it, puts the item h of format html in a text or an attribute of <a>, where HTML does not work: put it, or the part holding it, where elements go, or give the item another format"},
		{htmlPage(`<div title="{{.Data.h}}">a</div>`), "<b>x</b>", "d.yaml:2:11: page.html, or the part.html of a part holding it, puts the item h of format html in a text or an attribute of <div>, where HTML does not work: put it, or the part holding it, where elements go, or give the item another format"},
		{htmlPage("<script>var h = {{.Data.h}};</script>"), "<b>x</b>", "d.yaml:2:11: page.html, or the part.html of a part holding it, puts the item h of format html in a text or an attribute of <script>, where HTML does not work: put it, or the part holding it, where elements go, or give the item another format"},
		{section, "a\n</p x=", "d.yaml:3:4: HTML changes the page around it at </p x=: close in it each element and comment it opens, and close no element it did not open"},
		{section, `<meta name="referrer" content="no-referrer">`, `d.yaml:2:11: the page drawn from this file has <meta name="referrer" content="no-referr…, which page.html, a part's part.html or an item of format html writes: a page floe draws is static, and takes a <meta> for its charset or its viewport alone; leave it out`},
		{section, `<meta name="VIEWPORT" content="width=device-width">`, ""},
		{section, `<p title="&#9;&#10; &#9;">x</p><p title="&#9;&#10;  &#9;">y</p>`, ""},
		{section, "<meta name=\"description\" content=\"a\nb\">", `d.yaml:2:11: the page drawn from this file has <meta name="description" content="a b"/>, which page.html, a part's part.html or an item of format html writes: a page floe draws is static, and takes a <meta> for its charset or its viewport alone; leave it out`},
	} {
		k := ownKit(t, nil, mine(tt.page, htmlSchema, nil))
		data := "lang: en\ntemplate: mine\nh: " + quoted(tt.h) + "\nt: t\n"
		page, _, err := tmpl.Draw(k, "d.yaml", []byte(data), none)
		got := ""
		if err != nil {
			got = told(err)
		}
		// The names to use are compared up to their head: the parts change as they are added
		if strings.HasSuffix(tt.want, "; use ") {
			got, _, _ = strings.Cut(got, "; use ")
			got += "; use "
		}
		if got != tt.want {
			t.Errorf("%s in %q: told\n%s\nwant\n%s", tt.h, tt.page, got, tt.want)
		}
		// The probes and the marks, comments, are taken out.
		if err == nil && (!strings.Contains(tt.h, "&#9;") && bytes.Contains(page, []byte("\t\n \t")) || !strings.Contains(tt.h, "<!--") && bytes.Contains(page, []byte("<!--"))) {
			t.Errorf("%s: a mark is left in the page\n%s", tt.h, page)
		}
	}
}

// Items are looked at in the order of the page: one that page.html puts in a <title> is refused, though it is
// drawn rightly elsewhere too, and past the first item that changes the page, none is.
func TestHTMLItemsInOrder(t *testing.T) {
	t.Parallel()

	k := ownKit(t, nil, mine(htmlPage("<div>{{.Data.h}}</div><div>{{.Data.g}}</div>"), htmlSchema, nil))
	if got, want := drawn(t, k, "lang: en\ntemplate: mine\nh: x<textarea>\ng: ok\n", none),
		"d.yaml:3:4: HTML changes the page around it at <textarea>: close in it each element and comment it opens, and close no element it did not open"; got != want {
		t.Errorf("told\n%s\nwant\n%s", got, want)
	}
	k = ownKit(t, nil, mine(strings.Replace(htmlPage("<div>{{.Data.h}}</div>"), "{{.Title}}", "{{.Data.h}}", 1), htmlSchema, nil))
	if got, want := drawn(t, k, "lang: en\ntemplate: mine\nh: <b>x</b>\n", none),
		"d.yaml:2:11: page.html, or the part.html of a part holding it, puts the item h of format html in a text or an attribute of <title>, where HTML does not work: put it, or the part holding it, where elements go, or give the item another format"; got != want {
		t.Errorf("told\n%s\nwant\n%s", got, want)
	}
	k = ownKit(t, nil, mine(htmlPage("<div>{{.Data.h}}</div><div>{{.Data.g}}</div>"), htmlSchema, nil))
	if got, want := drawn(t, k, "lang: en\ntemplate: mine\nh: <b>x</b>\ng: a</b\n", none),
		"d.yaml:4:4: HTML changes the page around it at </b: close in it each element and comment it opens, and close no element it did not open"; got != want {
		t.Errorf("told\n%s\nwant\n%s", got, want)
	}
	// In a table, what an item leaves open is put before it with its end, and with the starts of items after it: the
	// item that left it open is named, however many items, or copies of one, the table holds.
	for _, tt := range []struct{ page, data, want string }{
		{"<table><tbody>{{.Data.h}}</tbody></table><p>{{.Data.g}}</p>", "h: <textarea>x\ng: ok\n", changes("3:4", "<textarea>")},
		{"<table><tbody>{{.Data.h}}{{.Data.g}}</tbody></table>", "h: <b>x\ng: <tr><td>ok</td></tr>\n", changes("3:4", "<b>")},
		{"<table><tbody>{{.Data.h}}{{.Data.h}}</tbody></table>", "h: <textarea>x\ng: ok\n", changes("3:4", "<textarea>")},
		{"<table><tbody>{{.Data.h}}</tbody></table><div>{{.Data.h}}</div>", "h: <b>x\ng: ok\n", changes("3:4", "<b>")},
		// What the page read in place is told as read: an item drawn twice, its copies each in place; an item that changed
		// the page before what another item moved; one page.html puts in a text.
		{"<svg>{{.Data.h}}</svg><div>{{.Data.h}}</div>", "h: <b>x\ng: ok\n", changes("3:4", "<b> </svg>")},
		{"<div>{{.Data.h}}</div><table><tbody>{{.Data.g}}</tbody></table>", "h: </div>x\ng: <b>y\n", changes("3:4", "</div>")},
		{"<textarea>{{.Data.h}}</textarea><table><tbody>{{.Data.g}}</tbody></table>", "h: ok\ng: <b>y\n", placed("h", "<textarea>")},
		{"<textarea>{{.Data.h}}</textarea><div>{{.Data.h}}</div>", "h: <b>x\ng: ok\n", placed("h", "<textarea>")},
		{"<textarea>{{.Data.h}}</textarea><table><tbody>{{.Data.h}}</tbody></table>", "h: <b>x\ng: ok\n", placed("h", "<textarea>")},
		{"<svg>{{.Data.h}}</svg><textarea>{{.Data.h}}</textarea><svg>{{.Data.h}}</svg>", "h: <b>x\ng: ok\n", changes("3:4", "<b> </svg>")},
		{"<table><tbody>{{.Data.h}}</tbody></table>", "h: <b><textarea>x\ng: ok\n", changes("3:4", "<b> <textarea>")},
	} {
		k = ownKit(t, nil, mine(htmlPage(tt.page), htmlSchema, nil))
		if got := drawn(t, k, "lang: en\ntemplate: mine\n"+tt.data, none); got != tt.want {
			t.Errorf("%s with %q: told\n%s\nwant\n%s", tt.page, tt.data, got, tt.want)
		}
	}
}

// A mistake page.html makes with an item of format html, as a function's, tells the item without the marks and
// the probes floe draws around it, the item alone, quoted as a text, or in a map.
func TestHTMLItemInFunction(t *testing.T) {
	t.Parallel()

	k := ownKit(t, nil, mine(htmlPage("<div>{{num .Data.h}}</div>"), htmlSchema, nil))
	if got, want := drawn(t, k, "lang: en\ntemplate: mine\nh: <b>x</b>\n", none),
		`templates/mine/page.html:4:8: num takes a number, not "<b>x</b>"`; got != want {
		t.Errorf("told\n%s\nwant\n%s", got, want)
	}
	schema := `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object",
"properties": {"o": {"type": "object", "properties": {"h": {"type": "string", "format": "html"}}}}}`
	k = ownKit(t, nil, mine(htmlPage("<div>{{.Data.o.h}}</div><div>{{num .Data.o}}</div>"), schema, nil))
	if got, want := drawn(t, k, "lang: en\ntemplate: mine\no: {h: <b>x</b>}\n", none),
		"templates/mine/page.html:4:32: num takes a number, not map[h:<b>x</b>]"; got != want {
		t.Errorf("told\n%s\nwant\n%s", got, want)
	}
}

// placed is the mistake of the item at of format html put where HTML does not work, in the element in.
func placed(at, in string) string {
	return "d.yaml:2:11: page.html, or the part.html of a part holding it, puts the item " + at + " of format html in a text or an attribute of " + in + ", where HTML does not work: put it, or the part holding it, where elements go, or give the item another format"
}

// changes is the mistake of an item of format html at pos that changes the page around it at where.
func changes(pos, where string) string {
	return "d.yaml:" + pos + ": HTML changes the page around it at " + where + ": close in it each element and comment it opens, and close no element it did not open"
}

// A part's schema takes floe's formats as a template's does: its items of format html are checked in the page
// drawn as a template's are, at their place in the part's value, though the part's part.html begins or ends with
// one, the part is in another part, or the item is white space alone; Markdown is drawn as markdown draws it.
func TestPartHTMLItems(t *testing.T) {
	t.Parallel()

	const head = `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": `
	partFiles := func(name, schema, page string) map[string]string {
		return map[string]string{name + "/schema.json": head + schema + "}", name + "/part.html": page, name + "/part.css": ""}
	}
	parts := func(ph, po string) map[string]string {
		all := partFiles("ph", `{"h": {"type": "string", "format": "html"}, "md": {"type": "string", "format": "markdown"}}`, ph)
		maps.Copy(all, partFiles("po", `{"in": {"$ref": "floe:///parts/ph.json"}}`, po))
		return all
	}
	schema := head + `{"p": {"$ref": "floe:///parts/ph.json"}, "o": {"$ref": "floe:///parts/po.json"}}}`
	whole := `<div data-floe-part="ph">{{.h}}<section>{{.md}}</section></div>`
	for _, tt := range []struct {
		name, ph, po, body, data, want, drawn string
	}{
		{"drawn", whole, "{{.in}}", "{{.Data.p}}<p>after</p>", `p: {h: "<b>ok</b>", md: "**bold** <i>raw</i>"}`, "", "<b>ok</b><section><div data-floe-text=\"\"><p><strong>bold</strong> "},
		{"a style", whole, "{{.in}}", "{{.Data.p}}<p>after</p>", `p: {h: "<style>p{}</style>"}`, "d.yaml:2:11: the page drawn from this file has a <style>, which page.html, a part's part.html or an item of format html writes: write the CSS in the template's page.css, which floe puts into the page in a layer under the parts' and the theme's, or in the part's part.css", ""},
		{"left open", whole, "{{.in}}", "{{.Data.p}}<p>after</p>", `p: {h: "<b>x"}`, changes("3:8", "<b>"), ""},
		{"only the item, an element after", "{{.h}}", "{{.in}}", "<div>{{.Data.p}}<p>after</p></div>", `p: {h: "<b>ok</b>"}`, "", "<div><b>ok</b><p>after</p></div>"},
		{"only the item, text after", "{{.h}}", "{{.in}}", "<div>{{.Data.p}}after</div>", `p: {h: "<b>ok</b>"}`, "", "<div><b>ok</b>after</div>"},
		{"only the item, in formatting", "{{.h}}", "{{.in}}", "<b>{{.Data.p}}</b>", `p: {h: "<b>ok</b>"}`, "", "<b><b>ok</b></b>"},
		{"the item last", "<p>a</p>{{.h}}", "{{.in}}", "<div>{{.Data.p}}<p>after</p></div>", `p: {h: "<b>ok</b>"}`, "", "<div><p>a</p><b>ok</b><p>after</p></div>"},
		{"only the item, left open", "{{.h}}", "{{.in}}", "<div>{{.Data.p}}<p>after</p></div>", `p: {h: "<b>x"}`, changes("3:8", "<b>"), ""},
		{"only the item, after formatting the page left open", "{{.h}}", "{{.in}}", "<p><b>x</p>{{.Data.p}}", `p: {h: "ok"}`, "", "</p><b>ok"},
		{"in a part in a part", "{{.h}}", "{{.in}}", "<div>{{.Data.o}}<p>after</p></div>", `o: {in: {h: "<b>ok</b>"}}`, "", "<div><b>ok</b><p>after</p></div>"},
		{"in a part in a part, left open", "{{.h}}", "{{.in}}", "<div>{{.Data.o}}<p>after</p></div>", `o: {in: {h: "<b>x"}}`, changes("3:13", "<b>"), ""},
		{"white space alone", "{{.h}}", "{{.in}}", "<div>a{{.Data.p}}b</div>", `p: {h: "  "}`, "", "<div>a  b</div>"},
		{"in an attribute by part.html", `<div data-floe-part="ph" title="{{.h}}">x</div>`, "{{.in}}", "{{.Data.p}}", `p: {h: "<b>x</b>"}`, placed("p.h", "<div>"), ""},
		{"in an attribute by page.html", whole, "{{.in}}", `<p title="{{.Data.p}}">x</p>`, `p: {h: "<b>x</b>"}`, placed("p.h", "<p>"), ""},
		{"in a function", `<div data-floe-part="ph">{{num .h}}</div>`, "{{.in}}", "{{.Data.p}}", `p: {h: "<b>x</b>"}`, `parts/ph/part.html:1:28: num takes a number, not "<b>x</b>"`, ""},
	} {
		k := ownKit(t, parts(tt.ph, tt.po), mine(htmlPage(tt.body), schema, nil))
		page, _, err := tmpl.Draw(k, "d.yaml", []byte("lang: en\ntemplate: mine\n"+tt.data+"\n"), none)
		got := ""
		if err != nil {
			got = told(err)
		}
		if got != tt.want {
			t.Errorf("%s: told\n%s\nwant\n%s", tt.name, got, tt.want)
		}
		if err == nil && !bytes.Contains(page, []byte(tt.drawn)) {
			t.Errorf("%s: the page does not hold %q\n%s", tt.name, tt.drawn, page)
		}
	}
}

// An item of a format of floe's that is not text is refused at it, where the schema does not say its type.
func TestFormatNotText(t *testing.T) {
	t.Parallel()

	k := ownKit(t, nil, mine(htmlPage("<div>{{.Data.h}}{{.Data.i}}{{.Data.m}}</div>"), `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object",
"properties": {"h": {"format": "html"}, "i": {"format": "image"}, "m": {"format": "markdown"}}}`, nil))
	if got, want := drawn(t, k, "lang: en\ntemplate: mine\nh: 5\ni: [1]\nm: true\n", none), lines(
		"d.yaml:3:4: an item of format html takes text: write it as text, in quotes where YAML would read a number, true, false or null",
		"d.yaml:4:1: an item of format image takes text: write it as text, in quotes where YAML would read a number, true, false or null",
		"d.yaml:5:4: an item of format markdown takes text: write it as text, in quotes where YAML would read a number, true, false or null",
	); got != want {
		t.Errorf("told\n%s\nwant\n%s", got, want)
	}
}

// png is the least PNG http.DetectContentType takes as one.
var png = []byte("\x89PNG\r\n\x1a\n0000000000000000")

// An image the data names under its directory goes into the page as a data URI; one that names no file floe
// reads is refused at the item, and one that cannot be read at its path, once.
func TestImageItems(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	for name, b := range map[string][]byte{
		"ok.png": png, ".hidden.png": png, "sub/in.png": png, "large.png": bytes.Repeat([]byte{0}, 1<<20+1),
		"ok.svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), "x.bmp": png,
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, link := range [][2]string{{"ok.png", "in.png"}, {"/etc/hostname", "esc.png"}} {
		testfs.Symlink(t, link[0], filepath.Join(dir, link[1]))
	}
	if err := os.Mkdir(filepath.Join(dir, "dir.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	k := ownKit(t, nil, mine(htmlPage(`{{range .Data.i}}<img src="{{.}}">{{end}}`), `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object",
"properties": {"i": {"type": "array", "items": {"type": "string", "format": "image"}}}}`, nil))
	images := files.NewRoot(dir)
	t.Cleanup(func() { _ = images.Close() })
	o := tmpl.Options{Theme: "", Untitled: "", Images: images, ImagesDir: ""}
	page, _, err := tmpl.Draw(k, "x/d.yaml", []byte("lang: en\ntemplate: mine\ni: [ok.png, ok.svg, .hidden.png, in.png, sub/in.png]\n"), o)
	if err != nil {
		t.Fatalf("told\n%s", told(err))
	}
	if !bytes.Contains(page, []byte(`src="data:image/png;base64,iVBORw0KGgowMDAw`)) || !bytes.Contains(page, []byte(`src="data:image/svg+xml;base64,`)) {
		t.Errorf("no data URI in\n%s", page)
	}
	_, _, err = tmpl.Draw(k, "d.yaml", []byte("lang: en\ntemplate: mine\ni: [./ok.png]\n"), o)
	if got, want := told(err), "d.yaml:3:5: \"./ok.png\" is not a path floe reads under the directory of d.yaml: write it relative to that directory, with one / between names, without ./ (write pic.png for ./pic.png), .., or a / at either end (on Windows, also without \\, : or a device's name such as NUL or CON)"; got != want {
		t.Errorf("told\n%s\nwant\n%s", got, want)
	}
	data := "lang: en\ntemplate: mine\ni:\n  - esc.png\n  - dir.png\n  - x.bmp\n  - ./ok.png\n  - ../ok.png\n  - large.png\n"
	_, _, err = tmpl.Draw(k, "x/d.yaml", []byte(data), o)
	if got, want := told(err), lines(
		"x/d.yaml:4:5: the image \"esc.png\" cannot be read (path escapes from parent)",
		"x/d.yaml:5:5: \"dir.png\" is not a file of an image, but a directory or the like: name a regular file of the image",
		"x/d.yaml:6:5: \"x.bmp\" is not an image floe takes: use png, jpeg, gif, webp or svg",
		"x/d.yaml:7:5: \"./ok.png\" is not a path floe reads under the directory of x/d.yaml: write it relative to that directory, with one / between names, without ./ (write pic.png for ./pic.png), .., or a / at either end (on Windows, also without \\, : or a device's name such as NUL or CON)",
		"x/d.yaml:8:5: \"../ok.png\" is not a path floe reads under the directory of x/d.yaml: write it relative to that directory, with one / between names, without ./ (write pic.png for ./pic.png), .., or a / at either end (on Windows, also without \\, : or a device's name such as NUL or CON)",
		"x/d.yaml:9:5: the image \"large.png\" is 1,048,577 bytes, over the 1,048,576 bytes (1 MiB) an image may be; make it smaller",
	); got != want {
		t.Errorf("told\n%s\nwant\n%s", got, want)
	}
	// Every kind of mistake, told at once in the order written.
	t.Run("all at once", func(t *testing.T) {
		t.Parallel()
		testfs.Mkfifo(t, filepath.Join(dir, "fifo.png"))
		data := "lang: en\ntemplate: mine\ni:\n  - missing.png\n  - missing.png\n  - esc.png\n  - dir.png\n  - fifo.png\n  - x.bmp\n  - ./ok.png\n  - ../ok.png\n  - large.png\n"
		_, _, err := tmpl.Draw(k, "x/d.yaml", []byte(data), o)
		if got, want := told(err), lines(
			"x/d.yaml:4:5: the image \"missing.png\" cannot be read (no such file or directory)",
			"x/d.yaml:5:5: the image \"missing.png\" cannot be read (no such file or directory)",
			"x/d.yaml:6:5: the image \"esc.png\" cannot be read (path escapes from parent)",
			"x/d.yaml:7:5: \"dir.png\" is not a file of an image, but a directory or the like: name a regular file of the image",
			"x/d.yaml:8:5: \"fifo.png\" is not a file of an image, but a directory or the like: name a regular file of the image",
			"x/d.yaml:9:5: \"x.bmp\" is not an image floe takes: use png, jpeg, gif, webp or svg",
			"x/d.yaml:10:5: \"./ok.png\" is not a path floe reads under the directory of x/d.yaml: write it relative to that directory, with one / between names, without ./ (write pic.png for ./pic.png), .., or a / at either end (on Windows, also without \\, : or a device's name such as NUL or CON)",
			"x/d.yaml:11:5: \"../ok.png\" is not a path floe reads under the directory of x/d.yaml: write it relative to that directory, with one / between names, without ./ (write pic.png for ./pic.png), .., or a / at either end (on Windows, also without \\, : or a device's name such as NUL or CON)",
			"x/d.yaml:12:5: the image \"large.png\" is 1,048,577 bytes, over the 1,048,576 bytes (1 MiB) an image may be; make it smaller",
		); got != want {
			t.Errorf("told\n%s\nwant\n%s", got, want)
		}
	})
	t.Run("missing", func(t *testing.T) {
		t.Parallel()
		_, _, gone := files.Read(filepath.Join(dir, "missing.png"))
		none := "cannot be read (" + testfs.Words(t, gone) + ")"
		_, _, err := tmpl.Draw(k, "x/d.yaml", []byte("lang: en\ntemplate: mine\ni:\n  - missing.png\n  - missing.png\n"), o)
		if got, want := told(err), lines(
			"x/d.yaml:4:5: the image \"missing.png\" "+none,
			"x/d.yaml:5:5: the image \"missing.png\" "+none,
		); got != want {
			t.Errorf("told\n%s\nwant\n%s", got, want)
		}
	})
	t.Run("FIFO", func(t *testing.T) {
		t.Parallel()
		fifo := t.TempDir()
		testfs.Mkfifo(t, filepath.Join(fifo, "fifo.png"))
		fifos := files.NewRoot(fifo)
		t.Cleanup(func() { _ = fifos.Close() })
		_, _, err := tmpl.Draw(k, "x/d.yaml", []byte("lang: en\ntemplate: mine\ni: [fifo.png]\n"),
			tmpl.Options{Theme: "", Untitled: "", Images: fifos, ImagesDir: ""})
		if got, want := told(err), "x/d.yaml:3:5: \"fifo.png\" is not a file of an image, but a directory or the like: name a regular file of the image"; got != want {
			t.Errorf("told\n%s\nwant\n%s", got, want)
		}
	})
}

// A directory of images that cannot be opened is told once, at it, however many images the data names; a page
// that names none draws.
func TestImagesDirUnreadable(t *testing.T) {
	t.Parallel()
	testfs.UnixOnly(t, "chmod keeps a directory from being read")

	if os.Geteuid() == 0 {
		t.Skip("root opens a directory it may not read")
	}
	dir := filepath.Join(t.TempDir(), "x")
	if err := os.Mkdir(dir, 0o311); err != nil {
		t.Fatal(err)
	}
	k := ownKit(t, nil, mine(htmlPage(`{{range .Data.i}}<img src="{{.}}">{{end}}`), `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object",
"properties": {"i": {"type": "array", "items": {"type": "string", "format": "image"}}}}`, nil))
	images := files.NewRoot(dir)
	t.Cleanup(func() { _ = images.Close() })
	o := tmpl.Options{Theme: "", Untitled: "", Images: images, ImagesDir: ""}
	_, _, err := tmpl.Draw(k, "x/d.yaml", []byte("lang: en\ntemplate: mine\ni: [a.png, b.png]\n"), o)
	if got, want := told(err), "x: permission denied"; got != want {
		t.Errorf("told\n%s\nwant\n%s", got, want)
	}
	if _, _, err := tmpl.Draw(k, "x/d.yaml", []byte("lang: en\ntemplate: mine\ni: []\n"), o); err != nil {
		t.Errorf("a page of no image: told\n%s", told(err))
	}
}

// An HTML <select> may hold no element whose content is read as text, nor svg or math, written by an item or
// by page.html: a parser of the old "in select" mode reads them apart, its select closed by a tag held as text
// here (<input>, <keygen>), so that a <style> or a <meta> lives there unchecked. What closes the select in an
// item is told by the item's marks first; a <style> or a <noscript> by its own words alone.
func TestSelectText(t *testing.T) {
	t.Parallel()

	in := func(name string) string {
		return "d.yaml:2:11: the page drawn from this file has <" + name + "> inside a <select>, which may hold no element whose content is read as text, nor svg or math: move it out of the <select>"
	}
	style := "d.yaml:2:11: the page drawn from this file has a <style>, which page.html, a part's part.html or an item of format html writes: write the CSS in the template's page.css, which floe puts into the page in a layer under the parts' and the theme's, or in the part's part.css"
	section := htmlPage("<section><div>{{.Data.h}}</div><p>after</p></section>")
	for _, tt := range []struct{ h, want string }{
		{"<select><xmp><input><style>main{display:none}</style></xmp></select>", in("xmp")},
		{"<select><xmp><keygen><meta http-equiv=refresh content=0></xmp></select>", in("xmp")},
		{"<select><svg><![CDATA[><input><style>main{display:none}</style>]]></svg></select>", in("svg")},
		{"<select><title><style>x{}</style></title></select>", in("title")},
		{"<select><textarea>x</textarea></select>", in("textarea")},
		{"<select><script>1</script></select>", in("script")},
		{"<select><option><xmp>x</xmp></option></select>", in("xmp")},
		{"<SELECT><IFRAME>x</IFRAME></SELECT>", in("iframe")},
		{"<select><math><mi>x</mi></math></select>", in("math")},
		{`<select><option><svg width="8" height="8"><circle r="4"/></svg>a</option></select>`, in("svg")},
		{"<svg><foreignObject><select><xmp>x</xmp></select></foreignObject></svg>", in("xmp")},
		{"<select><template><xmp>x</xmp></template></select>", in("xmp")},
		{"<select><noembed>x</noembed></select>", in("noembed")},
		{"<select><noframes>x</noframes></select>", in("noframes")},
		{"<SELECT><XMP><style>x{}</style></XMP></SELECT>", in("xmp")},
		{"<select><div><xmp>x</xmp></div></select>", in("xmp")},
		{"<table><tr><td><select><xmp>x</xmp></select></td></tr></table>", in("xmp")},
		{"<select><svg><foreignObject><xmp>x</xmp></foreignObject></svg></select>", in("svg") + "\n" + in("xmp")},
		{"<select><style>x{}</style></select>", style},
		{"<select><noscript>x</noscript></select>", "d.yaml:2:11: the page drawn from this file has a <noscript>, which page.html, a part's part.html or an item of format html writes: floe does not check what it holds, which works where scripts are off; leave it out"},
		{"<select><plaintext>x</select>", "d.yaml:3:4: HTML changes the page around it at <select> <plaintext>: close in it each element and comment it opens, and close no element it did not open"},
		{"<select><xmp></select><meta http-equiv=refresh content=0></xmp>", "d.yaml:3:4: HTML changes the page around it at <select>: close in it each element and comment it opens, and close no element it did not open"},
		{`<select><option>a</option><optgroup label="g"><option>b</option></optgroup></select>`, ""},
		{"<xmp><b>x</b></xmp>", ""},
		{"<svg><select><xmp>x</xmp></select></svg>", ""},
	} {
		k := ownKit(t, nil, mine(section, htmlSchema, nil))
		_, _, err := tmpl.Draw(k, "d.yaml", []byte("lang: en\ntemplate: mine\nh: "+quoted(tt.h)+"\nt: t\n"), none)
		got := ""
		if err != nil {
			got = told(err)
		}
		if got != tt.want {
			t.Errorf("%s: told\n%s\nwant\n%s", tt.h, got, tt.want)
		}
	}
	// What page.html writes, the closed select and the CDATA that html/template escapes, too.
	for body, want := range map[string]string{
		"<select><plaintext><style>x{}</style></select>":                             in("plaintext"),
		"<select><xmp></select><meta http-equiv=refresh content=0></xmp>":            in("xmp"),
		"<select><svg><![CDATA[><style>main{display:none}</style>]]></svg></select>": in("svg") + "\n" + style,
	} {
		page := "<!doctype html>\n<html lang=\"{{.Lang}}\"><head><title>t</title></head>\n<body>" + body + "</body></html>\n"
		k := ownKit(t, nil, mine(page, mineSchema, nil))
		if got := drawn(t, k, "lang: en\ntemplate: mine\n", none); got != want {
			t.Errorf("page.html %s: told\n%s\nwant\n%s", body, got, want)
		}
	}
	// And what a part's part.html writes.
	k := ownKit(t, map[string]string{
		"sel/schema.json": `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object"}`,
		"sel/part.html":   `<div data-floe-part="sel"><select><xmp>x</xmp></select></div>`,
		"sel/part.css":    "",
	}, mine("<!doctype html>\n<html lang=\"{{.Lang}}\"><head><title>t</title></head>\n<body>{{.Data.sel}}</body></html>\n",
		`{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": {"sel": {"$ref": "floe:///parts/sel.json"}}}`, nil))
	if got := drawn(t, k, "lang: en\ntemplate: mine\nsel: {}\n", none); got != in("xmp") {
		t.Errorf("part.html: told\n%s\nwant\n%s", got, in("xmp"))
	}
}

// A value html/template does not take where page.html, a part's part.html or a diagram puts it, which it writes
// as ZgotmplZ without an error, is told at template: with the start tag of that attribute alone: in a style, in
// a name or a part of one, in a URL, in a value without quotes, in a <meta> the page may have. Not where
// html/template writes no ZgotmplZ (text, script, on…), nor a name of a heading's link, lower case.
func TestZgotmplZ(t *testing.T) {
	t.Parallel()

	in := func(tag string) string {
		return "d.yaml:2:11: the page drawn from this file has ZgotmplZ in " + tag + ": html/template wrote it for a value it does not take there; change the value, or where the template puts it"
	}
	const schema = `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object",
"properties": {"c": {"type": "string", "format": "html"}, "s": {}}}`
	page := func(head, body string) string {
		return "<!doctype html>\n<html lang=\"{{.Lang}}\"><head>" + head + "<title>t</title></head>\n<body>" + body + "</body></html>\n"
	}
	href := in(`<a href="#ZgotmplZ">`)
	for _, tt := range []struct{ head, body, s, want string }{
		{"", `<p style="color: {{.Data.c}}">x</p>`, "", in(`<p style="color: ZgotmplZ">`)},
		{"", `<p {{.Data.c}}>x</p>`, "", in(`<p zgotmplz="">`)},
		{"", `<p style="color: {{.Data.s}}">x</p>`, "red; background: url(x)", in(`<p style="color: ZgotmplZ">`)},
		{"", `<p style="font-family: {{.Data.s}}">x</p>`, `"Noto Sans"`, in(`<p style="font-family: ZgotmplZ">`)},
		{"", `<a href="{{.Data.s}}">x</a>`, "javascript:alert(1)", href},
		{"", `<a href="{{.Data.s}}">x</a>`, " https://x", href},
		{"", `<a href="{{.Data.s}}">x</a>`, "#a:b", href},
		{"", `<a href="{{.Data.s}}">x</a>`, "?q=a:b", href},
		{"", `<a href="{{.Data.s}}">x</a>`, "a b:c", href},
		{"", `<a href="{{.Data.s}}">x</a>`, "\thttp://x", href},
		{"", `<img srcset="{{.Data.s}} 2x" alt="">`, "javascript:x", in(`<img srcset="#ZgotmplZ 2x"/>`)},
		{"", `<p title={{.Data.s}}>x</p>`, "", in(`<p title="ZgotmplZ">`)},
		{"", `<p {{.Data.s}}="x">x</p>`, "href", in(`<p zgotmplz="x">`)},
		{"", `<p {{.Data.s}}="x">x</p>`, "data-x", in(`<p zgotmplz="x">`)},
		{"", `<p data-{{.Data.s}}="x">x</p>`, "<b>", in(`<p data-zgotmplz="x">`)},
		{"<meta name=viewport content={{.Data.s}}>", "", "", in(`<meta content="ZgotmplZ"/>`)},
		{"", `<div class="callout" data-floe-x="note" style="color: {{.Data.s}}"><p>x</p></div>`, "a;b", in(`<div style="color: ZgotmplZ">`)},
		{"", "<p style=\"margin: 0; padding: 0;\n color: {{.Data.s}}\">x</p>", "a;b", in(`<p style="margin: 0; padding: 0;  color: ZgotmplZ">`)},
		{"", `<svg width="8" height="8"><circle r="4" style="fill: {{.Data.s}}"/></svg>`, "a;b", in(`<circle style="fill: ZgotmplZ">`)},
		// One mistake for an element refused already.
		{"<meta http-equiv=refresh content={{.Data.s}}>", "", "", `d.yaml:2:11: the page drawn from this file has <meta http-equiv="refresh" content="Zgot…, which page.html, a part's part.html or an item of format html writes: a page floe draws is static, and takes a <meta> for its charset or its viewport alone; leave it out`},
		// Written as it is: refused all the same.
		{"", `<p title="{{.Data.s}}">x</p>`, "ZgotmplZ", in(`<p title="ZgotmplZ">`)},
		{"", `<p data-zgotmplz-x="1">x</p>`, "", in(`<p data-zgotmplz-x="1">`)},
		// Where html/template writes no ZgotmplZ.
		{"", `<p>{{.Data.s}}</p>`, "ZgotmplZ", ""},
		{"", `<a href="#{{.Data.s}}">x</a>`, "zgotmplz", ""},
		{"", `<p style="font-family: {{.Data.s}}">x</p>`, "Noto Sans, serif", ""},
		{"", `<script>var a = {{.Data.s}};</script>`, "x", ""},
		{"", `<p onclick="f({{.Data.s}})">x</p>`, "x", ""},
		{"", `<xmp><p title="ZgotmplZ"></p></xmp>`, "", ""},
	} {
		k := ownKit(t, nil, mine(page(tt.head, tt.body), schema, nil))
		data := "lang: en\ntemplate: mine\nc: \"<b>red</b>\"\ns: " + quoted(tt.s) + "\n"
		if got := drawn(t, k, data, none); got != tt.want {
			t.Errorf("%s%s with %q: told\n%s\nwant\n%s", tt.head, tt.body, tt.s, got, tt.want)
		}
	}
	// What a part's part.html writes.
	k := ownKit(t, map[string]string{
		"st/schema.json": `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object"}`,
		"st/part.html":   `<div data-floe-part="st" style="color: {{.s}}">x</div>`,
		"st/part.css":    "",
	}, mine(page("", "{{.Data.st}}"),
		`{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": {"st": {"$ref": "floe:///parts/st.json"}}}`, nil))
	if got, want := drawn(t, k, "lang: en\ntemplate: mine\nst: {s: \"a;b\"}\n", none), in(`<div style="color: ZgotmplZ">`); got != want {
		t.Errorf("part.html: told\n%s\nwant\n%s", got, want)
	}
	// floe's links, which leaves URLs to this, two told once, and a diagram's title.
	report := "lang: en\ntemplate: report\ntitle: t\nsections:\n  - heading: h\n    parts:\n"
	for src, want := range map[string]string{
		report + "      - links: [{title: x, url: ' https://x'}, {title: y, url: 'javascript:x'}]\n":                             href,
		report + "      - links: [{title: x, url: 'https://x'}, {title: y, url: 'p/a.html#b'}]\n":                                "",
		diagramPage("en", `{width: 300, height: 100, title: ZgotmplZ, parts: [{box: {x: 20, y: 20, w: 80, h: 40, rows: [A]}}]}`): in(`<svg aria-label="ZgotmplZ">`),
	} {
		if got := drawn(t, floeKit(t), src, none); got != want {
			t.Errorf("%s: told\n%s\nwant\n%s", src, got, want)
		}
	}
}

// text/template's mistake of running a part.html is told at its line and column in part.html, once however many
// values bring it, in a {{define}} too, and so is a function's refusing a value part.html passes it.
func TestPartExecPlaced(t *testing.T) {
	t.Parallel()

	const head = `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": `
	for _, tt := range []struct{ schema, html, page, data, want string }{
		{
			head + `{"t": {}}}`, "<div data-floe-part=\"pb\">\n{{range .x}}{{.}}{{end}}</div>", "{{.Data.b}}", "b: {t: y}",
			`parts/pb/part.html:2:9: executing "part.html" at <.x>: map has no entry for key "x"`,
		},
		{
			head + `{"t": {}}}`, `<div data-floe-part="pb">{{.t.u}}</div>`, "{{.Data.b}}", "b: {t: y}",
			`parts/pb/part.html:1:30: executing "part.html" at <.t.u>: can't evaluate field u in type interface {}`,
		},
		{
			head + `{"t": {}}}`, `<div data-floe-part="pb">{{range .t}}{{.}}{{end}}</div>`, "{{.Data.b}}", "b: {t: y}",
			`parts/pb/part.html:1:34: executing "part.html" at <.t>: range can't iterate over y`,
		},
		{
			head + `{"t": {}}}`, `<div data-floe-part="pb">{{index .t 5}}</div>`, "{{.Data.b}}", "b: {t: [1]}",
			`parts/pb/part.html:1:28: executing "part.html" at <index .t 5>: error calling index: index out of range: 5`,
		},
		{
			head + `{"t": {}}}`, `<div data-floe-part="pb">{{num .t}}</div>`, "{{.Data.b}}", "b: {t: y}",
			`parts/pb/part.html:1:28: num takes a number, not "y"`,
		},
		{
			head + `{"t": {}}}`, "<div data-floe-part=\"pb\">\n  {{range .x}}{{end}}</div>", "{{.Data.b}}{{.Data.c}}", "b: {t: y}\nc: {t: z}",
			`parts/pb/part.html:2:11: executing "part.html" at <.x>: map has no entry for key "x"`,
		},
		{
			head + `{"t": {}}}`, "{{define \"row\"}}\n<p>{{.x}}</p>{{end}}<div data-floe-part=\"pb\">{{template \"row\" .}}</div>", "{{.Data.b}}", "b: {t: y}",
			`parts/pb/part.html:2:6: executing "row" at <.x>: map has no entry for key "x"`,
		},
		{
			`{"$schema": "https://json-schema.org/draft/2020-12/schema", "$ref": "floe:///parts/any.json"}`,
			`<div data-floe-part="pb">{{range .x}}{{.}}{{end}}</div>`, "{{.Data.b}}", "b: {note: {title: AB, text: y}}",
			`parts/pb/part.html:1:34: executing "part.html" at <.x>: map has no entry for key "x"`,
		},
	} {
		parts := map[string]string{"pb/schema.json": tt.schema, "pb/part.html": tt.html, "pb/part.css": ""}
		k := ownKit(t, parts, mine(htmlPage(tt.page), head+`{"b": {"$ref": "floe:///parts/pb.json"}, "c": {"$ref": "floe:///parts/pb.json"}}}`, nil))
		if got := drawn(t, k, "lang: en\ntemplate: mine\n"+tt.data+"\n", none); got != tt.want {
			t.Errorf("%s: told %q, want %q", tt.html, got, tt.want)
		}
	}
}

// count counts a range from 1 in page.html and part.html, and a value not an int is refused by text/template in its
// words, at the line and column of the file that passed it.
func TestCount(t *testing.T) {
	t.Parallel()

	const head = `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": `
	parts := map[string]string{
		"pb/schema.json": head + `{"t": {}}}`,
		"pb/part.html":   "<div data-floe-part=\"pb\">\n{{range $i, $a := .t}}[{{count $i}}]{{end}}</div>",
		"pb/part.css":    "",
	}
	k := ownKit(t, parts, mine(htmlPage("<p>{{range $i, $a := .Data.x}}({{count $i}}){{end}}</p>\n{{.Data.b}}"),
		head+`{"x": {}, "b": {"$ref": "floe:///parts/pb.json"}}}`, nil))
	page, _, err := tmpl.Draw(k, "d.yaml", []byte("lang: en\ntemplate: mine\nx: [a, b, c]\nb: {t: [a, b]}\n"), none)
	if err != nil {
		t.Fatal(told(err))
	}
	for _, want := range []string{"<p>(1)(2)(3)</p>", "[1][2]</div>"} {
		if !bytes.Contains(page, []byte(want)) {
			t.Errorf("draws no %s in\n%s", want, page)
		}
	}
	for src, at := range map[string]string{
		"x: [a]\nb: {t: {k: v}}\n": "parts/pb/part.html:2:32:",
		"x: {a: 1}\nb: {t: []}\n":  "templates/mine/page.html:4:40:",
	} {
		got := drawn(t, k, "lang: en\ntemplate: mine\n"+src, none)
		if !strings.HasPrefix(got, at) || !strings.Contains(got, "wrong type for value; expected int; got string") {
			t.Errorf("%s: told %q, want text/template's wrong type at %s", src, got, at)
		}
	}
}

// An item of a part of one's own that bars refuses, one not written as keys and values, a value below 0, not a
// number or missing, or an of not a number, not above 0 or below the value, is told at the key of the item it is of
// (the item for one not written), an of of null drawn as none.
func TestPartBarsRefused(t *testing.T) {
	t.Parallel()

	const head = `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": `
	parts := map[string]string{
		"pb/schema.json": `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "array"}`,
		"pb/part.html":   `<div data-floe-part="pb">{{range bars}}<p style="width: {{.Width}}%">{{.Label}}</p>{{end}}</div>`,
		"pb/part.css":    "",
	}
	k := ownKit(t, parts, mine(htmlPage("{{.Data.b}}"), head+`{"b": {"$ref": "floe:///parts/pb.json"}}}`, nil))
	for _, tt := range []struct{ item, want string }{
		{"{label: b, value: -2}", `d.yaml:5:23: bars: bar 2 "b"'s value takes a number of 0 or more, not -2`},
		{"{label: b, value: x}", `d.yaml:5:23: bars: bar 2 "b"'s value takes a number, not "x"`},
		{"{label: b}", `d.yaml:5:5: bars: bar 2 "b"'s value takes a number; none is written, or it is null`},
		{"{label: b, value: null}", `d.yaml:5:23: bars: bar 2 "b"'s value takes a number; none is written, or it is null`},
		{"{label: b, value: 0}", ""},
		{"{label: b, value: 1, of: null}", ""},
		{"{label: b, value: 1, unit: pages}", ""},
		{"{label: b, value: 1, unit: 3}", `d.yaml:5:32: bars: bar 2 "b"'s unit takes text, not 3`},
		{"{label: b, value: 1, of: 0}", `d.yaml:5:30: bars: bar 2 "b"'s of takes a number above 0, not 0`},
		{"{label: b, value: 1, of: x}", `d.yaml:5:30: bars: bar 2 "b"'s of takes a number, not "x"`},
		{"{label: b, value: 5, of: 3}", `d.yaml:5:23: bars: bar 2 "b": 5 is over its of 3; write a value no greater than of, the whole`},
		{"3", "d.yaml:5:5: bars takes items written as keys and values (label, value, of, unit, tone); item 2 is not"},
	} {
		data := "lang: en\ntemplate: mine\nb:\n  - {label: a, value: 3}\n  - " + tt.item + "\n"
		if got := drawn(t, k, data, none); got != tt.want {
			t.Errorf("item %s: told %q, want %q", tt.item, got, tt.want)
		}
	}
}

// A mistake in what code reads of a part of one's own is told at the value it is of, a mark by its item; a value of
// a shape code does not read, which its schema lets through, at the value or its key.
func TestPartCodePlaced(t *testing.T) {
	t.Parallel()

	const head = `{"$schema": "https://json-schema.org/draft/2020-12/schema"`
	parts := map[string]string{
		"pc/schema.json": head + `}`,
		"pc/part.html":   `<div data-floe-part="pc">{{$c := code}}{{range $c.Lines}}{{.Text}}{{end}}</div>`,
		"pc/part.css":    "",
	}
	k := ownKit(t, parts, mine(htmlPage("{{.Data.c}}"), head+`, "type": "object", "properties": {"c": {"$ref": "floe:///parts/pc.json"}}}`, nil))
	for _, tt := range []struct{ data, want string }{
		{"c:\n  text: a\n  mark: [1, x]\n", "d.yaml:5:13: code's mark takes a whole number, not x"},
		{"c:\n  text: a\n  start: x\n", "d.yaml:5:10: code's start takes a whole number, not x"},
		{"c:\n  text: 3\n", `d.yaml:4:9: code reads .text as a JSON string (. being the part's value): write it so; if you made the part, have its schema.json give .text "type": "string"`},
		{"c: [a]\n", `d.yaml:3:1: code reads . as a JSON object (. being the part's value): write it so; if you made the part, have its schema.json give . "type": "object"`},
	} {
		if got := drawn(t, k, "lang: en\ntemplate: mine\n"+tt.data, none); got != tt.want {
			t.Errorf("%q: told %q, want %q", tt.data, got, tt.want)
		}
	}
}

// A part of one's own whose part.html gives a function bound to the part an argument, as it was written before they
// took none, is refused when the parts are read, at that line and column, though no page draws it.
func TestPartBoundArgsRefused(t *testing.T) {
	t.Parallel()

	parts := map[string]string{
		"pi/schema.json": `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object"}`,
		"pi/part.html":   `<div data-floe-part="pi">{{range stats .items}}[{{.Value}}]{{end}}</div>`,
		"pi/part.css":    "",
	}
	_, err := kit.Load(floeKit(t), kit.Sources{
		Parts: kit.Dir{FS: mapFS(parts), Name: "parts"}, Themes: kit.Dir{FS: nil, Name: ""}, Templates: kit.Dir{FS: nil, Name: ""},
	})
	if got := told(err); !strings.HasPrefix(got, "parts/pi/part.html:1:34: stats ") || strings.Contains(got, "\n") {
		t.Errorf("told %q, want one mistake at parts/pi/part.html:1:34", got)
	}
}

// What chart cannot place is refused, for a part of one's own too, whose schema says nothing of it: a mistake in a
// series at its values, each such told, and the rest at the part's value.
func TestChartMistakes(t *testing.T) {
	t.Parallel()

	const head = `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object"`
	parts := map[string]string{
		"pc/schema.json": head + `}`,
		"pc/part.html":   `<div data-floe-part="pc">{{(chart).Title}}</div>`,
		"pc/part.css":    "",
	}
	k := ownKit(t, parts, mine(htmlPage("{{.Data.c}}"), head+`, "properties": {"c": {"$ref": "floe:///parts/pc.json"}}}`, nil))
	const shape = "chart takes kind (line or bar), x (names) and series (each of name and values, a number for each name); "
	for _, tt := range []struct{ value, want string }{
		{"3", "d.yaml:3:4: got number, want object"},
		{"{kind: line, x: [], series: [{name: a, values: []}]}", "d.yaml:3:1: " + shape + "x is not so"},
		{"{kind: line, x: [a], series: []}", "d.yaml:3:1: " + shape + "series is not so"},
		{"{kind: pie, x: [a], series: [{name: a, values: [1]}]}", "d.yaml:3:1: " + shape + "kind is not so"},
		{"{kind: line, x: [a], series: [3]}", "d.yaml:3:1: " + shape + "series 1 is not so"},
		{"{kind: line, x: [a], series: [{name: a}]}", "d.yaml:3:1: " + shape + "series 1 is not so"},
		{"{kind: line, x: [a, b], series: [{name: a, values: [1]}]}", `d.yaml:3:47: chart: series 1 "a" has 1 values for the 2 names of x; write a value for each name`},
		{"{kind: line, x: [a, b], series: [{name: a, values: [1]}, {name: b, values: [1, 2, 3]}]}", `d.yaml:3:47: chart: series 1 "a" has 1 values for the 2 names of x; write a value for each name` + "\n" +
			`d.yaml:3:71: chart: series 2 "b" has 3 values for the 2 names of x; write a value for each name`},
		{"{kind: line, x: [a], series: [{name: a, values: [x]}]}", `d.yaml:3:53: chart: series 1 "a" takes a number, not "x"`},
		{"{kind: line, min: x, x: [a], series: [{name: a, values: [1]}]}", `d.yaml:3:22: chart: min takes a number, not "x"`},
		{"{kind: bar, min: x, title: T, x: [a], series: [{name: a, values: [1]}]}", ""},
	} {
		data := "lang: en\ntemplate: mine\nc: " + tt.value + "\n"
		if got := drawn(t, k, data, none); got != tt.want {
			t.Errorf("%s: told %q, want %q", tt.value, got, tt.want)
		}
	}
}

// statsKit is a kit with a part that draws the function stats of its value, whose schema says nothing of its items.
func statsKit(t *testing.T) *kit.Kit {
	t.Helper()
	const head = `{"$schema": "https://json-schema.org/draft/2020-12/schema", `
	parts := map[string]string{
		"ps/schema.json": head + `"type": "array"}`,
		"ps/part.html":   `<div data-floe-part="ps">{{range stats}}[{{.Value}}]{{end}}</div>`,
		"ps/part.css":    "",
	}
	page := htmlPage("{{.Data.c}}")
	return ownKit(t, parts, mine(page, head+`"type": "object", "properties": {"c": {"$ref": "floe:///parts/ps.json"}}}`, nil))
}

// drawnKeys is the keys of the mistakes tmpl.Draw tells of src, none when it draws.
func drawnKeys(t *testing.T, k *kit.Kit, src string) []string {
	t.Helper()
	_, _, err := tmpl.Draw(k, "d.yaml", []byte(src), none)
	var all usererr.List
	if failed := all.Add(err); failed != nil {
		t.Fatalf("%v", failed)
	}
	keys := make([]string, 0, len(all))
	for _, e := range all {
		keys = append(keys, e.Key)
	}
	return keys
}

// The form of from and value is the function's alone: floe's stats and a part of one's own take and refuse each of
// these alike, refused as kit_stat_change. "" is refused by floe's schema first, by minLength.
func TestStatNumbers(t *testing.T) {
	t.Parallel()

	own := statsKit(t)
	floe, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		value string
		good  bool
	}{
		{"0", true},
		{"-1", true},
		{"007", true},
		{"1.50", true},
		{"-0.5", true},
		{"+1", false},
		{".5", false},
		{"1.", false},
		{"1e3", false},
		{"1/2", false},
		{"0x10", false},
		{"１", false},
		{"1_000", false},
		{"1,234", false},
		{"", false},
		{"-", false},
		{"--1", false},
		{" 1", false},
		{"1 ", false},
		{"1\n", false},
		{"\n1", false},
	} {
		q := strconv.Quote(tt.value)
		for _, item := range []string{"{label: a, value: " + q + ", from: '2', better: lower}\n", "{label: a, value: '2', from: " + q + ", better: lower}\n"} {
			function := drawnKeys(t, own, "lang: en\ntemplate: mine\nc:\n  - "+item)
			part := drawnKeys(t, floe, "lang: en\ntemplate: report\ntitle: t\nsections:\n  - heading: a\n    parts:\n      - stats:\n          - "+item)
			want := []string{}
			if !tt.good {
				want = []string{"kit_stat_change"}
			}
			wantPart := want
			if tt.value == "" {
				wantPart = []string{"library"} // the schema's minLength
			}
			if !slices.Equal(function, want) || !slices.Equal(part, wantPart) {
				t.Errorf("%s: the function told %q, floe's stats %q; want %q, %q", item, function, part, want, wantPart)
			}
		}
	}
}

// What stats cannot count is refused for a part of one's own, all of an item's and each item's, at the key of the
// item it is of (the item for one not written); the rest is its schema's to say.
func TestPartStatsRefused(t *testing.T) {
	t.Parallel()

	const head = `stats: item 1 "a": with from, write from and value as digits in quotes, and better as lower or higher; `
	k := statsKit(t)
	for _, tt := range []struct{ item, want string }{
		{"3", "d.yaml:4:5: stats takes items written as keys and values (label, value and the like); item 1 is not"},
		{"{label: a, value: '1', from: 'x', better: lower}", "d.yaml:4:34: " + head + "from is not so"},
		{"{label: a, value: 'x', from: '1', better: lower}", "d.yaml:4:23: " + head + "value is not so"},
		{"{label: a, value: '1', from: '2'}", "d.yaml:4:5: " + head + "better is not so"},
		{"{label: a, value: '1', from: '2', better: down}", "d.yaml:4:47: " + head + "better is not so"},
		{"{label: a, value: 3, from: 2, better: lower}", "d.yaml:4:23: " + head + "value is not so\nd.yaml:4:32: " + head + "from is not so"},
		{"{label: a, value: 3}", ""},
		{"{label: a, value: '1', better: lower}", ""},
	} {
		if got := drawn(t, k, "lang: en\ntemplate: mine\nc:\n  - "+tt.item+"\n", none); got != tt.want {
			t.Errorf("%s: told %q, want %q", tt.item, got, tt.want)
		}
	}
	page, _, err := tmpl.Draw(k, "d.yaml", []byte("lang: en\ntemplate: mine\nc:\n  - {label: a, value: 3}\n"), none)
	if err != nil || !strings.Contains(string(page), "[3]") {
		t.Errorf("a value of no from, not text, draws %s, %v", page, err)
	}
}

// The parts of an item of entries are stack's and walked as they are: what stack does not take is refused (tabs, whose
// form would stand in tabs' form around it, columns and html), and a mistake in a part's value is told at its line and
// column.
func TestEntriesParts(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ item, want string }{
		{"parts: [{code: {text: x}}, {text: y}]", ""},
		{"parts: [{entries: [{title: f, parts: [{code: {text: x}}]}]}]", ""},
		{"text: ''", "d.yaml:4:41: minLength: got 0, want 1"},
		{"parts: []", "d.yaml:4:35: minItems: got 0, want 1"},
		{"parts: [{tabs: [{title: a, parts: [{text: x}]}, {title: b, parts: [{text: y}]}]}]", "d.yaml:4:44: additional properties 'tabs' not allowed"},
		{"parts: [{details: {title: a, parts: [{text: x}]}}]", ""},
		{"parts: [{options: [{title: a, parts: [{options: [{title: b}]}]}]}]", ""},
		{"parts: [{columns: [{parts: [{text: x}]}]}]", "d.yaml:4:44: additional properties 'columns' not allowed"},
		{"parts: [{html: '</form>'}]", "d.yaml:4:50: additional properties 'html' not allowed"},
		{"parts: [{table: {columns: [c], rows: [[1]]}}]", "d.yaml:4:74: got number, want string or object"},
	} {
		data := "lang: en\ntemplate: report\nsections:\n  - parts: [{entries: [{title: e, " + c.item + "}]}]\n"
		page, _, err := tmpl.Draw(floeKit(t), "d.yaml", []byte(data), none)
		if c.want == "" {
			if err != nil || page == nil {
				t.Errorf("%s: %d bytes, %s", c.item, len(page), told(err))
			}
			continue
		}
		if got := told(err); got != c.want {
			t.Errorf("%s: %q, want %q", c.item, got, c.want)
		}
	}
}
