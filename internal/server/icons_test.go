package server_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"floe/internal/i18n"
	"floe/internal/icons"
	"floe/internal/server"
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

	b := brokenEnv(t)
	want(t, b.do(t, http.MethodGet, "/api/icons?set=lucide&q=arrow", ""), http.StatusBadRequest, "floe --help")
}

// A search answers the colour of a logo of a set of one colour whose index gives one, as a diagram draws it; none for
// a logo without one, an icon of Lucide, or an icon of a set of its own colours, even when its index gives one. Each SVG
// is a data URI of base64 alone.
func TestAPIIconSearchColour(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	svg := `<svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><path d="M0 0h24v24H0z"/></svg>`
	writeFiles(t, filepath.Join(filepath.Dir(e.root), "icons"), map[string]string{
		"simple-icons/index.json": `{"version": "16.39.0", "sources": [], "icons": {"datadog": {"category": "", "colour": "632CA6"},` +
			` "plain": {"category": ""}}}`,
		"simple-icons/datadog.svg": svg, "simple-icons/plain.svg": svg,
		"gcp/index.json":   `{"version": "1", "sources": [], "icons": {"bigquery": {"category": "data", "colour": "632CA6"}}}`,
		"gcp/bigquery.svg": svg,
	})
	// The page puts the SVG in a CSS url("…"): base64 holds no quote, bracket or backslash.
	plain := regexp.MustCompile(`^data:image/svg\+xml;base64,[A-Za-z0-9+/=]+$`)
	colours := map[string]string{}
	for _, q := range []string{"set=simple-icons&q=a", "set=gcp&q=bigquery", "set=lucide&q=database"} {
		for _, icon := range found(t, e, q).Icons {
			colours[icon.Name] = icon.Colour
			if !plain.MatchString(icon.SVG) {
				t.Errorf("%s: SVG %q is no base64 data URI", icon.Name, icon.SVG)
			}
		}
	}
	for name, want := range map[string]string{
		"simple-icons/datadog": "632CA6", "simple-icons/plain": "", "gcp/bigquery": "", "lucide/database": "",
	} {
		if got, ok := colours[name]; !ok || got != want {
			t.Errorf("%s: colour %q (found %t), want %q", name, got, ok, want)
		}
	}
}

// A search answers the icons it can read, leaving out one whose SVG cannot be read, counted, with why the first
// cannot be and how to mend it: a file missing from a set is no reason to show none of it.
func TestAPIIconSearchUnread(t *testing.T) {
	t.Parallel()

	e := newEnv(t)
	svg := `<svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><path d="M0 0h24v24H0z"/></svg>`
	writeFiles(t, filepath.Join(filepath.Dir(e.root), "icons"), map[string]string{
		"gcp/index.json": `{"version": "1", "sources": [], "icons": {"cloud-run": {"category": "a"}, "cloud-sql": {"category": "a"},` +
			` "cloud-storage": {"category": "a"}}}`,
		"gcp/cloud-run.svg": svg,
	})
	got := found(t, e, "set=gcp&q=cloud")
	if got.Total != 3 || len(got.Icons) != 1 || got.Icons[0].Name != "gcp/cloud-run" || got.Unread != 2 {
		t.Fatalf("total %d, icons %+v, unread %d", got.Total, got.Icons, got.Unread)
	}
	if !strings.Contains(got.UnreadSaid, "cloud-sql.svg") || !strings.Contains(got.UnreadSaid, "floe icons fetch gcp --force") {
		t.Errorf("unread said %q", got.UnreadSaid)
	}
	if all := found(t, e, "set=gcp&q=run"); all.Unread != 0 || all.UnreadSaid != "" || len(all.Icons) != 1 {
		t.Errorf("all read: %+v", all)
	}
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
