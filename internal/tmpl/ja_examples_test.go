package tmpl_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"golang.org/x/net/html"

	"floe/internal/doc"
	"floe/internal/i18n"
	"floe/internal/kit"
	"floe/internal/tmpl"
)

// marked are the marks a page's shape is told by: the parts and looks drawn, and the boxes of Markdown, a text part's
// and a template's own.
var marked = []string{"data-floe-part", "data-floe-look", "data-floe-text", "data-floe-markdown"}

// marks returns the marks of page in the order they stand, each as name=value, and fails t when it cannot be read.
func marks(t *testing.T, page []byte) []string {
	t.Helper()
	root, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for n := range root.Descendants() {
		for _, a := range n.Attr {
			if slices.Contains(marked, a.Key) {
				out = append(out, a.Key+"="+a.Val)
			}
		}
	}
	return out
}

// firstApart tells where two lists of marks first differ, or "" for none.
func firstApart(en, ja []string) string {
	for i := range max(len(en), len(ja)) {
		at := func(l []string) string {
			if i < len(l) {
				return l[i]
			}
			return "(none)"
		}
		if at(en) != at(ja) {
			return fmt.Sprintf("mark %d: English %s, Japanese %s", i+1, at(en), at(ja))
		}
	}
	return ""
}

// shown is one of floe's templates or parts with its examples and the images they name.
type shown struct {
	name     string
	examples []kit.Example
	images   fs.FS
}

// floeShown returns every template of floe's, and every part a section takes that has an example (html is no part).
func floeShown(t *testing.T, k *kit.Kit) []shown {
	t.Helper()
	var out []shown
	_, _, _, templates := k.Names()
	for _, name := range templates {
		tpl, _, err := k.Template(name)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, shown{name: "templates/" + name, examples: tpl.Examples(), images: exampleImages(t, name)})
	}
	section, err := k.SectionParts()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range section {
		p, ok := k.Part(e.Name)
		if !ok {
			continue
		}
		images, err := p.Images()
		if err != nil {
			t.Fatal(err)
		}
		sent := fstest.MapFS{}
		for name, b := range images {
			sent[name] = &fstest.MapFile{Data: b}
		}
		out = append(out, shown{name: "parts/" + e.Name, examples: p.Examples(), images: sent})
	}
	return out
}

// Each of floe's templates and the parts with an example has a Japanese one of the same shape: drawn without a mistake
// or a warning, lang ja, the same template, the same keys at its top, and, drawn in one theme, the same parts, looks
// and boxes of Markdown in the same order. Its words, rows and keys of its own may differ.
func TestFloeJaExamples(t *testing.T) {
	t.Parallel()

	k := floeKit(t)
	for _, s := range floeShown(t, k) {
		if len(s.examples) != 2 || s.examples[0].Lang != i18n.English || s.examples[1].Lang != "ja" {
			t.Errorf("%s: examples in %v, want en and ja", s.name, langsOf(s.examples))
			continue
		}
		var pages [2][]byte
		var data [2]*doc.Data
		for i, x := range s.examples {
			page, warnings, err := tmpl.Draw(k, x.File, x.Source, tmpl.Options{
				Theme: "default", Default: "", Untitled: "", Images: s.images, ImagesDir: "", ImageAt: nil, Icons: nil,
				CutOff: false,
			})
			if err != nil || warnings != nil {
				t.Errorf("%s: %s\n%s", x.File, laid(warnings), told(err))
				continue
			}
			pages[i] = page
			if data[i], err = doc.Read(x.File, x.Source, ""); err != nil {
				t.Fatal(err)
			}
		}
		if pages[0] == nil || pages[1] == nil {
			continue
		}
		ja := s.examples[1].File
		if data[1].Lang != "ja" || data[1].Template != data[0].Template {
			t.Errorf("%s: lang %q, template %q; want ja and %q", ja, data[1].Lang, data[1].Template, data[0].Template)
		}
		if en, got := slices.Sorted(maps.Keys(data[0].Values)), slices.Sorted(maps.Keys(data[1].Values)); !slices.Equal(en, got) {
			t.Errorf("%s: keys at its top %v, English %v", ja, got, en)
		}
		if apart := firstApart(marks(t, pages[0]), marks(t, pages[1])); apart != "" {
			t.Errorf("%s: not the English one's shape at %s", ja, apart)
		}
	}
}

// langsOf names the languages of examples.
func langsOf(examples []kit.Example) string {
	out := make([]string, 0, len(examples))
	for _, x := range examples {
		out = append(out, string(x.Lang))
	}
	return strings.Join(out, ", ")
}
