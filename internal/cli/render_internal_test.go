package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"floe/internal/i18n"
	"floe/internal/testfs"
	"floe/internal/usererr"
)

// A page made a FIFO after drawPages looked at it is refused unopened as it is written or checked, and left as it is.
func TestPageMadeFIFO(t *testing.T) {
	t.Parallel()

	fifo := filepath.Join(t.TempDir(), "a.html")
	testfs.Mkfifo(t, fifo)
	pages := []rendered{{from: "a.yaml", to: "a.html", real: fifo, page: []byte("page")}}
	want := "a.html: this is neither a regular file nor a directory (a FIFO, a device or the like), which floe may never finish reading: put a regular file here"
	var out bytes.Buffer
	a := &app{env: Env{Stdout: &out, Stderr: nil, Dir: "", Getenv: nil}, out: &out}
	for name, err := range map[string]error{"writePages": a.writePages(pages, arg{name: "", abs: "", err: nil}), "checkPages": checkPages(pages)} {
		if got := usererr.Tell(i18n.EnglishCatalog(), err).Render("floe: "); got != want {
			t.Errorf("%s told %q, want %q", name, got, want)
		}
	}
	if info, err := os.Lstat(fifo); err != nil || info.Mode()&os.ModeNamedPipe == 0 || strings.Contains(out.String(), "a.html") {
		t.Errorf("the FIFO is now %v, %v; printed %q", info, err, out.String())
	}
}

// The check names each page missing or not what its data file draws, and its data file, and no command to write it:
// whether to draw it again is the user's, or the guide's.
func TestCheckPagesTells(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	stale := filepath.Join(dir, "a.html")
	if err := os.WriteFile(stale, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	pages := []rendered{
		{from: "a.yaml", to: "a.html", real: stale, page: []byte("page")},
		{from: "b.yaml", to: "b.html", real: filepath.Join(dir, "b.html"), page: []byte("page")},
	}
	var all usererr.List
	if !errors.As(checkPages(pages), &all) || len(all) != 2 {
		t.Fatalf("checkPages = %v, want two mistakes", all)
	}
	for i, want := range []struct {
		key  string
		args []any
	}{{"cli_render_stale", []any{"a.html", "a.yaml"}}, {"cli_render_missing", []any{"b.html", "b.yaml"}}} {
		if all[i].Key != want.key || !reflect.DeepEqual(all[i].Args, want.args) {
			t.Errorf("mistake %d = %s %v, want %s %v", i, all[i].Key, all[i].Args, want.key, want.args)
		}
	}
}
