package tmpl_test

import (
	"regexp"
	"testing"
	"testing/fstest"

	"floe/internal/tmpl"
)

// Each part a section of floe's templates takes (html is no part) has an example that draws, with the images of its
// assets/ as sent, without a mistake or a warning, and places that part as an item of a list of parts (script and text
// draw no mark of their own to find in the page).
func TestFloePartExamples(t *testing.T) {
	t.Parallel()

	k := floeKit(t)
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
		page, warnings, err := tmpl.Draw(k, e.Name+"/example.yaml", englishExample(p), tmpl.Options{
			Theme: "", Default: "", Untitled: "", Images: sent, ImagesDir: "", ImageAt: nil, Icons: nil, CutOff: false,
		})
		switch {
		case err != nil || warnings != nil:
			t.Errorf("%s: %s\n%s", e.Name, laid(warnings), told(err))
		case len(page) == 0 || !regexp.MustCompile(`(?m)^ *- `+e.Name+`:`).Match(englishExample(p)):
			t.Errorf("%s: its example does not draw it", e.Name)
		}
	}
}
