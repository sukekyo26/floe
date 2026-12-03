package icons

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// zipOfList writes a zip of entries in their order, a path twice too, and returns it as a source.
func zipOfList(t *testing.T, entries [][2]string) Source {
	t.Helper()
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for _, e := range entries {
		w, err := zw.Create(e[0])
		if err == nil {
			_, err = w.Write([]byte(e[1]))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "simple-icons.zip")
	if err := os.WriteFile(file, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return Source{Name: "simple-icons.zip", At: file}
}

const siDir = "simple-icons-9.9.9/"

func logoSVG(title string) string {
	return `<svg role="img" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><title>` + title +
		`</title><path d="M0 0h24v24H0z"/></svg>`
}

// A logo takes the colour of the object of the data with its file name as slug, else of the one object without a slug
// with its SVG's title; a logo of no such object, or of one whose colour is no 6 hexadecimal digits or no string,
// has none, and the fetch counts it. An object of a slug no logo has colours none.
func TestBrandColours(t *testing.T) {
	t.Parallel()

	data := `[
		{"title": "Datadog", "hex": "632CA6", "source": "x"},
		{"title": "Datadog", "slug": "datadog_old", "hex": "999999"},
		{"title": "Spring", "hex": "6DB33F"},
		{"title": "Spring", "slug": "spring_creators", "hex": "000000"},
		{"title": "Red", "hex": "red"},
		{"title": "Num", "hex": 123},
		{"title": "Null", "hex": null},
		"not an object",
		{"title": "First", "hex": "AAAAAA"},
		{"title": "Second", "hex": "BBBBBB"},
		{"title": "A & B", "hex": "0000ff"}
	]`
	src := zipOfList(t, [][2]string{
		{siDir + "icons/datadog.svg", logoSVG("Datadog")},
		{siDir + "icons/spring.svg", logoSVG("Spring")},
		{siDir + "icons/spring_creators.svg", logoSVG("Spring")},
		{siDir + "icons/nodata.svg", logoSVG("No data")},
		{siDir + "icons/red.svg", logoSVG("Red")},
		{siDir + "icons/num.svg", logoSVG("Num")},
		{siDir + "icons/null.svg", logoSVG("Null")},
		{siDir + "icons/twice.svg", logoSVG("First")},
		{siDir + "icons/twice.svg", logoSVG("Second")},
		{siDir + "icons/amp.svg", logoSVG("A &amp; B")},
		{siDir + "data/simple-icons.json", data},
		{siDir + "data/simple-icons.json", `[]`},
	})
	root := t.TempDir()
	set := New(root, false, "")
	got, err := set.Fetch(context.Background(), "simple-icons", []Source{src}, false)
	if err != nil || got.Count != 9 || got.NoColour != 4 {
		t.Fatalf("Fetch = %+v, %v; want 9 icons, 4 without a colour", got, err)
	}
	for name, want := range map[string]string{
		"datadog": "632CA6", "spring": "6DB33F", "spring-creators": "000000", "twice": "AAAAAA", "amp": "0000ff",
		"nodata": "", "red": "", "num": "", "null": "",
	} {
		icon, lerr := set.Lookup("simple-icons/" + name)
		if lerr != nil || icon.Colour != want {
			t.Errorf("Lookup simple-icons/%s = %q, %v; want the colour %q", name, icon.Colour, lerr, want)
		}
	}
	// The colours are kept in the index, read again by another store.
	icon, err := New(root, false, "").Lookup("simple-icons/datadog")
	if err != nil || icon.Colour != "632CA6" || !strings.Contains(string(icon.SVG), "<title>Datadog</title>") {
		t.Errorf("Lookup of the index written = %q, %q, %v", icon.SVG, icon.Colour, err)
	}
	// A set without colours writes none in its index, as before.
	gcpRoot := t.TempDir()
	core, category := writeZipOf(t, "core.zip", gcpCoreZip), writeZipOf(t, "category.zip", gcpCategoryZip)
	if _, err := New(gcpRoot, false, "").Fetch(context.Background(), "gcp", []Source{core, category}, false); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(gcpRoot, "gcp", "index.json")); err != nil || bytes.Contains(b, []byte("colour")) {
		t.Errorf("gcp's index = %s, %v; want no colour", b, err)
	}
}

// A zip without the data, data that encoding/json/v2 cannot read as an array, or data too large, is refused, and
// nothing is written.
func TestBrandDataRefused(t *testing.T) {
	t.Parallel()

	svg := [2]string{siDir + "icons/datadog.svg", logoSVG("Datadog")}
	at := func(data string) Source {
		return zipOfList(t, [][2]string{svg, {siDir + "data/simple-icons.json", data}})
	}
	for _, c := range []struct {
		what string
		src  Source
		key  string
		args []any
	}{
		{"no data", zipOfList(t, [][2]string{svg}), "icons_data_missing", []any{"data/simple-icons.json", "15.0.0"}},
		{"a key twice", at(`[{"title": "Datadog", "hex": "632CA6", "hex": "000000"}]`), "icons_data_broken", []any{"data/simple-icons.json", simpleIcons.page}},
		{"no array", at(`{"title": "Datadog"}`), "icons_data_broken", nil},
		{"no JSON", at(`[{`), "icons_data_broken", nil},
		{"too large", at("[" + strings.Repeat(" ", int(maxData)) + "]"), "icons_data_too_large", []any{"data/simple-icons.json", maxData >> 20, simpleIcons.page}},
	} {
		root := t.TempDir()
		_, err := New(root, false, "").Fetch(context.Background(), "simple-icons", []Source{c.src}, false)
		wantMistake(t, c.what, err, c.key, c.args...)
		if entries, rerr := os.ReadDir(root); rerr != nil || len(entries) != 0 {
			t.Errorf("%s: a refused fetch left %v, %v", c.what, entries, rerr)
		}
	}
}

// An index's colour goes into a page's style: one that is not 6 hexadecimal digits is refused at the index, to fetch
// the set again.
func TestIndexColour(t *testing.T) {
	t.Parallel()

	for colour, ok := range map[string]bool{"632CA6": true, "632ca6": true, "red": false, "63;CA6": false, "#632CA6": false} {
		root := t.TempDir()
		dir := filepath.Join(root, "simple-icons")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		index := `{"version": "1", "icons": {"github": {"category": "", "colour": "` + colour + `"}}}`
		if err := os.WriteFile(filepath.Join(dir, "index.json"), []byte(index), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "github.svg"), []byte(logoSVG("GitHub")), 0o600); err != nil {
			t.Fatal(err)
		}
		icon, err := New(root, false, "").Lookup("simple-icons/github")
		if ok {
			if err != nil || icon.Colour != colour {
				t.Errorf("colour %q: Lookup = %q, %v", colour, icon.Colour, err)
			}
			continue
		}
		wantMistake(t, "colour "+colour, err, "icons_index_colour", colour, "simple-icons/github", simpleIcons.again())
	}
}

