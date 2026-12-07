package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"floe/internal/draw"
	"floe/internal/files"
	"floe/internal/i18n"
	"floe/internal/page"
	"floe/internal/store"
	"floe/internal/ui"
	"floe/internal/usererr"
)

const (
	htmlType = "text/html; charset=utf-8"
	// Pages run in an opaque origin, so their scripts cannot call the management API.
	// allow-popups-to-escape-sandbox: a site opened in a new tab does not inherit the sandbox (it has no
	// opener, so it cannot reach the API either).
	pageCSP = "sandbox allow-scripts allow-popups allow-popups-to-escape-sandbox allow-forms allow-modals allow-downloads"
	// Only the management page itself and VS Code may frame it, so another site cannot lay it under its
	// own buttons and have its delete clicked (clickjacking). A page's frame moved to the management page
	// shows it nested. (A page that frames it frames it in the sandbox it hands down, whose API calls are
	// refused.) VS Code's Simple Browser frames it in a webview of the workbench, and frame-ancestors
	// checks every ancestor: those two. An extension that could frame it so runs on the machine anyway.
	uiCSP = "frame-ancestors 'self' vscode-webview: vscode-file:"
)

// types are the files served from a link's directory. The registered file itself is HTML whatever its
// extension.
var types = map[string]string{
	".html":  htmlType,
	".htm":   htmlType,
	".css":   "text/css; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".mjs":   "text/javascript; charset=utf-8",
	".json":  "application/json",
	".map":   "application/json",
	".txt":   "text/plain; charset=utf-8",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".gif":   "image/gif",
	".webp":  "image/webp",
	".ico":   "image/x-icon",
	".woff2": "font/woff2",
	".woff":  "font/woff",
	".ttf":   "font/ttf",
	".wasm":  "application/wasm",
}

// errNoPage is a page, or a file under a link, that is not there to serve.
var errNoPage = errors.New("no such page")

// version is what an open tab of slug, of the file rest under a link ("" for the page), compares to tell that it
// changed, without drawing: this server's id with, for a stored page, its copy (a new one each publish and
// rebuild), or of its version v (versionParam, 0 for none) the store's mark of it; for a linked file, its mark; for a
// linked data file, the generation of the drawing, its mark and its meta.json's updatedAt (a link made again, another
// theme). m is slug's meta.json as it was read for the content served with it, so that both are of one publish; ""
// when there is no page, or no version v.
// LIMIT: each tab shown reads meta.json and stats a file every second it asks (version is all it does). Fold the
// versions into the server's watching if tabs come to be hundreds.
// LIMIT: a linked data file's images, and the files under a linked HTML file, are not in its version: changing
// only them reloads no tab (the user chose so). Save the data file again, or reload the tab.
func (s *Server) version(slug string, m *store.Meta, rest string, v int, diff diffOf) string {
	if m == nil {
		return ""
	}
	// A diff's page is of its two versions: the key /diff told, which tells it apart from any other pair.
	if diff.from > 0 {
		if key := s.cfg.Store.PairKey(slug, m, diff.from, v); key != "" {
			return s.id + ".diff." + key
		}
		return ""
	}
	if v > 0 {
		if mark := s.cfg.Store.VersionMark(slug, m, v); mark != "" {
			return s.id + "." + mark
		}
		return ""
	}
	if !m.IsLink() {
		return s.id + "." + m.Source
	}
	file, ok := s.cfg.Store.File(slug, m, rest)
	if !ok {
		return ""
	}
	if rest == "" && m.IsData() {
		_, gen := s.now()
		return s.id + "." + strconv.Itoa(gen) + "." + files.Mark(file) + "." + m.UpdatedAt + "." + m.Theme
	}
	return s.id + "." + files.Mark(file)
}

// versionContent is the stored page's version v, or with diff the later version v marked with what changed from diff's.
func (s *Server) versionContent(c *i18n.Catalog, slug string, m *store.Meta, v int, diff diffOf) (served, error) {
	none := served{body: nil, typ: "", drawn: false}
	if diff.from == 0 {
		page, ok := s.cfg.Store.VersionPage(slug, m, v)
		if !ok {
			return none, errNoPage
		}
		return served{body: io.NopCloser(bytes.NewReader(page)), typ: htmlType, drawn: true}, nil
	}
	if s.cfg.Store.PairKey(slug, m, diff.from, v) != diff.key {
		return none, errNoPage
	}
	got, ok, err := s.compared(slug, m, diff.from, v, c)
	if err != nil {
		return none, err //nolint:wrapcheck // the library's words, as /diff tells them
	}
	if !ok {
		return none, errNoPage
	}
	return served{body: io.NopCloser(bytes.NewReader(got.page)), typ: htmlType, drawn: true}, nil
}

