package kit_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"floe/internal/kit"
)

// A name of a part or a look that part.html or page.html writes as it is drawn is refused at its tag's line and
// column when it is none (kit.NameMistakes), with the other mistakes reading finds; one the template builds, or that an
// action touches, is left to the page drawn. They are told with the other mistakes of the check, in order.
func TestWrittenNames(t *testing.T) {
	t.Parallel()

	const schema = `{"type": "object"}`
	pageHTML := func(body string) string {
		return `<!doctype html><html lang="{{.Lang}}"><head><title>{{.Title}}</title></head><body>` + body + "</body></html>"
	}
	for _, tt := range []struct {
		name, part, page string
		want             []string
	}{
		{"none", `<div data-floe-part="p"><span data-floe-look="panel note">{{.t}}</span></div>`, "", nil},
		{"no such part", "<div data-floe-part=\"p\">\n  <span data-floe-part=\"zzz\">x</span></div>", "", []string{
			"parts/p/part.html:2:3: data-floe-part names zzz, which there is none of; use ",
		}},
		{"no such look", `<div data-floe-part="p" data-floe-look="panel zzz">x</div>`, "", []string{
			"parts/p/part.html:1:1: data-floe-look names zzz, which there is none of; use ",
		}},
		{"empty, two names and a look", `<div data-floe-part="p"><i data-floe-part=""></i><b data-floe-part="note table"></b><u data-floe-part="panel"></u></div>`, "", []string{
			`parts/p/part.html:1:25: data-floe-part="" is not the name of one part: write data-floe-part="<name>", as written, and take the look of others with data-floe-look="<name> …"`,
			`parts/p/part.html:1:50: data-floe-part="note table" is not the name of one part: write data-floe-part="<name>", as written, and take the look of others with data-floe-look="<name> …"`,
			`parts/p/part.html:1:85: data-floe-part="panel" names a look, which has no box: take it with data-floe-look="panel"`,
		}},
		{"built by the template", `<div data-floe-part="p"><span data-floe-part="{{.k}}" data-floe-look="a {{.b}}">x</span>{{if .y}}<i data-floe-part="z{{.z}}"></i>{{end}}</div>`, "", nil},
		{"in a template defined and a condition", `{{define "x"}}<i data-floe-part='zz'></i>{{end}}<div data-floe-part="p">{{if .y}}<b data-floe-part="yy"></b>{{end}}</div>`, "", []string{
			"parts/p/part.html:1:15: data-floe-part names zz, which there is none of; use ",
			"parts/p/part.html:1:82: data-floe-part names yy, which there is none of; use ",
		}},
		{"page.html, with a part's other mistake", `<div data-floe-part="p">{{bars .}}<b data-floe-part="zzz"></b></div>`, pageHTML(`<p data-floe-part="nope">x</p>`), []string{
			"parts/p/part.html:1:27: bars takes no argument and reads the part's value: write {{bars}}",
			"parts/p/part.html:1:35: data-floe-part names zzz, which there is none of; use ",
			"templates/memo/page.html:1:83: data-floe-part names nope, which there is none of; use ",
		}},
	} {
		page := tt.page
		if page == "" {
			page = pageHTML("")
		}
		_, err := kit.Load(floe(t), kit.Sources{
			Parts: kit.Dir{FS: fstest.MapFS{
				"p/schema.json": {Data: []byte(schema)}, "p/part.html": {Data: []byte(tt.part)}, "p/part.css": {Data: []byte("")},
			}, Name: "parts"},
			Templates: kit.Dir{FS: fstest.MapFS{
				"memo/page.html": {Data: []byte(page)}, "memo/schema.json": {Data: []byte(schema)},
				"memo/example.yaml": {Data: []byte("template: memo\nlang: en\ntitle: m\n")},
			}, Name: "templates"},
		})
		var got []string
		if err != nil {
			for line := range strings.Lines(strings.TrimPrefix(told(err), "floe: ")) {
				line = strings.TrimSuffix(line, "\n")
				if head, _, ok := strings.Cut(line, "; use "); ok {
					line = head + "; use "
				}
				if !strings.HasPrefix(line, "no page is drawn") && !strings.HasPrefix(line, "floe: ") {
					got = append(got, line)
				}
			}
		}
		if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
			t.Errorf("%s: told\n%s\nwant\n%s", tt.name, strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
		}
	}
}
