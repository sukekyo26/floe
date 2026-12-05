package tmpl_test

import (
	"strings"
	"testing"

	"floe/internal/tmpl"
)

// An option recommended has its pill alone, no ground or ring of its own; one decided is ringed in good with its pill,
// the others quiet; an option both recommended and decided has both pills. pick is refused by the schema.
func TestOptionsMarks(t *testing.T) {
	t.Parallel()

	k := floeKit(t)
	page := func(options string) string {
		return drawPage(t, k, "template: report\nlang: en\ntitle: x\nsections:\n  - parts: [{options: "+options+"}]\n", none)
	}
	const (
		rec     = `<span data-floe-part="cell" data-floe-tone="accent">Recommended</span>`
		decided = `<span data-floe-part="cell" data-floe-tone="good">Decided</span>`
	)
	before := page("[{title: A, recommend: true}, {title: B}]")
	if !strings.Contains(before, `<div class="card option recommend" data-floe-look="panel"><div class="title">A `+rec) ||
		!strings.Contains(before, `<div class="card option" data-floe-look="panel"><div class="title">B</div>`) ||
		strings.Contains(before, "option other") || strings.Contains(before, decided) {
		t.Errorf("an option recommended is not marked by its pill alone:\n%s", before)
	}
	after := page("[{title: A, recommend: true}, {title: B, decided: true}, {title: C}]")
	for _, want := range []string{
		`<div class="card option other recommend" data-floe-look="panel"><div class="title">A ` + rec,
		`<div class="card option decided" data-floe-tone="good" data-floe-look="panel"><div class="title">B ` + decided,
		`<div class="card option other" data-floe-look="panel"><div class="title">C</div>`,
	} {
		if !strings.Contains(after, want) {
			t.Errorf("once decided, no %s:\n%s", want, after)
		}
	}
	both := page("[{title: A, recommend: true, decided: true}, {title: B}]")
	if !strings.Contains(both, `<div class="card option decided recommend" data-floe-tone="good" data-floe-look="panel"><div class="title">A `+decided+` `+rec) {
		t.Errorf("an option recommended and decided has not both pills, decided first:\n%s", both)
	}
	_, _, err := tmpl.Draw(k, "r.yaml", []byte("template: report\nlang: en\ntitle: x\nsections:\n  - parts: [{options: [{title: A, pick: Recommended}]}]\n"), none)
	if got := told(err); !strings.Contains(got, "additional properties 'pick' not allowed") {
		t.Errorf("pick: %s, want refused by the schema", got)
	}
}
