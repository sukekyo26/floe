// Package draw draws a page of a data file with its template and the parts its schema names, checks the page
// drawn for what floe puts into it, and puts in the page's styles and its headings' ids. It returns HTML alone:
// where a page is kept, and its CSP, are its caller's.
package draw

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"slices"
	"strings"
	ttemplate "text/template"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"floe/internal/ask"
	"floe/internal/diagram"
	"floe/internal/doc"
	"floe/internal/kit"
	"floe/internal/page"
	"floe/internal/schema"
	"floe/internal/textpos"
	"floe/internal/usererr"
	"floe/internal/yamlpos"
	"floe/internal/zoom"
)

// Page draws d, checked, with t of k in the theme named so, as a page titled title, calc the values of t's
// computed.yaml (nil for none), the images it names read from images (nil for none), named imagesDir ("" for the
// data file's directory) when they cannot be opened, each item naming one told to imageAt (nil for none), its
// diagrams' icons looked up in icons (nil for the built-in sets alone): each part and item of a format from the
// inner ones out, then page.html. The mistakes of the items are told together, a part holding one that failed
// left undrawn. It checks the page drawn, its items of format html first (items.check),
// and returns it as the parser read it, with its styles in its head and its headings given ids, when cut with the
// CSP of a page opened without the headers (withCutOff) too, written anew, the warnings of its items, and the
// questions it asks (an item of asks with an id each), refusing an id written twice. With spots, each item drawn in
// a box of its own has its pointer put on the box (spotted), and the places of the page are returned too.
func Page(
	k *kit.Kit, t *kit.Template, theme string, d *doc.Data, calc map[string]any, title string,
	images fs.FS, imagesDir string, imageAt func(name string, line, column int), icons diagram.Icons, cut, spots bool,
) ([]byte, []*usererr.Error, []ask.Question, []ask.Spot, error) {
	s := newItems(images, imagesDir, imageAt, icons)
	if spots {
		s.spots = map[string]ask.Spot{}
	}
	var found usererr.List
	var failed [][]string
	data, err := t.Schema().Walk(d.Values, func(it schema.Item, ready any) (any, error) {
		// Walk calls fn with the items a part holds before the part, so that what failed in it is known here; at
		// the part's own path are what its root is: a format (a part whose value is an image), or another part.
		if slices.ContainsFunc(failed, func(at []string) bool { return atOrUnder(at, it.At) }) {
			return nil, nil //nolint:nilnil // not drawn: the mistake of what it holds is told
		}
		drawn, err := drawItem(k, d, it, ready, s)
		if err != nil {
			failed = append(failed, it.At)
			return nil, found.Add(err)
		}
		return drawn, nil
	})
	if err != nil {
		return nil, nil, nil, nil, err //nolint:wrapcheck // floe's failure
	}
	questions := s.questions(d, &found)
	if found != nil {
		return nil, nil, nil, nil, found.Sorted().Err()
	}
	page, err := t.Page(d.Lang)
	if err != nil {
		return nil, nil, nil, nil, err //nolint:wrapcheck // floe's failure, which says what failed
	}
	page.Funcs(template.FuncMap{"place": s.place(d)})
	var b bytes.Buffer
	if err = page.Execute(&b, map[string]any{"Title": title, "Lang": d.Lang, "Data": data, "Calc": calc}); err != nil {
		return nil, nil, nil, nil, s.pageMistakes(t, err)
	}
	tree, named, err := readPage(k, d, s, b.Bytes())
	if err != nil {
		return nil, nil, nil, nil, err
	}
	sheets, err := pageStyle(k, theme, named, t.CSS())
	if err != nil {
		return nil, nil, nil, nil, err
	}
	numberAsks(tree, questions)
	places := s.spotsIn(tree)
	withStyles(tree, sheets)
	if err = withZoom(tree); err != nil {
		return nil, nil, nil, nil, err
	}
	withHeadingIDs(tree)
	if cut {
		withCutOff(tree)
	}
	// LIMIT: Render writes no form's pointer: a <form> ended in a <div> or a <table> it opened, read again, owns
	// other inputs, or drops a nested one. Write the forms apart if a template comes to rely on them (the CSP's
	// form-action 'none' sends none anyway).
	out, err := writePage(d.File, tree)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return out, s.warnings, questions, places, nil
}