// content is what slug, whose meta.json is m, serves for rest ("" for the page itself): a stored page as it was
// drawn (of its version v, which version told is there, when v is not 0), a linked file as it is, a linked data file
// drawn now. A linked data file with mistakes (or a drawing that cannot be read) is its mistakes, its body the page
// of them in the language of c, drawn with what drawing returns. drawn tells a page floe drew, whose CSP cuts it
// off. errNoPage for none.
// LIMIT: no Range support. Add it if videos need seeking.
func (s *Server) content(
	ctx context.Context, c *i18n.Catalog, slug string, m *store.Meta, rest string, v int, diff diffOf,
	drawing func() store.Drawing, cut bool,
) (served, error) {
	none := served{body: nil, typ: "", drawn: false}
	if v > 0 {
		return s.versionContent(c, slug, m, v, diff)
	}
	file, ok := s.cfg.Store.File(slug, m, rest)
	if !ok {
		return none, errNoPage
	}
	if rest == "" && m.IsData() {
		page, err := store.DrawLink(ctx, drawing(), slug, m, file, cut)
		if err != nil {
			told := served{body: io.NopCloser(bytes.NewReader(mistakesPage(c, slug, err))), typ: htmlType, drawn: true}
			return told, err //nolint:wrapcheck // its mistakes, which the page of them tells
		}
		return served{body: io.NopCloser(bytes.NewReader(page)), typ: htmlType, drawn: true}, nil
	}
	f, _, err := files.Open(file)
	if err != nil {
		return none, errNoPage
	}
	typ := htmlType
	if rest != "" {
		typ = types[strings.ToLower(filepath.Ext(file))]
		if typ == "" {
			typ = "application/octet-stream"
		}
	}
	return served{body: f, typ: typ, drawn: !m.IsLink()}, nil
}

// versionParam is the version ?v= of q asks of the page whose meta.json is m, at rest: 0 for none, and false for one
// that cannot be a version's number. Only a stored page's own URL (rest "", which serves the page with ?raw only)
// reads it: under a link, ?v= is a file's own (style.css?v=3, against a cache), and a slug of no page asks none.
func versionParam(m *store.Meta, rest string, q url.Values) (int, bool) {
	if m == nil || m.IsLink() || rest != "" || !q.Has("v") {
		return 0, true
	}
	return versionNumber(q.Get("v"))
}

// diffOf is the earlier version a version is marked against, and the key of /diff that ties the two: none, from 0.
type diffOf struct {
	from int
	key  string
}

// noDiff is a page marked against no earlier version.
var noDiff = diffOf{from: 0, key: ""}

// diffParam is the earlier version ?from= of q asks to mark version v against, with its ?key=: none when q asks none,
// false for one that cannot be: not a number, not before v, or of no stored page's own URL.
func diffParam(m *store.Meta, rest string, v int, q url.Values) (diffOf, bool) {
	if !q.Has("from") {
		return noDiff, true
	}
	from, ok := versionNumber(q.Get("from"))
	if !ok || m == nil || m.IsLink() || rest != "" || from >= v {
		return noDiff, false
	}
	return diffOf{from: from, key: q.Get("key")}, true
}

// versionNumber reads raw as what can be a version's number: 1 or more, in plain digits. Whether there is such a
// version is the
// store's to say.
func versionNumber(raw string) (int, bool) {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || strconv.Itoa(n) != raw {
		return 0, false
	}
	return n, true
}

// served is what content serves: body, of the media type typ, drawn by floe or not.
type served struct {
	body  io.ReadCloser
	typ   string
	drawn bool
}

// pageHeaders sets the headers of what a page serves, in the sandbox: of a page floe drew (drawn), cut off but the
// reload script's asking, under the name the page was opened by, as the management API is on the same port.
func pageHeaders(w http.ResponseWriter, r *http.Request, drawn bool) {
	h := w.Header()
	csp := pageCSP
	if drawn {
		csp += "; " + draw.CutOff("http://"+r.Host+"/api/changed/")
	}
	h.Set("Content-Security-Policy", csp)
	h.Set("X-Content-Type-Options", "nosniff")
}

// look is a page served: its version and tab mark, its read mark, and what it is.
type look struct {
	version string
	read    *Read
	got     served
	v       int
	diff    diffOf
}

