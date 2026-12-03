// Package servetest starts floe's server for a test, as floe serve runs it: on a free port of 127.0.0.1, with a
// store, a home and directories of one's own in a temporary directory. Only tests import it.
package servetest

import (
	"errors"
	"net"
	"net/http"
	"path"
	"path/filepath"
	"strconv"
	"testing"

	"floe/internal/daemon"
	"floe/internal/dirs"
	"floe/internal/drawhere"
	"floe/internal/files"
	"floe/internal/icons"
	"floe/internal/kit"
	"floe/internal/server"
	"floe/internal/store"
)

// Site is a server Start started.
type Site struct {
	// Base is the server's URL, http://127.0.0.1:<port>.
	Base string
	// Dir is the temporary directory, its real path: home/, store/, templates/, parts/, themes/ and icons/ are in it.
	Dir string
	// Env are the settings of a command that asks this server, starting none and opening no browser.
	Env map[string]string
}

// Start writes written (paths under the temporary directory, slash-separated) and starts a server there that reads
// templates, parts and themes of its own from templates/, parts/ and themes/. It serves until the test ends.
func Start(t *testing.T, written map[string]string) *Site {
	t.Helper()

	// Real, as link.Check compares the real paths of home and the file linked, in the form a user writes it (no
	// \\?\ on Windows): the tests give it as a user would, as the working directory and in settings.
	got, err := files.Real(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tmp := dirs.Shown(got)
	dir := func(name string) string { return filepath.Join(tmp, name) }
	// Each made: a publish asks the server for its directories and compares them, and a link needs its home.
	for _, name := range []string{"home", "store", "templates", "parts", "themes", "icons"} {
		if err = files.Mkdir(dir(name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeAll(t, tmp, written)
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, p, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(p)
	if err != nil {
		t.Fatal(err)
	}
	// This build's, so that a command takes the server as its own rather than replacing it.
	build, err := daemon.Build()
	if err != nil {
		t.Fatal(err)
	}
	own := func(name string) kit.Dir { return kit.Dir{FS: files.DirFS(dir(name)), Name: dir(name)} }
	st := store.New(dir("store"))
	if err = st.Begin(server.Viewer, store.Now()); err != nil {
		t.Fatal(err)
	}
	srv := server.New(server.Config{
		Store: st, Port: port, Build: build,
		Drawing: func() (store.Drawing, error) {
			floe, err := kit.Floe()
			if err != nil {
				return store.Drawing{Kit: nil, Icons: nil, Draw: nil, Err: nil}, err //nolint:wrapcheck // the test's failure
			}
			// LIMIT: kit.Load, not the CLI's kitOf: one's own mistakes come without cli_own_stops here. Go through
			// kitOf if a browser test comes to show them.
			k, err := kit.Load(floe, kit.Sources{Parts: own("parts"), Themes: own("themes"), Templates: own("templates")})
			kept := icons.New(dir("icons"), false, "")
			return store.Drawing{Kit: k, Icons: kept, Draw: drawhere.Here(k, kept), Err: nil}, err //nolint:wrapcheck // as above
		},
		Templates: dir("templates"), Parts: dir("parts"), Themes: dir("themes"), Icons: dir("icons"), Home: dir("home"),
		Log: nil,
	})
	served := make(chan error, 1)
	go func() { served <- srv.Serve(t.Context(), ln) }()
	t.Cleanup(func() {
		if err := <-served; err != nil && !errors.Is(err, http.ErrServerClosed) {
			t.Errorf("serve: %v", err)
		}
	})
	return &Site{
		Base: "http://127.0.0.1:" + p, Dir: tmp,
		Env: map[string]string{
			// Each system's home, so that a command reads none of the machine's.
			"HOME": dir("home"), "USERPROFILE": dir("home"),
			"FLOE_DIR": dir("store"), "FLOE_PORT": p, "FLOE_TEMPLATES_DIR": dir("templates"),
			"FLOE_PARTS_DIR": dir("parts"), "FLOE_THEMES_DIR": dir("themes"), "FLOE_ICONS_DIR": dir("icons"),
			"BROWSER": "true",
		},
	}
}

// writeAll writes each of written, a slash-separated name under dir and its text.
func writeAll(t *testing.T, dir string, written map[string]string) {
	t.Helper()
	root, err := files.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for name, text := range written {
		if err = root.MkdirAll(path.Dir(name), 0o700); err != nil {
			t.Fatal(err)
		}
		if err = root.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
