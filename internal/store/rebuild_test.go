package store_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"floe/internal/dirs"
	"floe/internal/drawhere"
	"floe/internal/drawproc"
	"floe/internal/i18n"
	"floe/internal/icons"
	floepublish "floe/internal/publish"
	"floe/internal/store"
	"floe/internal/testfs"
	"floe/internal/usererr"
)

// A page drawn again the same keeps its copy; one drawn otherwise gets a new copy, every image of the old one
// in it, read or not, its updatedAt as it was. Drawn again once more, nothing changes. A page of no image draws
// again too.
func TestRebuild(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := picKit(t, "", "")
	publish(t, s, dw, "d.yaml", "lang: en\ntemplate: pic\ni: [a.png]\n", map[string][]byte{"a.png": png}, store.Options{})
	publish(t, s, dw, "plain.yaml", "lang: en\ntemplate: pic\n", nil, store.Options{})
	// An image a template no longer reads, kept by hand under the copy, stays with it.
	if err := os.WriteFile(filepath.Join(copyOf(t, s, root, "d"), "images", "old.png"), png, 0o600); err != nil {
		t.Fatal(err)
	}
	before := *s.ReadMeta("d")
	rebuilt, err := s.Rebuild(t.Context(), dw)
	if err != nil {
		t.Fatal(told(err, root))
	}
	if want := (store.Rebuilt{Changed: []string{}, Same: 2, Kept: 0}); rebuilt == nil || !reflect.DeepEqual(*rebuilt, want) {
		t.Errorf("drawn the same, it came to %+v, want %+v", rebuilt, want)
	}
	if m := s.ReadMeta("d"); m.Source != before.Source {
		t.Errorf("drawn the same, its copy changed: %s to %s", before.Source, m.Source)
	}
	v2 := picKit(t, "v2", "")
	rebuilt, err = s.Rebuild(t.Context(), v2)
	if err != nil {
		t.Fatal(told(err, root))
	}
	if want := (store.Rebuilt{Changed: []string{"d", "plain"}, Same: 0, Kept: 0}); rebuilt == nil || !reflect.DeepEqual(*rebuilt, want) {
		t.Errorf("drawn otherwise, it came to %+v, want %+v", rebuilt, want)
	}
	after := s.ReadMeta("d")
	if after.Source == before.Source || after.UpdatedAt != before.UpdatedAt {
		t.Errorf("meta.json %+v, before %+v", after, before)
	}
	dir := copyOf(t, s, root, "d")
	if page := read(t, filepath.Join(dir, "page.html")); !strings.Contains(page, "<body>v2") {
		t.Errorf("page.html not drawn again:\n%s", page)
	}
	if got, want := files(t, dir), []string{"data.yaml", "images/a.png", "images/old.png", "items.json", "page.html"}; !slices.Equal(got, want) {
		t.Errorf("files %v, want %v", got, want)
	}
	if n := entries(t, filepath.Join(root, "d")); n != 2 {
		t.Errorf("%d entries under d, want meta.json and one copy", n)
	}
	if page := read(t, filepath.Join(copyOf(t, s, root, "plain"), "page.html")); !strings.Contains(page, "<body>v2") {
		t.Errorf("a page of no image not drawn again:\n%s", page)
	}
	again := s.ReadMeta("d").Source
	if _, err := s.Rebuild(t.Context(), v2); err != nil || s.ReadMeta("d").Source != again {
		t.Errorf("a second rebuild changed the copy: %v", err)
	}
}