// parsePage reads src, a page of file ("" for one kept without a name), as a browser does. The parser refuses a page
// past its depth, so what x/net/html says is a mistake of the page, in its words, at the file alone: Markdown, an item,
// a part or page.html may each have gone that deep.
func parsePage(file string, src []byte) (*html.Node, error) {
	return parseFrom(file, bytes.NewReader(src))
}

// parseFrom is parsePage, reading the page from r.
func parseFrom(file string, r io.Reader) (*html.Node, error) {
	tree, err := html.Parse(r)
	if err != nil {
		return nil, usererr.LibraryAt(file, 0, 0, err.Error())
	}
	return tree, nil
}

// writePage writes tree, a page of file ("" for one kept without a name), told as parsePage tells. The page itself can
// fail to be written, as an <svg> with a <col> that holds something.
// LIMIT: Render's other errors (an ErrorNode, an unknown node type, a doctype of both quotes) would be floe's own
// mistake, told as the page's: the parser makes none of them, and floe adds only elements and text. Tell them apart
// if floe comes to make other nodes.
func writePage(file string, tree *html.Node) ([]byte, error) {
	var out bytes.Buffer
	if err := html.Render(&out, tree); err != nil {
		return nil, usererr.LibraryAt(file, 0, 0, err.Error())
	}
	return out.Bytes(), nil
}

// readPage reads src, the page drawn from d with the items s, as a browser does, checks its items of format
// html, then, their marks taken out, the page, and returns the page read and what it names. The page an item
// changed is not checked: what it holds would be told by what the item did.
func readPage(k *kit.Kit, d *doc.Data, s *items, src []byte) (*html.Node, named, error) {
	end := s.secret + "end"
	// The mark is read after src, not appended to it: a copy of a page near tmpl.MaxPage takes memory guard.Limit
	// lacks (S585).
	marked := func() io.Reader { return io.MultiReader(bytes.NewReader(src), strings.NewReader("<!--"+end+"-->")) }
	tree, err := parseFrom(d.File, marked())
	if err != nil {
		return nil, named{}, err
	}
	// A page cut short, its end mark read as a comment, is checked no further: an item's marks past the cut are
	// gone, and would tell it changed. Else an item that ate the mark (a tag it left open) is told at it, and a
	// page cut with no item to blame is told cut.
	cut := !cutEnd(tree, end)
	if cut && tokenized(marked(), end) {
		return nil, named{}, yamlpos.New(d.File, d.Where["template"], "draw_page_cut")
	}
	if err = s.check(k, d, tree); err != nil {
		return nil, named{}, err
	}
	if cut {
		return nil, named{}, yamlpos.New(d.File, d.Where["template"], "draw_page_cut")
	}
	s.unmark(tree)
	n, err := checkPage(k, d, tree)
	return tree, n, err
}

// cutEnd takes end, the text of the comment put after the page drawn, out of tree, and reports whether it was
// there: as the comment, or in a text the page ended in (one of an element html/template does not follow, as
// xmp or plaintext, or svg's CDATA).
// x/net/html leaves out the rest of a page past a <template> in an <svg> or a <math> (ignoreTheRemainingTokens in
// parse.go).
// LIMIT: tells neither where the page was cut nor what wrote it; drop when x/net/html reads such a page whole.
func cutEnd(tree *html.Node, end string) bool {
	for n := range tree.Descendants() {
		switch {
		case n.Type == html.CommentNode && n.Data == end:
			n.Parent.RemoveChild(n)
			return true
		case (n.Type == html.CommentNode || n.Type == html.TextNode) && strings.Contains(n.Data, end):
			n.Data = strings.Replace(strings.Replace(n.Data, "<!--"+end+"-->", "", 1), end, "", 1)
			return true
		}
	}
	return false
}

// tokenized reports whether the tokenizer, read alone, takes end, at the end of r, as a comment of its own:
// only to choose whom to tell of a page without the mark, the page or an item that ate it.
// LIMIT: past a cut, a page ending in an open raw text (xmp) blames an item, or the wrong fix; rework if real.
func tokenized(r io.Reader, end string) bool {
	z := html.NewTokenizer(r)
	for {
		switch z.Next() {
		case html.ErrorToken:
			return false
		case html.CommentToken:
			if string(z.Text()) == end {
				return true
			}
		default:
		}
	}
}