// lookAt is the page of slug that r asks for, rest under it and q its query, as the store is now: errNoPage when there
// is none, which may be that a publish or rm came between what it read.
func (s *Server) lookAt(r *http.Request, slug, rest string, q url.Values) (look, error) {
	var l look
	m := s.cfg.Store.ReadMeta(slug)
	var ok bool
	if l.v, ok = versionParam(m, rest, q); m == nil || !ok {
		return l, errNoPage
	}
	if l.diff, ok = diffParam(m, rest, l.v, q); !ok {
		return l, errNoPage
	}
	l.version = s.version(slug, m, rest, l.v, l.diff)
	if l.v > 0 && l.version == "" {
		return l, errNoPage
	}
	// A diff is not read: opening it marks nothing read, nor takes a mark back.
	if rest == "" && l.diff.from == 0 {
		if mark, ok := s.cfg.Store.ReadMark(slug, m, l.v); ok {
			l.read = &Read{N: mark.N, At: mark.At}
		}
	}
	// Of the last look, as the version is: one changed since reloads the tab.
	now := func() store.Drawing { d, _ := s.now(); return d }
	var err error
	l.got, err = s.content(r.Context(), catalog(r), slug, m, rest, l.v, l.diff, now, false)
	return l, err
}

// servePage answers /a/{slug}/{rest...}. The page URL itself is the frame (the management page with the page's
// header), whose iframe loads the page from ?raw; a missing page gets the frame with 404, which shows the way back.
// A folder's page at file is framed at ?file=, its iframe loading file under the folder; a folder's URL itself
// leads to the list with the folder open.
// ?raw and the files under a link's directory are the page and its files, ?raw&v=<n> a stored page's version n. Its
// version, and of a stored page the version it tells its frame it served, are taken from the meta.json
// its content is served by, before the content: a change in between costs one extra reload, not a miss. A stored
// page whose copy a publish removed after its meta.json was read is read once more.
func (s *Server) servePage(w http.ResponseWriter, r *http.Request) {
	slug, rest := r.PathValue("slug"), r.PathValue("rest")
	q := r.URL.Query()
	if rest == "" && !q.Has("raw") {
		s.frame(w, r, slug)
		return
	}
	var l look
	err := errNoPage
	for try := 0; try < 2 && errors.Is(err, errNoPage); try++ {
		l, err = s.lookAt(r, slug, rest, q)
	}
	got := l.got
	if errors.Is(err, errNoPage) && rest == "" && q.Has("from") {
		diffNotFound(w, r)
		return
	}
	if errors.Is(err, errNoPage) {
		notFound(w)
		return
	}
	if got.body == nil {
		refuse(w, r, err)
		return
	}
	defer got.body.Close() //nolint:errcheck // read-only
	// Assets are sandboxed too: an SVG or HTML opened directly must not run in this origin.
	pageHeaders(w, r, got.drawn)
	tail := ""
	if got.typ == htmlType {
		tail = servedScript(slug, rest, l.version, l.v, l.read, got.drawn, l.diff)
	}
	stream(w, got.typ, got.body, tail)
}

// diffNotFound answers a diff's page that is not there, as when a publish changed its pair's key between /diff and
// the page: it tells the diff, as a diff's page whose versions changed does, which reads what changed again.
func diffNotFound(w http.ResponseWriter, r *http.Request) {
	script, err := page.Script("() => { "+tellChanged+"; }", nil)
	if err != nil {
		notFound(w)
		return
	}
	pageHeaders(w, r, false)
	sendBytes(w, http.StatusNotFound, htmlType, []byte("<!doctype html><title>not found</title>not found"+script))
}

// frame answers the frame of slug, 404 when there is no page to frame. A folder has no page of its own: its URL is the
// list with it open, where publish's URL leads. What ?v= asks is told in the frame (askedVersion), which reads no
// version itself.
func (s *Server) frame(w http.ResponseWriter, r *http.Request, slug string) {
	status, version := http.StatusNotFound, ""
	if m := s.cfg.Store.ReadMeta(slug); m != nil {
		file := r.URL.Query().Get("file")
		if m.Folder && file == "" {
			to := "/?kind=folder&open=" + url.QueryEscape(slug)
			if m.Archived {
				to += "&view=archived"
			}
			http.Redirect(w, r, to, http.StatusSeeOther)
			return
		}
		if _, ok := s.cfg.Store.File(slug, m, file); ok && (file == "" || m.Folder) {
			status, version = http.StatusOK, s.askedVersion(slug, m, r.URL.Query())
		}
	}
	sendUI(w, r, status, ui.Frame, slug, version)
}

// askedVersion is what ?v= of q asks of the page of slug, whose meta.json is m: "" for nothing, the version's number,
// "0" for the latest, which is the page itself, and "gone" for what is no version of it.
func (s *Server) askedVersion(slug string, m *store.Meta, q url.Values) string {
	v, ok := versionParam(m, "", q)
	switch {
	case !ok || (v > 0 && s.cfg.Store.VersionMark(slug, m, v) == ""):
		return "gone"
	case v == 0:
		return ""
	case v == m.LastNumber():
		return "0"
	default:
		return strconv.Itoa(v)
	}
}