// A page that no longer draws keeps the page it had, its mistakes told, then store_rebuild_kept at its copy; the
// other pages draw again. A theme that is none is told once, a page's mistakes without a place told once.
func TestRebuildKept(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := picKit(t, "", "")
	publish(t, s, dw, "a.yaml", "lang: en\ntemplate: pic\n", nil, store.Options{})
	publish(t, s, dw, "b.yaml", "lang: en\ntemplate: pic\nneed: 1\ni: []\n", nil, store.Options{})
	needs := picKit(t, "v2", strings.Replace(picSchema, `"type": "object",`, `"type": "object", "required": ["need"],`, 1))
	pageA := read(t, filepath.Join(copyOf(t, s, root, "a"), "page.html"))
	rebuilt, err := s.Rebuild(t.Context(), needs)
	if want := (store.Rebuilt{Changed: []string{"b"}, Same: 0, Kept: 1}); rebuilt == nil || !reflect.DeepEqual(*rebuilt, want) {
		t.Errorf("it came to %+v, want %+v", rebuilt, want)
	}
	copyA := strings.Replace(copyOf(t, s, root, "a"), root, "S", 1)
	want := lines(
		filepath.Join(copyA, "data.yaml")+": missing property 'need'",
		filepath.Join(copyA, "data.yaml")+": "+kept("a"),
	)
	if got := told(err, root); got != want {
		t.Errorf("told\n%s\nwant\n%s", got, want)
	}
	if got := read(t, filepath.Join(copyOf(t, s, root, "a"), "page.html")); got != pageA {
		t.Error("the page that does not draw changed")
	}
	if page := read(t, filepath.Join(copyOf(t, s, root, "b"), "page.html")); !strings.Contains(page, "<body>v2") {
		t.Error("the page that draws was not drawn again")
	}

	for _, slug := range []string{"a", "b"} {
		m := s.ReadMeta(slug)
		m.Theme = "gone"
		if err = s.WriteMeta(slug, m); err != nil {
			t.Fatal(err)
		}
	}
	_, err = s.Rebuild(t.Context(), dw)
	got := told(err, root)
	// Kept for a theme that is none, it names the page's theme among what to fix
	if strings.Count(got, `there is no theme "gone"`) != 1 || strings.Count(got, "keeps the page it had") != 2 ||
		strings.Count(got, "the page another theme (Theme in its menu") != 2 {
		t.Errorf("told\n%s", got)
	}
}

// A page past the parser's depth keeps the page it had, told in the library's words, and the others are drawn.
func TestRebuildTooDeep(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := picKit(t, "", "")
	publish(t, s, dw, "a.yaml", "lang: en\ntemplate: pic\nneed: 1\n", nil, store.Options{})
	publish(t, s, dw, "b.yaml", "lang: en\ntemplate: pic\n", nil, store.Options{})
	deep := picKit(t, "{{if .Data.need}}"+strings.Repeat("<div>", 600)+"{{end}}v2", "")
	pageA := read(t, filepath.Join(copyOf(t, s, root, "a"), "page.html"))
	copyA := strings.Replace(copyOf(t, s, root, "a"), root, "S", 1)
	want := lines(
		filepath.Join(copyA, "data.yaml")+": html: open stack of elements exceeds 512 nodes",
		filepath.Join(copyA, "data.yaml")+": "+kept("a"),
	)
	if got := told(errOf(s.Rebuild(t.Context(), deep)), root); got != want {
		t.Errorf("told\n%s\nwant\n%s", got, want)
	}
	if got := read(t, filepath.Join(copyOf(t, s, root, "a"), "page.html")); got != pageA {
		t.Error("the page that does not draw changed")
	}
	if page := read(t, filepath.Join(copyOf(t, s, root, "b"), "page.html")); !strings.Contains(page, "<body>v2") {
		t.Error("the page that draws was not drawn again")
	}
}