// withStyles puts a <style> of each of sheets at the end of the head of tree, which the parser always makes.
func withStyles(tree *html.Node, sheets []string) {
	head := page.First(tree, atom.Head)
	for _, sheet := range sheets {
		style := node(html.ElementNode, atom.Style, "style")
		style.AppendChild(node(html.TextNode, 0, sheet))
		head.AppendChild(style)
		head.AppendChild(node(html.TextNode, 0, "\n"))
	}
}

// withZoom puts the script that zooms at the end of the body of tree, once, when tree holds a frame (zoom.Frame),
// wherever it was written: page.html, a part or an item of format html. A page of no body (a frameset) draws no
// frame, and gets none.
// LIMIT: the class is matched as written; a quirks page (no doctype) whose frame is written Floe-Zoom gets the CSS,
// which the browser matches in any case there, but no script. Match it so if such pages come.
func withZoom(tree *html.Node) error {
	body := page.First(tree, atom.Body)
	if body == nil {
		return nil
	}
	for n := range tree.Descendants() {
		if n.Type != html.ElementNode || !page.HasClass(n, zoom.Frame) {
			continue
		}
		script, err := zoom.Script()
		if err != nil {
			return fmt.Errorf("draw: the script that zooms: %w", err)
		}
		nodes, err := html.ParseFragment(strings.NewReader(string(script)), body)
		if err != nil {
			return fmt.Errorf("draw: the script that zooms: %w", err)
		}
		for _, s := range nodes {
			body.AppendChild(s)
		}
		return nil
	}
	return nil
}

// node returns a node of the type typ, of no namespace and with no attributes, to put in a tree.
func node(typ html.NodeType, a atom.Atom, data string) *html.Node {
	return &html.Node{
		Parent: nil, FirstChild: nil, LastChild: nil, PrevSibling: nil, NextSibling: nil,
		Type: typ, DataAtom: a, Data: data, Namespace: "", Attr: nil,
	}
}

// atOrUnder reports whether the path at is the path of, or under it.
func atOrUnder(at, of []string) bool {
	return len(at) >= len(of) && slices.Equal(at[:len(of)], of)
}

// pageMistakes returns the mistakes err of executing the page.html of t: one of a file of its own (an asset
// that cannot be read) told there; one of page.html, or of no file, at its line and column in it; or floe's
// failure.
func (s *items) pageMistakes(t *kit.Template, err error) error {
	mistakes, line, column, failed := executed(err, "page.html", t.File("page.html"), t.PageSource())
	if failed != nil {
		return failed
	}
	for i, e := range mistakes {
		e.Args = s.plainArgs(e.Args)
		if e.File() != "" && e.File() != t.File("page.html") {
			continue
		}
		mistakes[i] = e.PlacedAt(t.File("page.html"), line, column)
	}
	return mistakes.Err()
}

// drawItem draws it, an item of d, ready as Walk made it: a part's by its part.html (drawPart), a fence in a text
// part noted as a warning in s; one of a format
// of floe's from its text, refused at the item for another value: markdown as markdown draws it, html marked for
// s to check in the page drawn, an image as the data URI of the file it names, read by s.
func drawItem(k *kit.Kit, d *doc.Data, it schema.Item, ready any, s *items) (any, error) {
	if it.Part != "" {
		var err error
		if ready, err = s.noteParts(k, d, it, ready); err != nil {
			return nil, err
		}
		if text, ok := it.Value.(string); ok && it.Part == kit.TextPart {
			if line := kit.Fenced(text); line > 0 {
				s.warnings = append(s.warnings, yamlpos.New(d.File, d.PosOf(it.At), "draw_text_fence", line))
			}
		}
		return drawPart(k, d, it, ready, s)
	}
	text, ok := it.Value.(string)
	if !ok {
		// A schema of one's own may not say "type": "string".
		return nil, yamlpos.New(d.File, d.PosOf(it.At), "draw_not_text", it.Format)
	}
	switch it.Format {
	case "markdown":
		write := kit.Markdown
		if it.InPart {
			write = kit.MarkdownFlow
		}
		drawn, err := write(text)
		if err != nil {
			return nil, err //nolint:wrapcheck // goldmark fails only to write, and a buffer does not
		}
		return s.spotted(d, it, drawn), nil
	case "html":
		return s.marked(it.At, text), nil
	case "image":
		pos := d.PosOf(it.At)
		uri, err := s.image(d, text, pos)
		var e *usererr.Error
		if errors.As(err, &e) && e.File() == "" {
			// A mistake of the image is the item's, at each item naming it; a directory that cannot be opened is
			// told at it, once.
			return nil, e.PlacedAt(d.File, pos.Line, pos.Column)
		}
		return uri, err
	}
	return nil, fmt.Errorf("draw: no format %s of floe's", it.Format) //nolint:err113 // floe's own mistake
}