// A colour is tied only where one object and one logo meet: no logo takes the colour of an object that two objects
// share a slug or a title with, or that two logos share a title with, and none is tied by an empty title, its SVG's
// none or one encoding/xml cannot read. Each such logo is counted as without a colour; the logo e beside it is tied.
func TestBrandColoursTieOne(t *testing.T) {
	t.Parallel()

	untitled := `<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0h1v1H0z"/></svg>`
	for _, c := range []struct {
		what  string
		logos [][2]string
		data  string
	}{
		{"two objects of one title", [][2]string{{"a", logoSVG("A")}}, `{"title": "A", "hex": "111111"}, {"title": "A", "hex": "222222"}`},
		{"two objects of one slug", [][2]string{{"d", logoSVG("D")}}, `{"title": "D", "slug": "d", "hex": "333333"}, {"title": "D2", "slug": "d", "hex": "444444"}`},
		{"an SVG without a title", [][2]string{{"untitled", untitled}}, `{"title": "", "hex": "FF0000"}`},
		{"an SVG not read", [][2]string{{"unread", `<svg><title>x</svg>`}}, `{"title": "", "hex": "FF0000"}`},
		{"two logos of one title", [][2]string{{"b", logoSVG("B")}, {"c", logoSVG("B")}}, `{"title": "B", "hex": "00FF00"}`},
	} {
		entries := [][2]string{{siDir + "icons/e.svg", logoSVG("E")}}
		for _, l := range c.logos {
			entries = append(entries, [2]string{siDir + "icons/" + l[0] + ".svg", l[1]})
		}
		entries = append(entries, [2]string{siDir + "data/simple-icons.json", `[{"title": "E", "hex": "555555"}, ` + c.data + `]`})
		set := New(t.TempDir(), false, "")
		got, err := set.Fetch(context.Background(), "simple-icons", []Source{zipOfList(t, entries)}, false)
		if err != nil || got.NoColour != len(c.logos) {
			t.Errorf("%s: Fetch = %+v, %v; want %d without a colour", c.what, got, err, len(c.logos))
			continue
		}
		for _, l := range c.logos {
			if icon, lerr := set.Lookup("simple-icons/" + l[0]); lerr != nil || icon.Colour != "" {
				t.Errorf("%s: Lookup simple-icons/%s = %q, %v; want no colour", c.what, l[0], icon.Colour, lerr)
			}
		}
		if icon, lerr := set.Lookup("simple-icons/e"); lerr != nil || icon.Colour != "555555" {
			t.Errorf("%s: Lookup simple-icons/e = %q, %v; want 555555", c.what, icon.Colour, lerr)
		}
	}
}