// A copy whose page cannot be read, or whose images cannot be, keeps its page, told at what cannot be read. One of no
// page.html (as a store develop wrote) has no page to compare with: it is drawn again and written.
func TestRebuildUnreadable(t *testing.T) {
	t.Parallel()

	keeps := ": " + unwritten("%s")
	t.Run("no page.html", func(t *testing.T) {
		t.Parallel()

		// No page to compare with: drawn again and written, as a page that changed, and still the version it was
		s, root := newStore(t)
		publish(t, s, picKit(t, "", ""), "a.yaml", "lang: en\ntemplate: pic\n", nil, store.Options{})
		if err := os.Remove(filepath.Join(copyOf(t, s, root, "a"), "page.html")); err != nil {
			t.Fatal(err)
		}
		before := listedOf(t, s, "a")
		if _, err := s.Rebuild(t.Context(), picKit(t, "v2", "")); err != nil {
			t.Fatal(told(err, root))
		}
		if page := read(t, filepath.Join(copyOf(t, s, root, "a"), "page.html")); !strings.Contains(page, "<body>v2") {
			t.Errorf("page.html not drawn again:\n%s", page)
		}
		after := listedOf(t, s, "a")
		if after.UpdatedAt != before.UpdatedAt || after.Version != before.Version || after.VersionCount != before.VersionCount || after.News != before.News {
			t.Errorf("listed %+v, before %+v", after, before)
		}
	})
	t.Run("page.html unreadable", func(t *testing.T) {
		t.Parallel()

		s, root := newStore(t)
		publish(t, s, picKit(t, "", ""), "a.yaml", "lang: en\ntemplate: pic\n", nil, store.Options{})
		had := filepath.Join(copyOf(t, s, root, "a"), "page.html")
		if err := os.Remove(had); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(had, 0o700); err != nil {
			t.Fatal(err)
		}
		got := told(errOf(s.Rebuild(t.Context(), picKit(t, "v2", ""))), root)
		copyA := strings.Replace(copyOf(t, s, root, "a"), root, "S", 1)
		if !strings.HasPrefix(got, filepath.Join(copyA, "page.html")+": ") || !strings.HasSuffix(got, filepath.Join(copyA, "data.yaml")+fmt.Sprintf(keeps, "a")) {
			t.Errorf("told\n%s\nwant the page.html that cannot be read, and that it keeps its page", got)
		}
	})
	t.Run("images unreadable", func(t *testing.T) {
		t.Parallel()
		testfs.UnixOnly(t, "chmod keeps a directory from being read")
		if os.Geteuid() == 0 {
			t.Skip("root reads what it may not")
		}

		s, root := newStore(t)
		publish(t, s, picKit(t, "", ""), "b.yaml", "lang: en\ntemplate: pic\ni: [x.png]\n", map[string][]byte{"x.png": png}, store.Options{})
		images := filepath.Join(copyOf(t, s, root, "b"), "images")
		if err := os.Chmod(images, 0o311); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(images, 0o700) }) //nolint:errcheck // the test is told already
		copyB := strings.Replace(copyOf(t, s, root, "b"), root, "S", 1)
		// Read by the drawing, they are told as a drawing refused (LIMIT in keptFor)
		want := lines(copyB+"/images: permission denied", copyB+"/data.yaml: "+kept("b"))
		if got := told(errOf(s.Rebuild(t.Context(), picKit(t, "v2", ""))), root); got != want {
			t.Errorf("told\n%s\nwant\n%s", got, want)
		}
	})
	t.Run("both at once", func(t *testing.T) {
		t.Parallel()
		testfs.UnixOnly(t, "chmod keeps a directory from being read")
		if os.Geteuid() == 0 {
			t.Skip("root reads what it may not")
		}

		s, root := newStore(t)
		dw := picKit(t, "", "")
		publish(t, s, dw, "a.yaml", "lang: en\ntemplate: pic\n", nil, store.Options{})
		publish(t, s, dw, "b.yaml", "lang: en\ntemplate: pic\ni: [x.png]\n", map[string][]byte{"x.png": png}, store.Options{})
		had := filepath.Join(copyOf(t, s, root, "a"), "page.html")
		if err := os.Remove(had); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(had, 0o700); err != nil {
			t.Fatal(err)
		}
		images := filepath.Join(copyOf(t, s, root, "b"), "images")
		if err := os.Chmod(images, 0o311); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(images, 0o700) }) //nolint:errcheck // the test is told already
		copyA := strings.Replace(copyOf(t, s, root, "a"), root, "S", 1)
		copyB := strings.Replace(copyOf(t, s, root, "b"), root, "S", 1)
		want := lines(
			copyA+"/page.html: is a directory", copyA+"/data.yaml"+fmt.Sprintf(keeps, "a"),
			copyB+"/images: permission denied", copyB+"/data.yaml: "+kept("b"),
		)
		if got := told(errOf(s.Rebuild(t.Context(), picKit(t, "v2", ""))), root); got != want {
			t.Errorf("told\n%s\nwant\n%s", got, want)
		}
	})
}

