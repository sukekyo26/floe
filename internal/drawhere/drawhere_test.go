package drawhere_test

import (
	"strings"
	"testing"

	"floe/internal/drawhere"
	"floe/internal/drawproc"
	"floe/internal/kit"
)

// A job that asks for the places of its page gets them, drawn on the page; one that does not gets neither, as the
// pages of links, samples and floe render.
func TestJobSpots(t *testing.T) {
	t.Parallel()

	k, err := kit.Floe()
	if err != nil {
		t.Fatal(err)
	}
	src := []byte("lang: en\ntemplate: report\ntitle: T\nsections:\n  - parts:\n      - text: x\n")
	for _, asked := range []bool{false, true} {
		r := drawhere.One(k, nil, drawproc.Job{
			File: "d.yaml", Source: src, Theme: "", Default: "", Untitled: "", CutOff: false, ImagesRoot: "",
			Sent: nil, ImagesDir: "", Spots: asked,
		})
		if r.Err != nil {
			t.Fatal(r.Err)
		}
		if placed := strings.Contains(string(r.Page), `data-floe-at="#/sections/0/parts/0/text"`); placed != asked ||
			(r.Spots != nil) != asked {
			t.Errorf("asked %v: placed on the page %v, places %v", asked, placed, r.Spots)
		}
	}
}