// download answers the page of slug as a file, as it was linked or drawn, a page floe drew with its CSP in it
// (CutOff when drawn now, draw.CutOffPage when stored), as no header goes with a file: never the page of a linked
// data file's mistakes, which are refused. ?v= asks a version of a stored page, as of its page.
// LIMIT: the management page's download is a link, so a page refused here (read again, past the parser's depth) shows
// no reason on the screen; send it through fetch if such pages come to be written.
func (s *Server) download(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	m := s.cfg.Store.ReadMeta(slug)
	if m == nil {
		notFound(w)
		return
	}
	v, ok := versionParam(m, "", r.URL.Query())
	if !ok {
		notFound(w)
		return
	}
	// A file kept is not mended by the watch: of what the directories hold now.
	got, err := s.content(r.Context(), catalog(r), slug, m, "", v, noDiff, s.latest, true)
	switch {
	case errors.Is(err, errNoPage):
		notFound(w)
		return
	case err != nil:
		_ = got.body.Close() //nolint:errcheck // read-only
		refuse(w, r, err)
		return
	}
	defer got.body.Close() //nolint:errcheck // read-only
	body := io.Reader(got.body)
	// A linked data file was drawn with its CSP just now; a stored page was drawn when it was published.
	if !m.IsLink() {
		page, err := io.ReadAll(got.body)
		if err == nil {
			page, err = draw.CutOffPage(page)
		}
		if err != nil {
			refuse(w, r, err)
			return
		}
		body = bytes.NewReader(page)
	}
	w.Header().Set("Content-Disposition", `attachment; filename="`+downloadName(slug, v)+`"`)
	stream(w, htmlType, body, "")
}

// downloadName is the name of the file of slug, of its version v when that is not 0: another name for other words.
func downloadName(slug string, v int) string {
	if v == 0 {
		return slug + ".html"
	}
	return slug + "-v" + strconv.Itoa(v) + ".html"
}

// stream sends f as it is, with tail after it. A read error after the header has gone out can only cut the
// response short.
func stream(w http.ResponseWriter, contentType string, f io.Reader, tail string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, f); err != nil {
		return
	}
	//nolint:errcheck,gosec // the client hung up; G705: tail is the script floe builds
	_, _ = io.WriteString(w, tail)
}

// leaveFrame runs in a page inside the frame. Links to other sites open in a new tab: most sites
// refuse to be framed, and the sandbox forbids _top and _parent. Links to a frame URL of this server
// (/ and /a/<slug>/) tell the frame to move the whole tab, instead of nesting a frame in the iframe;
// but one to a part (#…, # alone too) of this page's own frame URL is a link to a part of the page, which the
// browser follows in the page as it does #… alone: a move to another part adds to the history, one to
// the same part scrolls there again. It is written whole, as a <base> of the page would take #… elsewhere.
// In the sandbox location.origin is "null", so hosts are compared. A page can shadow open, URL, self
// and the like with top-level declarations, so everything but window, top and location comes through
// window; top cannot be replaced, as parent can (var parent = …).
// The part of the page it is at (#…) is told to the frame, which writes it into its own URL: when it
// loads, as Back may load it again at another, and on a move to another part.
// LIMIT: a part set by history.pushState or replaceState fires no hashchange and is not told; watch them if needed.
// LIMIT: a frame framed itself (VS Code's Simple Browser) is not the top and is told nothing; mend it if needed.
const leaveFrame = "if (top !== window) window.addEventListener('click', (e) => {" +
	"const a = e.target.closest?.('a[href]');" +
	"if (!a || e.defaultPrevented || e.button || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;" +
	"if (!['', '_self', '_parent', '_top'].includes(a.target)) return;" +
	"const u = new window.URL(a.href, location.href);" +
	"if (!/^https?:$/.test(u.protocol)) return;" +
	"if (u.host !== location.host) { e.preventDefault(); window.open(u.href, '_blank', 'noopener'); return; }" +
	"if (!/^\\/(a\\/[^/]+\\/?)?$/.test(u.pathname) || u.searchParams.has('raw')) return;" +
	"e.preventDefault();" +
	"if (u.href.includes('#') && !u.search && u.pathname.replace(/\\/?$/, '/') === location.pathname) {" +
	"location.href = location.pathname + location.search + (u.hash || '#'); return; }" +
	"top.postMessage({ pageOpen: u.pathname + u.search + u.hash }, " +
	"location.protocol + '//' + location.host);});" +
	"if (top !== window) { const tell = () => top.postMessage(" +
	"{ pageHash: location.hash, pagePath: location.pathname }, location.protocol + '//' + location.host);" +
	"tell(); window.addEventListener('hashchange', tell); }"