// What cannot be written is told at it: a save stops, a rebuild keeps the page and draws the next.
func TestCannotWrite(t *testing.T) {
	t.Parallel()
	testfs.UnixOnly(t, "chmod keeps a directory from being written")

	if os.Geteuid() == 0 {
		t.Skip("root writes where it may not")
	}
	s, root := newStore(t)
	dw := picKit(t, "", "")
	publish(t, s, dw, "a.yaml", "lang: en\ntemplate: pic\n", nil, store.Options{})
	publish(t, s, dw, "b.yaml", "lang: en\ntemplate: pic\n", nil, store.Options{})
	dir := filepath.Join(root, "a")
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) }) //nolint:errcheck // the test is told already
	e, err := floepublish.PrepareData(t.Context(), s, dw, floepublish.Upload{File: "a.yaml", Source: []byte("lang: en\ntemplate: pic\n"), Images: nil, Project: "p", Repo: "p", Place: "a.yaml"}, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := "S/a: cannot be written (permission denied): check that its directory exists and can be written to, and that its name is free and not too long"
	if got := told(s.Save(e), root); got != want {
		t.Errorf("Save: told\n%s\nwant\n%s", got, want)
	}
	_, err = s.Rebuild(t.Context(), picKit(t, "v2", ""))
	if got := told(err, root); !strings.HasPrefix(got, want+"\n") || !strings.Contains(got, `page "a" keeps`) {
		t.Errorf("Rebuild: told\n%s", got)
	}
	if page := read(t, filepath.Join(copyOf(t, s, root, "b"), "page.html")); !strings.Contains(page, "<body>v2") {
		t.Error("the page after was not drawn again")
	}
}

func lines(l ...string) string { return strings.Join(l, "\n") }

// A page whose store cannot be locked is drawn but not written: it keeps the page it had, and is counted so.
func TestRebuildLockUnreadable(t *testing.T) {
	t.Parallel()
	testfs.UnixOnly(t, "chmod keeps a file from being read")

	if os.Geteuid() == 0 {
		t.Skip("root reads what it may not")
	}
	s, root := newStore(t)
	dw := picKit(t, "", "")
	publish(t, s, dw, "a.yaml", "lang: en\ntemplate: pic\n", nil, store.Options{})
	lock := filepath.Join(root, ".lock")
	if err := os.Chmod(lock, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(lock, 0o600) }) //nolint:errcheck // the test is told already
	rebuilt, err := s.Rebuild(t.Context(), picKit(t, "v2", ""))
	if got := told(err, root); !strings.Contains(got, "S/.lock") || !strings.Contains(got, `page "a" keeps`) {
		t.Errorf("told\n%s", got)
	}
	if want := (store.Rebuilt{Changed: []string{}, Same: 0, Kept: 1}); rebuilt == nil || !reflect.DeepEqual(*rebuilt, want) {
		t.Errorf("it came to %+v, want %+v", rebuilt, want)
	}
}

// Refused before a page is drawn, it counts none.
func TestRebuildNotDrawn(t *testing.T) {
	t.Parallel()

	s, _ := newStore(t)
	dw := picKit(t, "", "")
	publish(t, s, dw, "a.yaml", "lang: en\ntemplate: pic\n", nil, store.Options{})
	dw.Err = usererr.New("kit_schema_json", "x")
	if rebuilt, err := s.Rebuild(t.Context(), dw); err == nil || rebuilt != nil {
		t.Errorf("Rebuild = %+v, %v; want nothing counted, and the mistake", rebuilt, err)
	}
}

// meanwhile are icons whose lookup, while a page is drawn again, does what the test gives once: as another
// process would while a rebuild draws.
type meanwhile struct {
	svg  string
	then func()
}

