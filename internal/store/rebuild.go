package store

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"path/filepath"

	"floe/internal/ask"
	"floe/internal/dirs"
	"floe/internal/doc"
	"floe/internal/drawproc"
	"floe/internal/files"
	"floe/internal/usererr"
)

// Rebuild draws every stored page again, with dw, from its copy, and keeps the page drawn where it changed: in a
// new copy, which its meta.json then names, its updatedAt as it was. A page that no longer draws, or whose copy
// cannot be read or written, keeps the page it had, its mistakes told with a line that it keeps it (keptFor), and
// the next page is drawn; one published again, removed or renamed meanwhile is left to that. Its meta.json takes
// the template its data file names, drawn or not. Links are drawn each time they are opened, and are left alone.
// LIMIT: a page whose copy's data file cannot be read keeps the template it had. Publish it again.
// LIMIT: the slugs are listed once, before the first page: one renamed meanwhile to a slug not listed is not
// drawn again. List them again at the end, and draw those not drawn, if that comes to matter.
// LIMIT: a mistake without a place (a theme of meta.json that is none) is told once for every page, by Tell's
// rule, the second page's line that it keeps the page it had without it above. Hang each page's mistakes under that
// line, with an indent, if that comes to confuse.
// LIMIT: a template floe fails to compile again with one's own parts stops it at that template's first page, the
// pages of other templates before it drawn again and written; floe's own failure alone, which its tests catch.
// The pages are drawn one after another in one session of dw.Draw, under ctx: once it ends (the command that asked is
// stopped), the pages not drawn yet keep the page they had, and the mistakes told so far are returned.
// It returns what came of the pages it drew, with their mistakes, or nil when it drew none: refused before the first
// page, or stopped by floe's own failure. A page published again, removed or renamed meanwhile, and one whose store
// went, is not counted, as a link and a page of no copy are not.
// LIMIT: floe's own failure returns at once, with nothing counted: the pages drawn again before it are not named.
// Count them up to it if that comes to matter.
func (s *Store) Rebuild(ctx context.Context, dw Drawing) (*Rebuilt, error) {
	if dw.Err != nil {
		return nil, dw.Err
	}
	slugs, err := s.slugs()
	if err != nil {
		return nil, err
	}
	rebuilt := &Rebuilt{Changed: []string{}, Same: 0, Kept: 0}
	session := dw.Draw.Start(ctx)
	defer session.Close()
	var found usererr.List
	for _, slug := range slugs {
		what, err := s.rebuildPage(session, slug)
		if ctx.Err() != nil {
			// Stopped by the command that asked: the pages not drawn again keep the page they had, which is no mistake.
			break
		}
		if failed := found.Add(err); failed != nil {
			return nil, failed
		}
		switch what {
		case changed:
			rebuilt.Changed = append(rebuilt.Changed, slug)
		case same:
			rebuilt.Same++
		case kept:
			rebuilt.Kept++
		case uncounted:
		}
	}
	return rebuilt, found.Err()
}

// Rebuilt is what Rebuild came to: the slugs of the pages it wrote again, in the order drawn, and how many it drew
// as they were and how many kept the page they had.
type Rebuilt struct {
	Changed []string `json:"changed"`
	Same    int      `json:"same"`
	Kept    int      `json:"kept"`
}

// came is what came of a page rebuildPage drew.
type came int

const (
	uncounted came = iota // a link, a page of no copy, or one published again, removed or renamed meanwhile
	changed               // written again
	same                  // drawn as it was
	kept                  // not drawn or not written, its mistakes told
)

// drawn is a page drawn again from its copy: the data file, the page (nil for the one it has) and every image of the
// copy, the template the data file names ("" for none it can tell), and whether the drawing refused it.
type drawn struct {
	src, page []byte
	images    map[string][]byte
	spots     []ask.Spot
	template  string
	refused   bool
}

// rebuildPage draws slug again, as Rebuild does, and says what came of it.
func (s *Store) rebuildPage(session drawproc.Session, slug string) (came, error) {
	m := s.ReadMeta(slug)
	if m == nil || m.IsLink() {
		return uncounted, nil
	}
	dir, ok := s.copyDir(slug, m)
	if !ok {
		return uncounted, nil
	}
	got, err := redraw(session, slug, m, dir)
	if err == nil && got.page == nil && (got.template == "" || got.template == m.Template) {
		return same, nil
	}
	refused := got != nil && got.refused
	unlock, lockErr := s.lock(false)
	if lockErr != nil {
		if errors.Is(lockErr, fs.ErrNotExist) {
			return uncounted, nil // the store went, and the page with it
		}
		return keptFor(slug, dir, m, false, lockErr)
	}
	defer unlock()
	// Published again, removed or renamed since it was read: what it is now is not what was drawn. A theme picked
	// meanwhile is in a new copy, or the pick alone where the page drawn in it is the one it has, as this one is then.
	now := s.ReadMeta(slug)
	if now == nil || now.Source != m.Source {
		return uncounted, nil
	}
	err = s.keepDrawn(slug, now, got, err, false)
	if err == nil {
		if got.page != nil {
			return changed, nil
		}
		return same, nil // the template it names written alone
	}
	return keptFor(slug, dir, now, refused, err)
}