// tellRead tells the frame the version of a stored page it was served, read as soon as it is loaded. It goes to parent,
// the frame the iframe is in even when that is framed itself (VS Code's Simple Browser), of this origin only, so that a
// site that frames ?raw is told nothing. The frame takes it from its own iframe, at the URL it opened.
// LIMIT: a page counts as read as soon as it is loaded, read or not. Wait for a look at it if that comes to mislead.
// LIMIT: a page that replaces window.parent tells nothing, and a page framed can claim any version of its own, or a
// value of the right shape the server refuses (n: 1e30), which shows its frame a mistake each time: only its own unread
// and its own frame suffer from what the sandbox lets it do.
func tellRead(read *Read) string {
	if read == nil {
		return ""
	}
	// Marshal writes no < or >: it stays within the script.
	lit, _ := json.Marshal(read) //nolint:errcheck // a number and a string always encode
	return "if (window.parent !== window) window.parent.postMessage({ pageServed: " + string(lit) +
		", pagePath: location.pathname }, location.protocol + '//' + location.host);"
}

// tellKeys hands the frame the keys pressed in the page that move on or open a modal, so that they work with the focus
// in it: no key that changes an entry, and not Escape, which would keep a dialog of the page from closing. A page floe
// did not draw hands over Ctrl+K (⌘K) alone, as it may use the letters itself without preventDefault (a coverage
// report's j and k). Nothing is taken until the frame says it takes them, of this origin, so that a page in another
// iframe keeps the browser's / and Ctrl+K. It listens on window, after the page's own. Shift is not looked at, as ? is
// typed with it on most keyboards; Ctrl+Shift+K has the key K. A field is the one to type in; a checkbox and a radio
// (the part tabs) are not. The page of a diff hands over n and p, which go through its places, in place of j, k and h.
// LIMIT: a field inside a shadow root is seen as its host, and hands the keys over.
// LIMIT: a page floe drew with a script of its own that takes these keys without preventDefault does both.
func tellKeys(drawn, diff bool) string {
	letters := "[]"
	switch {
	case diff:
		letters = "['n', 'p', 'd', '?', '/']"
	case drawn:
		letters = "['j', 'k', 'h', 'd', '?', '/']"
	}
	return "{const here = location.protocol + '//' + location.host; let wanted = false;" +
		"window.addEventListener('message', (e) => { if (e.source === window.parent && e.origin === here " +
		"&& e.data?.pageKeysWanted === true) wanted = true; });" +
		"window.addEventListener('keydown', (e) => {" +
		"if (!wanted || e.defaultPrevented || e.isComposing || e.keyCode === 229 || e.altKey) return;" +
		"const on = e.target;" +
		"if (on.closest?.('input:not([type=\"checkbox\"], [type=\"radio\"]), textarea, select') " +
		"|| on.isContentEditable || window.document.designMode === 'on') return;" +
		"const key = e.ctrlKey || e.metaKey ? (e.key === 'k' ? 'Ctrl+K' : '') : " +
		"(" + letters + ".includes(e.key) ? e.key : '');" +
		"if (!key) return; e.preventDefault(); window.parent.postMessage({ pageKey: key }, here); });}"
}

// askLit is the mark the question shown wears for askLitMS, which part asks lights, as the pane lights the card the
// page asks for (its LIT_MS).
const (
	askLit   = "data-floe-ask-lit"
	askLitMS = 700
)

// askIcon is the path of the answers' mark, in a box of 24, the management page's AnswerIcon's
const askIcon = "M20 15a2 2 0 0 1-2 2H8l-4 3.5V6a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2z"