// drawPart draws it, an item of d of a part, ready as Walk made it, by the part's part.html in d's language, its
// function diagram drawing the part's value as written, its place on its box (spotted).
func drawPart(k *kit.Kit, d *doc.Data, it schema.Item, ready any, s *items) (template.HTML, error) {
	p, ok := k.Part(it.Part)
	if !ok {
		return "", fmt.Errorf("draw: no part %s, which the schema was compiled with", it.Part) //nolint:err113 // floe's
	}
	page, err := p.Page(d.Lang)
	if err != nil {
		return "", err //nolint:wrapcheck // floe's failure, which says what failed
	}
	// The functions that read the part's value read ready, as part.html's . is, their mistakes at its root; written
	// and diagram the value written (Walk's ready holds the keys a schema declares and the value leaves out, as nil:
	// not the spec written). What diagram draws with (the page's language, the icons, the diagram's number in the
	// page) is the page's.
	page.Funcs(kit.BoundFuncs(ready, it.Value, s.diagramOf(d, it)))
	var b bytes.Buffer
	if err := page.Execute(&b, ready); err != nil {
		mistakes, line, column, failed := executed(err, "part.html", p.File("part.html"), p.PageSource())
		if failed != nil {
			return "", failed
		}
		for i, e := range mistakes {
			e.Args = s.plainArgs(e.Args)
			if e.File() == p.File("part.html") && line > 0 {
				// One part.html tells of itself (a word its words.yaml has not, text/template's mistake of running
				// it): at its line and column, told once whatever uses the part.
				// LIMIT: a mistake a value brings (ranging over text, an index out of range), of floe's parts too, is
				// told at part.html, not the value; the part's schema giving the value its shape has it told at the
				// item. Tell both if one misleads.
				mistakes[i] = e.PlacedAt(e.File(), line, column)
			}
		}
		// The rest are at the value drawn: a function refusing it, or text/template's mistake that says not where in
		// part.html it is; a function's mistakes at a JSON pointer are at one from the root of the part's value.
		return "", d.PlaceItem(it.At, mistakes) //nolint:wrapcheck // mistakes placed
	}
	return s.spotted(d, it, template.HTML(strings.TrimSpace(b.String()))), nil //nolint:gosec // G203: by html/template
}

// executed returns the mistakes err of executing the template name, the file file whose text is src (nil when
// where it is in the text is not asked): the usererr.Error or the usererr.List it wraps, copies, or
// text/template's words without their head, a mistake of file when the head says where in src it is; and where
// the head says it is in src (textpos.OfTemplate), a line of 0 for none; or floe's failure, an error of no
// execution.
func executed(err error, name, file string, src []byte) (mistakes usererr.List, line, column int, failed error) {
	var ee ttemplate.ExecError
	if !errors.As(err, &ee) || errors.Is(err, kit.ErrFunc) {
		return nil, 0, 0, fmt.Errorf("draw with %s: %w", name, err)
	}
	line, column, rest := textpos.OfTemplate(src, ee.Error(), name)
	var inner usererr.List
	if inner.Add(ee.Err) != nil || inner == nil {
		if line == 0 {
			file = "" // told where a mistake of no file is
		}
		return usererr.List{usererr.LibraryAt(file, 0, 0, rest)}, line, column, nil
	}
	mistakes = make(usererr.List, len(inner))
	for i, e := range inner {
		c := *e
		mistakes[i] = &c
	}
	return mistakes, line, column, nil
}