func (m *meanwhile) Lookup(string) (icons.Icon, error) {
	if m.then != nil {
		then := m.then
		m.then = nil
		then()
	}
	return icons.Icon{SVG: []byte(`<svg xmlns="http://www.w3.org/2000/svg">` + m.svg + `</svg>`), Colour: ""}, nil
}

const iconPage = "lang: en\ntemplate: pic\ntitle: T\nd: {width: 300, height: 100, title: i, parts: [{icon: {icon: aws/res/aws-lambda, x: 10, y: 10}}]}\n"

// What happens to a page while it is drawn again stays: an edit on the management page is kept, and a page
// published again, removed, renamed or its theme picked is not written.
func TestRebuildMeanwhile(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name  string
		then  func(t *testing.T, s *store.Store, dw store.Drawing)
		check func(t *testing.T, s *store.Store, root, before string)
		// The page is counted as written only when what was drawn is still the page
		changed []string
	}{
		{"edited", func(t *testing.T, s *store.Store, _ store.Drawing) {
			t.Helper()
			edit := store.Edit{Title: new("Kept"), Favorite: new(true), Archived: new(true), Description: new("about"), Tags: &store.TagsEdit{Add: []string{"a"}}}
			if _, err := s.Edit("d", edit); err != nil {
				t.Fatal(err)
			}
		}, func(t *testing.T, s *store.Store, root, before string) {
			t.Helper()
			m := s.ReadMeta("d")
			if m.Title != "Kept" || !m.Favorite || !m.Archived || m.Description != "about" || !slices.Equal(m.Tags, []string{"a"}) {
				t.Errorf("the edit was lost: %+v", m)
			}
			if page := read(t, filepath.Join(copyOf(t, s, root, "d"), "page.html")); page == before {
				t.Error("not drawn again")
			}
		}, []string{"d"}},
		{"published again", func(t *testing.T, s *store.Store, dw store.Drawing) {
			t.Helper()
			publish(t, s, dw, "d.yaml", "lang: en\ntemplate: pic\ntitle: Again\n", nil, store.Options{})
		}, func(t *testing.T, s *store.Store, root, _ string) {
			t.Helper()
			if page := read(t, filepath.Join(copyOf(t, s, root, "d"), "page.html")); !strings.Contains(page, "<title>Again</title>") {
				t.Errorf("the page published again was written over:\n%s", page)
			}
		}, []string{}},
		{"theme picked", func(t *testing.T, s *store.Store, dw store.Drawing) {
			t.Helper()
			if err := s.PickTheme(t.Context(), dw, "d", "ink"); err != nil {
				t.Fatal(err)
			}
		}, func(t *testing.T, s *store.Store, root, _ string) {
			t.Helper()
			if m := s.ReadMeta("d"); m.Theme != "ink" || drawnIn(t, s, root, "d") != "ink" {
				t.Errorf("the theme was written over: %q, drawn in %q", m.Theme, drawnIn(t, s, root, "d"))
			}
		}, []string{}},
		{"removed", func(t *testing.T, s *store.Store, _ store.Drawing) {
			t.Helper()
			if err := s.Remove("d"); err != nil {
				t.Fatal(err)
			}
		}, func(t *testing.T, _ *store.Store, root, _ string) {
			t.Helper()
			if _, err := os.Stat(filepath.Join(root, "d")); !os.IsNotExist(err) {
				t.Errorf("the page removed is back: %v", err)
			}
		}, []string{}},
		{"renamed", func(t *testing.T, s *store.Store, _ store.Drawing) {
			t.Helper()
			if _, err := s.Edit("d", store.Edit{Slug: new("z")}); err != nil {
				t.Fatal(err)
			}
		}, func(t *testing.T, s *store.Store, root, before string) {
			t.Helper()
			if _, err := os.Stat(filepath.Join(root, "d")); !os.IsNotExist(err) {
				t.Errorf("the slug renamed is back: %v", err)
			}
			if page := read(t, filepath.Join(copyOf(t, s, root, "z"), "page.html")); page != before {
				t.Error("the page renamed was written")
			}
		}, []string{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s, root := newStore(t)
			icons := &meanwhile{svg: "<g>v1</g>", then: nil}
			dw := picKit(t, "", "")
			dw.Draw = drawhere.Here(dw.Kit, icons)
			publish(t, s, dw, "d.yaml", iconPage, nil, store.Options{})
			before := read(t, filepath.Join(copyOf(t, s, root, "d"), "page.html"))
			icons.svg = "<g>v2</g>"
			icons.then = func() { tt.then(t, s, dw) }
			rebuilt, err := s.Rebuild(t.Context(), dw)
			if err != nil {
				t.Fatal(told(err, root))
			}
			if want := (store.Rebuilt{Changed: tt.changed, Same: 0, Kept: 0}); rebuilt == nil || !reflect.DeepEqual(*rebuilt, want) {
				t.Errorf("it came to %+v, want %+v", rebuilt, want)
			}
			tt.check(t, s, root, before)
		})
	}
}