// showAsk makes, in a page floe drew, the buttons of the questions the frame names (askMarks): one in each
// placeholder asks' part.html draws for a question to answer, of the answers' mark and its words, which tells the
// frame of the question pressed (askOpen) and is shown pressed while the frame's pane is open (askPane): only marked
// (data-floe-pane-open), not expanded, as it opens the pane at its card and never closes it. It brings
// the question the frame names into sight (askShow), opening each details around it and picking each tab it is in,
// by its radio as a press of the tab's title does, as a question in a closed details or a tab not picked has no box
// to scroll to, and marks it lit a moment (askLit). It takes the frame's word alone, of
// this origin, so that a page downloaded, drawn by floe render, opened alone or framed by another site shows no
// button. It reads no answer and writes none: the frame's pane does.
// LIMIT: the page's own script can make a button of its own and tell askOpen; the frame does no more than open its
// pane at a question it shows.
// It tells the frame the page is left (askLeft), not when the frame is kept with it (bfcache), which the frame does
// not tell the page again. LIMIT: the page's own script can stop askLeft and move the frame to another site, which is
// then told askMarks and askShow: the ids of the page's own questions alone.
// It also lets the reader choose a place to comment on while the frame says so (commentMarks): each box floe put a
// place on (data-floe-at) takes the focus, the one pointed at or focused wears an outline, and a press or Enter on it
// tells the frame its pointer (commentOpen) in place of what the press would do (a link, a part's tab); a press
// elsewhere does nothing. Escape tells the frame as one of its keys (pageKey), which ends the choosing. The place the
// pane writes on keeps a thicker outline (commentPicked), and the frame brings a place into sight as askShow does
// (commentShow), found by its attribute's value, never put into a selector. The outlines are of one blue whatever the
// theme, by a style the script adds at the frame's first word of comments, so that no other output has it.
// LIMIT: a part's own script that listens on window in the capture phase, before this one, still sees a press while
// choosing; none of floe's does. Mend it if a part's press comes to act while a place is chosen.
func showAsk(drawn bool) string {
	if !drawn {
		return ""
	}
	return "{const here = location.protocol + '//' + location.host; let lit = null, unlit = 0;" +
		"const d = window.document;" +
		// show brings el into sight, opening each details around it and picking each tab it is in, and lights it by mark
		"const show = (el, mark) => { for (let e = el.parentElement; e; e = e.parentElement) {" +
		"if (e.localName === 'details') e.open = true;" +
		"const tab = e.previousElementSibling;" +
		"if (e.parentElement?.getAttribute('data-floe-part') === 'tabs' && tab?.localName === 'label') " +
		"for (const r of tab.querySelectorAll('input[type=radio]')) r.checked = true; }" +
		"el.scrollIntoView({ block: 'start' });" +
		"lit?.removeAttribute('" + askLit + "'); lit?.removeAttribute('" + commentLit + "'); window.clearTimeout(unlit);" +
		"lit = el; el.setAttribute(mark, '');" +
		"unlit = window.setTimeout(() => el.removeAttribute(mark), " + strconv.Itoa(askLitMS) + "); };" +
		"const places = () => d.querySelectorAll('[" + placeAt + "]');" +
		"const place = (p) => typeof p === 'string' ? " +
		"[...places()].find((e) => e.getAttribute('" + placeAt + "') === p) ?? null : null;" +
		"const style = d.createElement('style'); style.textContent = " + commentStyle + ";" +
		"let choosing = false, pointed = null, picked = null;" +
		"const point = (el) => { pointed?.removeAttribute('" + commentPointed + "'); pointed = el;" +
		"el?.setAttribute('" + commentPointed + "', ''); };" +
		"const boxOf = (t) => t?.closest?.('[" + placeAt + "]') ?? null;" +
		"const choose = (on) => { if (on === choosing) return; choosing = on; if (!on) point(null);" +
		"d.documentElement.toggleAttribute('" + commentChoosing + "', on);" +
		"for (const b of places()) {" +
		"if (on && !b.hasAttribute('tabindex')) { b.tabIndex = 0; b.setAttribute('" + commentTab + "', ''); }" +
		"else if (!on && b.hasAttribute('" + commentTab + "')) { b.removeAttribute('tabindex');" +
		"b.removeAttribute('" + commentTab + "'); } } };" +
		"const stop = (e) => { e.preventDefault(); e.stopImmediatePropagation(); };" +
		"const opened = (e, b) => { stop(e);" +
		"window.parent.postMessage({ commentOpen: b.getAttribute('" + placeAt + "'), " +
		"pagePath: location.pathname }, here); };" +
		"window.addEventListener('click', (e) => { if (!choosing) return; const b = boxOf(e.target);" +
		"if (b) opened(e, b); else stop(e); }, true);" +
		"window.addEventListener('keydown', (e) => { if (!choosing || e.isComposing) return;" +
		"if (e.key === 'Escape') { stop(e); window.parent.postMessage({ pageKey: 'Escape' }, here); }" +
		"else if (e.key === 'Enter' && e.target.hasAttribute?.('" + placeAt + "')) opened(e, e.target); }, true);" +
		"window.addEventListener('pointerover', (e) => { if (choosing) point(boxOf(e.target)); });" +
		"window.addEventListener('focusin', (e) => { if (choosing) point(boxOf(e.target)); });" +
		"window.addEventListener('message', (e) => {" +
		"if (window.parent === window || e.source !== window.parent || e.origin !== here) return;" +
		"const marks = e.data?.askMarks;" +
		"if (window.Array.isArray(marks)) for (const at of d.querySelectorAll('[data-floe-ask-open]')) {" +
		"const id = at.getAttribute('data-floe-ask-open');" +
		"if (!marks.includes(id) || at.firstChild) continue;" +
		"const b = d.createElement('button'); b.type = 'button';" +
		"const svg = d.createElementNS('http://www.w3.org/2000/svg', 'svg');" +
		"for (const [k, v] of [['viewBox', '0 0 24 24'], ['width', '1.1em'], ['height', '1.1em'], ['fill', 'none'], " +
		"['stroke', 'currentColor'], ['stroke-width', '1.8'], ['stroke-linecap', 'round'], ['stroke-linejoin', 'round'], " +
		"['aria-hidden', 'true']]) svg.setAttribute(k, v);" +
		"const path = d.createElementNS('http://www.w3.org/2000/svg', 'path');" +
		"path.setAttribute('d', '" + askIcon + "'); svg.append(path);" +
		"b.append(svg, at.getAttribute('data-floe-ask-label'));" +
		"b.addEventListener('click', () => window.parent.postMessage({ askOpen: id, pagePath: location.pathname }, here));" +
		"at.append(b); }" +
		"const pane = e.data?.askPane;" +
		"if (typeof pane === 'boolean') for (const b of d.querySelectorAll('[data-floe-ask-open] > button')) " +
		"b.toggleAttribute('data-floe-pane-open', pane);" +
		"const q = typeof e.data?.askShow === 'string' ? d.getElementById('ask:' + e.data.askShow) : null;" +
		"if (q) show(q, '" + askLit + "');" +
		"const marked = e.data?.commentMarks, pick = e.data?.commentPicked, shown = e.data?.commentShow;" +
		"if (marked === undefined && pick === undefined && shown === undefined) return;" +
		"if (!style.isConnected) (d.head ?? d.documentElement).append(style);" +
		"if (typeof marked === 'boolean') choose(marked);" +
		"if (pick !== undefined) { picked?.removeAttribute('" + commentPicked + "'); picked = place(pick);" +
		"picked?.setAttribute('" + commentPicked + "', ''); }" +
		"const at = place(shown); if (at) show(at, '" + commentLit + "');" +
		"});" +
		"if (window.parent !== window) window.addEventListener('pagehide', (e) => { if (!e.persisted) " +
		"window.parent.postMessage({ askLeft: true, pagePath: location.pathname }, here); });}"
}