// keptFor tells err of the page slug, whose meta.json is m and copy dir, which keeps the page it had: kept, or floe's
// own failure. With refused, err holds the mistakes of drawing it, which its data file, or a template, part or theme,
// mends: it is told with the data file to fix as m holds it. A copy that cannot be read, a lock or a write is told by
// its own words, what to check.
// LIMIT: whatever the drawing refuses with is told as a mistake of the page, with what to fix in it, though for a
// copy's images the drawing cannot read the store is what is amiss, and for a drawing process of an older build
// (draw_build) floe: the drawing's mistakes do not tell them apart. Tell them apart if that comes to matter.
func keptFor(slug, dir string, m *Meta, refused bool, err error) (came, error) {
	told := make(usererr.List, 0, 2)
	if failed := told.Add(err); failed != nil {
		return uncounted, failed
	}
	at := filepath.Join(dir, dataName)
	if !refused {
		return kept, append(told, usererr.NewAt(at, 0, 0, "store_rebuild_unwritten", slug))
	}
	advice := usererr.NewAt(at, 0, 0, "store_rebuild_kept", slug)
	switch m.owner() {
	case ownerPlaced:
		advice = usererr.NewAt(at, 0, 0, "store_rebuild_kept_placed", slug, m.PublishedFile, m.PublishedFrom)
	case ownerAlone:
		advice = usererr.NewAt(at, 0, 0, "store_rebuild_kept_alone", slug, dirs.Shown(m.PublishedFile))
	case ownerUnkept:
	}
	return kept, append(told, advice)
}

// keepDrawn writes what redraw returned, got (nil for a link, which has no copy) and err, of the page slug, under the
// lock: of now, meta.json as it is, so that an edit made while the page was drawn stays, and changed by the caller when
// changed. It returns err, or what could not be written.
func (s *Store) keepDrawn(slug string, now *Meta, got *drawn, err error, changed bool) error {
	named := got != nil && got.template != "" && got.template != now.Template
	if named {
		now.Template = got.template
	}
	switch {
	case err == nil && got != nil && got.page != nil:
		err = s.keepCopy(slug, now, copied{src: got.src, page: got.page, images: got.images, spots: got.spots}, nil)
	case named || changed:
		err = usererr.Collect(err, s.WriteMeta(slug, now))
	}
	return err
}

// redraw draws slug, whose meta.json is m, from its copy dir: a nil page when the page drawn is the one it has, and
// its table of places too. With a mistake, what it could read of the copy, or nil when it could not read the data
// file.
func redraw(session drawproc.Session, slug string, m *Meta, dir string) (*drawn, error) {
	data := filepath.Join(dir, dataName)
	src, _, err := files.Read(data)
	if err != nil {
		return nil, usererr.CannotRead(data, err) //nolint:wrapcheck // the system's words, at the copy
	}
	got := &drawn{src: src, page: nil, images: nil, spots: nil, template: "", refused: false}
	if d, _ := doc.Read(data, src, m.Theme); d != nil { //nolint:errcheck // its mistakes are told when it is drawn
		got.template = d.Template
	}
	had := filepath.Join(dir, pageName)
	// The page it had is read only to tell whether the drawing changed: one gone, whatever took it, is drawn and
	// written as a page that changed
	old, _, err := files.Read(had)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return got, usererr.CannotRead(had, err) //nolint:wrapcheck // as above
	}
	// The copy's images/, where a directory that cannot be opened is told.
	imagesDir := filepath.Join(dir, imagesName)
	images := files.NewRoot(imagesDir)
	defer images.Close() //nolint:errcheck // only read from
	// LIMIT: a page of no title: is drawn under the slug of now, which a rename on the management page changes
	// while the list keeps the title it had. Keep the title drawn under in meta.json if that comes to matter.
	// LIMIT: kit_image_path names the directory of data, not images/, for a name floe no longer reads, which
	// a publish checked by the same rule; and kit_image_unread, at the copy's data.yaml, an image gone from
	// images/ by its name, which reads as one beside data.yaml. Have draw name them by ImagesDir too if the
	// rule comes to change, or if a copy comes to lose its images.
	// Its warnings are of the copy, which no one mends: a publish of the data file tells them.
	drew := session.Draw(drawproc.Job{
		File: data, Source: src, Theme: m.Theme, Default: "", Untitled: slug, CutOff: false,
		ImagesRoot: imagesDir, Sent: nil, ImagesDir: imagesDir, Spots: true,
	})
	page, err := drew.Page, drew.Err
	if err != nil {
		got.refused = true
		return got, err
	}
	// A copy kept before tables were (no items.json), or of one that does not read, is written again with its table,
	// though its page is the same.
	_, table, err := tableOf(dir, true)
	if err != nil {
		return got, err
	}
	if bytes.Equal(page, old) && table != ask.CommentRedraw {
		return got, nil
	}
	kept, err := everyImage(images, imagesDir)
	if err != nil {
		return got, err
	}
	got.page, got.images, got.spots = page, kept, drew.Spots
	return got, nil
}

// everyImage reads every regular file under images, the directory dir, by its slash-separated path: those
// the drawing did not read too, which a page drawn again may read. A symlink, a FIFO or the like, which no save
// writes, is left behind.
func everyImage(images fs.FS, dir string) (map[string][]byte, error) {
	kept := map[string][]byte{}
	err := fs.WalkDir(images, ".", func(name string, d fs.DirEntry, err error) error {
		at := filepath.Join(dir, filepath.FromSlash(name))
		switch {
		case err != nil:
			return usererr.CannotRead(at, err) //nolint:wrapcheck // the system's words, at what cannot be read
		case !d.Type().IsRegular():
			return nil
		}
		b, err := fs.ReadFile(images, name)
		if err != nil {
			return usererr.CannotRead(at, err) //nolint:wrapcheck // as above
		}
		kept[name] = b
		return nil
	})
	if err != nil {
		return nil, err //nolint:wrapcheck // a usererr, at what cannot be read
	}
	return kept, nil
}
