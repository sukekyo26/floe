package server_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"floe/internal/i18n"
	"floe/internal/icons"
	"floe/internal/server"
	"floe/internal/store"
	"floe/internal/usererr"
)

// found reads an answer of GET /api/icons.
func found(t *testing.T, e env, query string) server.IconsFound {
	t.Helper()

	w := e.do(t, http.MethodGet, "/api/icons?"+query, "", "Accept-Language", "en")
	if w.Code != http.StatusOK {
		t.Fatalf("%s: answered %d %s", query, w.Code, w.Body)
	}
	var got server.IconsFound
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

// A search answers the first 60 icons of the set whose names hold the words, as floe icons search finds them, each
// its SVG as a data URI; none found is answered 200 with why; no words, a set not fetched and a drawing that cannot be
// read are refused.
func TestAPIIconSearch(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	many := found(t, e, "set=lucide&q=arrow")
	hits, err := icons.New(t.TempDir(), false, "").Search("lucide", []string{"arrow"})
	if err != nil {
		t.Fatal(err)
	}
	if many.Total != len(hits) || many.Total <= 60 || len(many.Icons) != 60 || many.None != "" {
		t.Fatalf("arrow: total %d of %d, %d icons, none %q", many.Total, len(hits), len(many.Icons), many.None)
	}
	if first := many.Icons[0]; first.Name != hits[0].Name || !strings.HasPrefix(first.SVG, "data:image/svg+xml;base64,") {
		t.Errorf("first %+v, want %s", first, hits[0].Name)
	}
	if few := found(t, e, "set=lucide&q=user+round+plus"); few.Total != len(few.Icons) || few.Total == 0 || few.Total > 60 {
		t.Errorf("a few: %+v", few)
	}
	if none := found(t, e, "set=lucide&q=zzqqxx"); none.Total != 0 || len(none.Icons) != 0 || !strings.Contains(none.None, "zzqqxx") {
		t.Errorf("none found: %+v", none)
	}
	want(t, e.do(t, http.MethodGet, "/api/icons?set=lucide&q=+", ""), http.StatusBadRequest, "floe icons search")
	want(t, e.do(t, http.MethodGet, "/api/icons?set=nope&q=a", ""), http.StatusBadRequest, "nope")
	want(t, e.do(t, http.MethodGet, "/api/icons?set=aws&q=lambda", ""), http.StatusBadRequest, "floe icons fetch aws")

	broken := server.New(server.Config{
		Store: store.New(filepath.Join(t.TempDir(), "store")), Port: port, Build: "test", Templates: "", Parts: "",
		Themes: "", Icons: "", Home: t.TempDir(), Drawing: func() (store.Drawing, error) {
			return store.Drawing{Kit: nil, Icons: nil, Draw: nil, Err: usererr.NewWhole("cli_usage")}, nil
		},
	})
	b := env{srv: broken, h: broken.Handler(), root: "", home: "", tpl: ""}
	want(t, b.do(t, http.MethodGet, "/api/icons?set=lucide&q=arrow", ""), http.StatusBadRequest, "floe --help")
}

// Each icon set floe knows is described for the help in each language.
func TestIconAbouts(t *testing.T) {
	t.Parallel()

	en, ja := i18n.New(i18n.English), i18n.New("ja")
	for _, set := range icons.Sets() {
		key := "help_icons_" + set
		if got := en.Msg(key); got == key {
			t.Errorf("%s: no English", key)
		}
		if ja.Msg(key) == en.Msg(key) {
			t.Errorf("%s: no Japanese", key)
		}
	}
}