// placeAt is the attribute of a place of the page, the pointer of its value in the data file (draw's spotAt).
const placeAt = "data-floe-at"

// The marks showAsk puts while comments are written: on the page's root while a place is chosen, on the box pointed
// at, on each box it gave the focus to, on the place the pane writes on, and on the place shown a moment.
const (
	commentChoosing = "data-floe-choosing"
	commentPointed  = "data-floe-at-pointed"
	commentTab      = "data-floe-at-tab"
	commentPicked   = "data-floe-at-picked"
	commentLit      = "data-floe-at-lit"
)

// commentStyle is the style of commentChoosing and the boxes' marks, as a script's string: one blue (the outline of
// the place) on any theme, outlines alone so that no part's ground or shadow changes, and !important over a theme's
// own outline of a focused box.
const commentStyle = "'[" + commentChoosing + "] [" + placeAt + "] { cursor: pointer; }" +
	" [" + commentPointed + "], [" + commentLit + "] {" +
	" outline: 2px solid #3a78f0 !important; outline-offset: 2px !important; }" +
	" [" + commentPicked + "] { outline: 3px solid #3a78f0 !important; outline-offset: 2px !important; }'"

// askEvery is how often a page shown asks whether it changed: about as often as the drawing is watched, and set
// apart from it so that the page's asking does not follow a test's shorter watching.
const askEvery = time.Second

// tellChanged tells the frame of a diff that its page's versions changed, from the page at the path it was given.
const tellChanged = "window.parent.postMessage({ pageChanged: true, pagePath: location.pathname }, " +
	"location.protocol + '//' + location.host)"