// Drawn again, a page keeps the images under the directories of images/, not a symlink or a FIFO, which no save
// writes.
func TestRebuildImagesKept(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := picKit(t, "", "")
	publish(t, s, dw, "d.yaml", "lang: en\ntemplate: pic\ni: [a.png]\n", map[string][]byte{"a.png": png}, store.Options{})
	images := filepath.Join(copyOf(t, s, root, "d"), "images")
	if err := os.MkdirAll(filepath.Join(images, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(images, "sub", "c.png"), png, 0o600); err != nil {
		t.Fatal(err)
	}
	testfs.Symlink(t, "a.png", filepath.Join(images, "link.png"))
	if _, err := s.Rebuild(t.Context(), picKit(t, "v2", "")); err != nil {
		t.Fatal(told(err, root))
	}
	if got, want := files(t, copyOf(t, s, root, "d")), []string{"data.yaml", "images/a.png", "images/sub/c.png", "items.json", "page.html"}; !slices.Equal(got, want) {
		t.Errorf("files %v, want %v", got, want)
	}
	t.Run("FIFO", func(t *testing.T) {
		t.Parallel()
		s, root := newStore(t)
		publish(t, s, dw, "d.yaml", "lang: en\ntemplate: pic\ni: [a.png]\n", map[string][]byte{"a.png": png}, store.Options{})
		testfs.Mkfifo(t, filepath.Join(copyOf(t, s, root, "d"), "images", "fifo.png"))
		if _, err := s.Rebuild(t.Context(), picKit(t, "v2", "")); err != nil {
			t.Fatal(told(err, root))
		}
		if got, want := files(t, copyOf(t, s, root, "d")), []string{"data.yaml", "images/a.png", "items.json", "page.html"}; !slices.Equal(got, want) {
			t.Errorf("files %v, want %v", got, want)
		}
	})
}

// An image of the copy that cannot be read is told at it, the page kept.
func TestRebuildImageUnreadable(t *testing.T) {
	t.Parallel()
	testfs.UnixOnly(t, "chmod keeps a file from being read")

	if os.Geteuid() == 0 {
		t.Skip("root reads what it may not")
	}
	s, root := newStore(t)
	dw := picKit(t, "", "")
	publish(t, s, dw, "d.yaml", "lang: en\ntemplate: pic\n", nil, store.Options{})
	old := filepath.Join(copyOf(t, s, root, "d"), "images", "old.png")
	if err := os.WriteFile(old, png, 0o000); err != nil {
		t.Fatal(err)
	}
	copyD := strings.Replace(copyOf(t, s, root, "d"), root, "S", 1)
	want := lines(
		copyD+"/images/old.png: permission denied",
		copyD+"/data.yaml: "+unwritten("d"),
	)
	if got := told(errOf(s.Rebuild(t.Context(), picKit(t, "v2", ""))), root); got != want {
		t.Errorf("told\n%s\nwant\n%s", got, want)
	}
}

// counting is a drawproc.Drawer that counts the sessions it starts and closes, its pages drawn by d.
type counting struct {
	d               drawproc.Drawer
	started, closed int
}

func (c *counting) Start(ctx context.Context) drawproc.Session {
	c.started++
	return &countingSession{c: c, s: c.d.Start(ctx)}
}

type countingSession struct {
	c *counting
	s drawproc.Session
}

func (s *countingSession) Draw(job drawproc.Job) drawproc.Result { return s.s.Draw(job) }

func (s *countingSession) Close() {
	s.s.Close()
	s.c.closed++
}

// A rebuild whose command is stopped stops, its session closed, and the pages it did not draw again keep the page
// they had: no mistake, nor floe's failure.
func TestRebuildStopped(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := picKit(t, "", "")
	publish(t, s, dw, "a.yaml", "lang: en\ntemplate: pic\n", nil, store.Options{})
	publish(t, s, dw, "b.yaml", "lang: en\ntemplate: pic\n", nil, store.Options{})
	v2 := picKit(t, "v2", "")
	c := &counting{d: v2.Draw, started: 0, closed: 0}
	v2.Draw = c
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.Rebuild(ctx, v2); err != nil {
		t.Errorf("a rebuild stopped = %s, want nothing", told(err, root))
	}
	if c.started != 1 || c.closed != 1 {
		t.Errorf("%d sessions started and %d closed, want 1 and 1", c.started, c.closed)
	}
	for _, slug := range []string{"a", "b"} {
		if page := read(t, filepath.Join(copyOf(t, s, root, slug), "page.html")); strings.Contains(page, "<body>v2") {
			t.Errorf("%s drawn again by a rebuild stopped before it", slug)
		}
	}
}

// kept is store_rebuild_kept_placed of slug in English, as Rebuild tells a page publish (of slug.yaml in repository
// p) saved that no longer draws.
func kept(slug string) string {
	return i18n.EnglishCatalog().Msg("store_rebuild_kept_placed", slug, slug+".yaml", "p")
}

// unwritten is store_rebuild_unwritten of slug in English, as Rebuild tells a page whose copy cannot be read or
// whose drawing cannot be written.
func unwritten(slug string) string {
	return i18n.EnglishCatalog().Msg("store_rebuild_unwritten", slug)
}

// A page that no longer draws is told with the data file to fix as its meta.json holds it: a path in a repository
// with the repository, a real path alone (with or without the repository a publish of before kept beside it), or
// none for a page published before data files were keys.
func TestRebuildKeptSource(t *testing.T) {
	t.Parallel()

	s, root := newStore(t)
	dw := picKit(t, "", "")
	file := filepath.Join(t.TempDir(), "real.yaml")
	for _, u := range []floepublish.Upload{
		{File: "placed.yaml", Repo: "p", Place: "docs/placed.yaml"},
		{File: "alone.yaml", Repo: "", Place: file},
		{File: "before.yaml", Repo: "floe", Place: file + "-before"},
		{File: "unkept.yaml", Repo: "p", Place: "unkept.yaml"},
	} {
		u.Source, u.Project = []byte("lang: en\ntemplate: pic\n"), "p"
		e, err := floepublish.PrepareData(t.Context(), s, dw, u, store.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Save(e); err != nil {
			t.Fatal(err)
		}
	}
	m := s.ReadMeta("unkept")
	m.PublishedFile = ""
	if err := s.WriteMeta("unkept", m); err != nil {
		t.Fatal(err)
	}
	needs := picKit(t, "v2", strings.Replace(picSchema, `"type": "object",`, `"type": "object", "required": ["need"],`, 1))
	got := told(errOf(s.Rebuild(t.Context(), needs)), root)
	en := i18n.EnglishCatalog()
	for _, want := range []string{
		en.Msg("store_rebuild_kept_placed", "placed", "docs/placed.yaml", "p"),
		en.Msg("store_rebuild_kept_alone", "alone", dirs.Shown(file)),
		en.Msg("store_rebuild_kept_alone", "before", dirs.Shown(file+"-before")),
		en.Msg("store_rebuild_kept", "unkept"),
	} {
		if !strings.Contains(got, ": "+want+"\n") && !strings.HasSuffix(got, ": "+want) {
			t.Errorf("told\n%s\nwithout\n%s", got, want)
		}
	}
}
