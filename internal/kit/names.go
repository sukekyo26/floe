package kit

import (
	"bytes"
	"html/template"
	"slices"
	"strings"
	"text/template/parse"

	"golang.org/x/net/html"

	"floe/internal/page"
	"floe/internal/textpos"
	"floe/internal/usererr"
)

// NameMistakes returns the mistakes of value, written in an element's attribute attr, each with no place, for
// its teller to place: a data-floe-part that names no part (empty: the boundary of the parts' styles,
// [data-floe-part], would keep them from what it holds), or names that are not one part's as written (the scope
// of its style, [data-floe-part="name"], would not reach it), or a look's, which has no box, or none; and a name of
// a data-floe-look that is no part or look of k. Any other attr has none.
// LIMIT: a name that is none is offered text and script too, which draw no element; leave them out if that misleads.
func (k *Kit) NameMistakes(attr, value string) []*usererr.Error {
	var found []*usererr.Error
	unknown := func(name string, looks bool) {
		parts, others, _, _ := k.Names()
		if looks {
			parts = slices.Sorted(slices.Values(slices.Concat(parts, others)))
		}
		found = append(found, usererr.New("part_unknown", attr, name, strings.Join(parts, ", ")))
	}
	switch attr {
	case "data-floe-part":
		if strings.TrimFunc(value, page.IsSpace) == "" {
			found = append(found, usererr.New("part_several", value))
		}
		for _, name := range page.Fields(value) {
			_, isPart := k.Part(name)
			_, isLook := k.Look(name)
			switch {
			case value != name:
				found = append(found, usererr.New("part_several", value))
			case isLook:
				found = append(found, usererr.New("look_box", name))
			case !isPart:
				unknown(name, false)
			}
		}
	case "data-floe-look":
		for _, name := range page.Fields(value) {
			_, isPart := k.Part(name)
			_, isLook := k.Look(name)
			if !isPart && !isLook {
				unknown(name, true)
			}
		}
	}
	return found
}

// writtenNames refuses, at its tag's line and column in src, the page.html or part.html of file that t was parsed from,
// each data-floe-part and data-floe-look whose value is written as it is (not built by the template) and NameMistakes
// refuses: one a page drawn with it would be refused for. What t's trees read as text (parse.TextNode) is drawn as
// written; the rest of src (actions, comments, the spaces a trim mark takes) is turned into NULs, which x/net/html's
// tokenizer reads in a value as U+FFFD, so that a value holding one is built by the template, and left to the page
// drawn. A name is refused wherever it is written, drawn or not (in {{if false}}, in a {{define}} never called): it
// cannot be used as it is.
// LIMIT: a value built by the template is not looked at, nor one holding a U+FFFD written as it is, nor an
// attribute an action touches with no space between (<p {{if .y}}data-floe-part="w"{{end}}>), whose name runs into
// the action; a mistake is told at its tag's <, not at its attribute.
// LIMIT: the tokenizer reads the file as one text in its order, not each template where it is called as the parser
// reads the page drawn: a name in a template called in a <textarea>, <title> or <script>, or in an svg's CDATA
// (read as a comment ending at its first >), is refused though it is drawn as text, and one in an svg's <title> is
// not, and is refused by the page drawn. Read each template where it is called if a part comes to be written so.
func (k *Kit) writtenNames(t *template.Template, src []byte, file string) usererr.List {
	text := bytes.Repeat([]byte{0}, len(src))
	for _, one := range t.Templates() {
		if one.Tree != nil {
			keepText(one.Tree.Root, src, text)
		}
	}
	var found usererr.List
	z := html.NewTokenizer(bytes.NewReader(text))
	for at := 0; ; at += len(z.Raw()) {
		tt := z.Next()
		if tt == html.ErrorToken {
			return found
		}
		if tt != html.StartTagToken && tt != html.SelfClosingTagToken {
			continue
		}
		seen := map[string]bool{}
		for _, a := range z.Token().Attr {
			// The parser keeps the first of an attribute written twice, as the page drawn has it.
			if a.Namespace != "" || seen[a.Key] || strings.ContainsRune(a.Val, '�') {
				seen[a.Key] = true
				continue
			}
			seen[a.Key] = true
			for _, e := range k.NameMistakes(a.Key, a.Val) {
				line, column := textpos.Of(src, at)
				found = append(found, e.PlacedAt(file, line, column))
			}
		}
	}
}

// keepText copies into text, from src, the bytes of each parse.TextNode under n: what is drawn as written.
func keepText(n parse.Node, src, text []byte) {
	switch n := n.(type) {
	case *parse.ListNode:
		if n != nil {
			for _, c := range n.Nodes {
				keepText(c, src, text)
			}
		}
	case *parse.TextNode:
		at := int(n.Position())
		copy(text[at:at+len(n.Text)], src[at:])
	case *parse.IfNode:
		keepText(n.List, src, text)
		keepText(n.ElseList, src, text)
	case *parse.RangeNode:
		keepText(n.List, src, text)
		keepText(n.ElseList, src, text)
	case *parse.WithNode:
		keepText(n.List, src, text)
		keepText(n.ElseList, src, text)
	default:
	}
}