// servedScript is appended to a served page only: it reloads the open tab when the page changes (a publish, a
// rebuild, a linked file saved), and handles links inside the frame. The page holds no connection to the server,
// as Chrome opens six at most to one server and an open tab holding one would make the next pages wait: while it is
// shown, it asks every askEvery whether the version it was served from (since) is still the page's, each ask cut off
// after 5 s so that one left hanging (a connection half open after sleep) does not stop the asking, and once more
// when it is shown again. A tab not shown asks nothing, and reloads when shown.
// A version v of a stored page (0 for none) asks of that version. read is what it tells the frame it served (tellRead).
// drawn tells a page floe drew (tellKeys, showAsk).
// LIMIT: that a tab not shown asks nothing is not checked in a browser: headless Chrome showed no tab hidden. Were it
// broken, a tab not shown asks every second, holding nothing.
func servedScript(slug, rest, version string, v int, read *Read, drawn bool, diff diffOf) string {
	u := "/api/changed/" + slug
	if rest != "" {
		parts := strings.Split(rest, "/")
		for i, p := range parts {
			parts[i] = url.PathEscape(p)
		}
		u += "/" + strings.Join(parts, "/")
	}
	u += "?since=" + url.QueryEscape(version)
	if v > 0 {
		u += "&v=" + strconv.Itoa(v)
	}
	// A diff's page, its versions changed, tells the diff, which reads what changed again and the pages with it: it
	// does not load itself again with a key no longer theirs.
	again := "location.reload();"
	if diff.from > 0 {
		u += "&from=" + strconv.Itoa(diff.from)
		again = tellChanged + ";"
	}
	lit, _ := json.Marshal(u) //nolint:errcheck // a string always encodes
	// What a page could shadow is read through window, as in leaveFrame. busy stays set once reloading.
	return "\n<script>{const u = " + string(lit) + "; let busy = false;" +
		"const look = async () => { if (busy || window.document.hidden) return; busy = true;" +
		"try { const r = await window.fetch(u, { cache: 'no-store', signal: window.AbortSignal.timeout(5000) });" +
		"if ((await r.text()) === 'changed') { " + again + " return; } } catch {}" +
		"busy = false; };" +
		"window.setInterval(look, " + strconv.FormatInt(askEvery.Milliseconds(), 10) + ");" +
		"window.document.addEventListener('visibilitychange', look); look();" +
		leaveFrame + tellRead(read) + tellKeys(drawn, diff.from > 0) + showAsk(drawn && diff.from == 0) + "}</script>\n"
}

// changed answers whether the page of slug (of rest under a link) is no longer of the version since: "changed" or
// "same". Pages ask from the sandbox (Origin null), so CORS opens to null only; any sandboxed iframe of another site
// can claim null too, so it says nothing but that. No page is "changed" whatever since is: a version holds this
// server's id, new each start, so "same" comes only to a page served, and whether a slug is there is not told. It
// compares versions, and draws nothing.
func (s *Server) changed(w http.ResponseWriter, r *http.Request) {
	slug, rest := r.PathValue("slug"), r.PathValue("rest")
	if !store.ValidSlug(slug) {
		notFound(w)
		return
	}
	answer := "same"
	q := r.URL.Query()
	m := s.cfg.Store.ReadMeta(slug)
	v, ok := versionParam(m, rest, q)
	diff, diffOK := diffParam(m, rest, v, q)
	if !ok || !diffOK {
		answer = "changed"
	} else if version := s.version(slug, m, rest, v, diff); version == "" || version != q.Get("since") {
		answer = "changed"
	}
	h := w.Header()
	h.Set("Content-Type", "text/plain; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Access-Control-Allow-Origin", "null")
	_, _ = io.WriteString(w, answer) //nolint:errcheck // the page asks again
}

// mistakes is the page shown for a linked data file with mistakes, in the reader's language.
var mistakes = template.Must(template.New("mistakes").Parse(`<!doctype html>
<html lang="{{.Lang}}">
<head><meta charset="utf-8"><title>{{.Slug}}</title>
<style>
:root { --fg: #1f2328; --bg: #fff; --bad: #b42318; }
body { margin: 2rem; font: 15px/1.6 system-ui, sans-serif; color: var(--fg); background: var(--bg); }
h1 { font-size: 1.25rem; color: var(--bad); }
pre { white-space: pre-wrap; overflow-wrap: anywhere; font: 13px/1.6 ui-monospace, monospace; }
</style></head>
<body><h1>{{.Head}}</h1><p>{{.Lead}}</p><pre>{{.Mistakes}}</pre></body>
</html>
`))

// mistakesPage words err, the mistakes of the linked data file of slug, in the language of c: they are put right
// by saving it.
func mistakesPage(c *i18n.Catalog, slug string, err error) []byte {
	var b bytes.Buffer
	//nolint:errcheck // a buffer takes every write, and the fields are text
	_ = mistakes.Execute(&b, map[string]string{
		"Lang": string(c.Lang()), "Slug": slug, "Head": c.Msg("server_mistakes_head"),
		"Lead": c.Msg("server_mistakes_lead"), "Mistakes": usererr.Tell(c, err).Render(""),
	})
	return b.Bytes()
}
