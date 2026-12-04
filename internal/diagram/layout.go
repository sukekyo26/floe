package diagram

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"floe/internal/i18n"
	"floe/internal/icons"
	"floe/internal/usererr"
)

// Text sizes and box metrics.
const (
	sizeMain  = 13
	sizeSub   = 12
	pad       = 16 // a box's inner margin on each side
	hexInset  = 18 // how far a hexagon's points stand in
	lineGap   = 17 // between the rows of a box
	tableHead = 30
	rowHeight = 22
	tableSep  = 9
	cornerR   = 8  // the corner radius of a box and a table
	frameR    = 10 // the corner radius of a frame
	widthStep = 8  // the step a box's and a table's width left out is rounded up to
	labelH    = 18
	labelTop  = 9  // how far a label's box stands above the y of its text
	barH      = 14 // a bar's height, centred on its y
	// canvasPad is the room right of and below what is drawn on a canvas whose width or height is left out: for
	// text drawn wider than its estimate, and for an edge's marker past its end.
	canvasPad = 20
)

// rect is the area a part takes, with the words that name it and where it is written (a JSON pointer), and the
// shape it is drawn in there, for a box an edge may not run through. A rect that is no box leaves form out, its zero
// value a plain rectangle; one no graph laid out leaves graph out.
type rect struct {
	x, y, w, h float64
	what, at   string
	form       outline //exhaustruct:optional
	graph      string  //exhaustruct:optional
	// offEdge is a label kept off a frame's edge as a box is: put where it stands by its writer, or of a part that may
	// not straddle a frame itself.
	offEdge bool //exhaustruct:optional
	byPlace bool //exhaustruct:optional // named by where it stands (named)
}

// overlaps and inside allow eps for the float error of sums; the checks pass them rects as inspect shows them
// (shownRect).
func (a rect) overlaps(b rect) bool {
	return a.x < b.x+b.w-eps && b.x < a.x+a.w-eps && a.y < b.y+b.h-eps && b.y < a.y+a.h-eps
}

func (a rect) inside(b rect) bool {
	return a.x >= b.x-eps && a.y >= b.y-eps && a.x+a.w <= b.x+b.w+eps && a.y+a.h <= b.y+b.h+eps
}

// hundredths is v to a hundredth, as num shows it.
// LIMIT: a sum of two such numbers is off by float error under eps only while it is within about 2,000,000, as the
// schema keeps written parts. Compare in whole hundredths if a tree or graph comes to place parts farther.
func hundredths(v float64) float64 { return math.Round(v*100) / 100 }

// shownRect and shownSeg are r and s at the numbers inspect shows: what the checks compare.
func shownRect(r rect) rect {
	r.x, r.y, r.w, r.h = hundredths(r.x), hundredths(r.y), hundredths(r.w), hundredths(r.h)
	return r
}

func shownSeg(s seg) seg {
	return seg{hundredths(s[0]), hundredths(s[1]), hundredths(s[2]), hundredths(s[3])}
}

// seg is a straight run of a line: x1, y1, x2, y2.
type seg [4]float64

// path is an edge laid out: its runs, and the index in labels of its label, which it may run through; -1 for none;
// and the JSON pointer of the graph that laid it out, "" for an edge written by hand.
type path struct {
	segs     []seg
	what, at string
	own      int
	crossing bool
	graph    string
	ends     [2]string // the names its ends are at, "" for a point
	rides    bool      // its own label stands in the middle of its longest run, moving with its ends: no at, no via
}

// target is what an edge's end may name: a part's area, a table's row, or a dot's centre.
type target struct {
	r         rect
	kind      string   // box, table, row, icon, frame, bar, dot, circle
	handSides []string // the sides left to edges written by hand (box.handSides); nil: any
	under     float64  //exhaustruct:optional // how far below r its bottom side stands: an icon's label is part of it
	labelW    float64  //exhaustruct:optional // how wide the label below r is: an end within it stands under it
}

// whole is t's area with what stands below it, the area its sides are chosen by: the bottom side is that area's, while
// the left and right sides stay at the middle of r.
func (t target) whole() rect {
	r := t.r
	r.h += t.under
	return r
}

// layout is a spec laid out once, for every language its text is written in: the areas its checks compare and
// the elements it draws, so that the checks and the drawing read the same geometry.
type layout struct {
	s            *spec
	opts         Options
	id           string
	problems     usererr.List
	failure      error
	names        map[string]target
	circles      map[string]circle
	straightened int    // the edges shareStraight stood on one line
	boxes        []rect // edges may not run through these
	marks        []rect // may not overlap, but edges may reach their centre (dots)
	frames       []rect
	areas        []rect // may overlap (Venn circles)
	labels       []rect
	heads        []rect // frame headings, which edges may not cross
	strokes      []rect // the spans of edges and lines, which must stay on the canvas
	paths        []path
	shares       map[handEnd]shared // where the ends shareEnds and straighten move stand
	rules        []rule             // the lines of axes and line parts, which loose runs keep off (keepOff)
	loose        []loosePath        // the edges with a run floe placed
	// The elements of the layers, drawn bottom to top; grid lines below every other edge, last first.
	areaEls, gridEls, edgeEls, boxEls, labelEls []elem
	markers                                     []string // the marker kinds the edges use, in the order of first use
	iconDefs                                    []iconDef
	iconIDs                                     map[string]int   // the icon's iconDef, by name and size
	stacks                                      map[string]stack // the labels placed by each region of a Venn diagram
	// The canvas: its width and height as written, or for one left out, +Inf while the parts are added and then
	// what is drawn reaches, so that each check and the drawing read the canvas they are told of.
	w, h float64
	// Whether this is the check told (checked): a check made only to see whether a layout has mistakes tells a label
	// overlapping the ends of its edge with no length to lengthen it to, which takes drawing the spec again.
	final bool
	// Labels placed by their region that had none of it in the canvas, told sticking out by checkPlacement, once
	// the canvas is known, as spanning the box of where the circles of the region all are.
	strays []rect
	// The trees and graphs (by laidBy) that a mistake told involves, by a thing of theirs or by sticking out: a spec
	// drawn again with one moved is clear of mistakes of it when it is not here (tellMeets).
	met map[string]bool
	// The mistakes of two trees or graphs told at the one written later in laidKeys' words, which the final check
	// tells in one line for each that a move written makes clear (tellMeets).
	meets []meet
}

func (l *layout) problem(at, key string, args ...any) {
	l.problems = append(l.problems, usererr.NewIn("", at, key, args...))
}

func pointer(i int) string {
	return "#/parts/" + strconv.Itoa(i)
}

// newLayout lays out s: names first, as edges and labels name parts written after them.
// It stands bent edges straight where nothing is in their way (straighten, offPoint), and if that leaves a mistake in
// the diagram, gives up all of it for this diagram: what is told is of the layout that does not move them, and what
// lays out that way lays out.
// LIMIT: a label with no place of its own landing on something leaves all the diagram's edges bent, of about 5% of
// random diagrams with labels. Giving up one edge can leave it on another that kept off its straight line. Look again
// if a diagram comes to show it; a place written for the label lets the edges move.
// LIMIT: what keeps its moves is checked here and again by the caller. Keep the first result if that comes to show.
func newLayout(s *spec, opts Options) *layout {
	return layoutWay(s, opts, false)
}

// layoutWay is newLayout, a graph's edges keeping the ways its ranks lay if straight.
func layoutWay(s *spec, opts Options, straight bool) *layout {
	offs := 0
	l := layoutWith(s, opts, placing{(*layout).shareStraight, graphWay{func(d *drawing) {
		d.settleOff()
		offs += d.offs
	}, straight}})
	if l.straightened+offs == 0 {
		return l
	}
	l.check()
	if l.failure == nil && len(l.problems) == 0 {
		return l
	}
	return layoutWith(s, opts, placing{(*layout).shareEnds, graphWay{(*drawing).settleEnds, straight}})
}

// placing is what places the ends of edges on the sides of parts: share those written by hand before they are added,
// settle those of a graph once all of it is placed.
type placing struct {
	share func(*layout, []item)
	graph graphWay
}

// graphWay is how a graph is laid out past its ranks: settle moves its ends once all is placed, and straight keeps its
// edges on the ways the ranks lay, through the frames that hold neither end (a test's measure; detours goes round).
type graphWay struct {
	settle   func(*drawing)
	straight bool
}

// layoutWith is newLayout with how.
func layoutWith(s *spec, opts Options, how placing) *layout {
	l := blankLayout(s, opts)
	l.names, l.circles, l.stacks = map[string]target{}, map[string]circle{}, map[string]stack{}
	b, _ := json.Marshal(s) //nolint:errcheck,errchkjson // read from JSON, it writes as JSON
	sum := sha256.Sum256(b)
	l.id = "dg" + strconv.Itoa(opts.Seq) + "-" + hex.EncodeToString(sum[:3])
	items, found, err := expand(s.Parts, how.graph)
	l.problems = append(l.problems, found...)
	l.failure = err
	for _, it := range items {
		l.name(it.at, it.p)
		l.rules = append(l.rules, rulesOf(it.p)...)
	}
	for _, p := range s.Parts {
		if lb := p.Label; lb != nil && lb.In != nil && lb.X == nil {
			st := l.stacks[regionKey(lb.In)]
			st.labels = append(st.labels, lb)
			l.stacks[regionKey(lb.In)] = st
		}
	}
	how.share(l, items)
	for _, it := range items {
		l.add(it.at, it.p)
	}
	l.keepOff()
	if s.Width == 0 {
		l.w = l.reach(func(r rect) float64 { return r.x + r.w }) + canvasPad
	}
	if s.Height == 0 {
		l.h = l.reach(func(r rect) float64 { return r.y + r.h }) + canvasPad
	}
	return l
}

// blankLayout is s laid out with nothing added yet.
func blankLayout(s *spec, opts Options) *layout {
	return &layout{
		s: s, opts: opts, id: "", problems: nil, failure: nil, names: nil, circles: nil,
		boxes: nil, marks: nil, frames: nil, areas: nil, labels: nil, heads: nil, strokes: nil, paths: nil,
		shares: nil, rules: nil, loose: nil, straightened: 0,
		areaEls: nil, gridEls: nil, edgeEls: nil, boxEls: nil, labelEls: nil, markers: nil, iconDefs: nil,
		iconIDs: map[string]int{}, stacks: nil, w: written(s.Width), h: written(s.Height), strays: nil, final: false,
		met: nil, meets: nil,
	}
}

// written is a canvas's size as written, or +Inf for one left out (0), so that nothing is held within it yet.
func written(size float64) float64 {
	if size == 0 {
		return math.Inf(1)
	}
	return size
}

// reach is the farthest end of what is drawn, told by end, and 0 when all of it is before 0. Coordinates and sizes
// written reach about two million at most, short of what a canvas may be written (ten million).
// LIMIT: text's length, the number of rows and the boxes a tree opens into (wide or deep) are not bounded, so a
// label tens of thousands of characters long, a box of hundreds of thousands of rows, or a tree of hundreds of
// thousands of boxes reaches past it, telling a canvas that cannot be written.
// LIMIT: raw SVG is not measured (that would read SVG as a browser does), so it may be cut off right of or below
// what else is drawn; write width and height with it.
// LIMIT: text is as wide as its estimate; text drawn over canvasPad wider (a run of bold Ws) at the end is cut off.
func (l *layout) reach(end func(rect) float64) float64 {
	far := 0.0
	for _, r := range slices.Concat(l.boxes, l.marks, l.labels, l.frames, l.heads, l.areas, l.strokes) {
		far = max(far, end(r))
	}
	return far
}

// name keeps the name of the part at at, refusing one used before.
func (l *layout) name(at string, p part) {
	keep := func(name string, t target) bool {
		if name == "" {
			return false
		}
		if _, ok := l.names[name]; ok {
			l.problem(at, "diagram_name_used", name)
			return false
		}
		l.names[name] = t
		return true
	}
	switch {
	case p.Box != nil:
		keep(p.Box.Name, target{r: boxRect(p.Box, at), kind: "box", handSides: p.Box.handSides})
	case p.Table != nil:
		r, rows := tableRects(p.Table, at)
		keep(p.Table.Name, target{r: r, kind: "table", handSides: nil})
		for j, row := range p.Table.Rows {
			keep(row.Name, target{r: rows[j], kind: "row", handSides: nil})
		}
	case p.Icon != nil:
		i := p.Icon
		keep(i.Name, target{
			r: iconRect(i, at), kind: "icon", handSides: i.handSides, under: iconUnder(i), labelW: iconLabelW(i),
		})
	case p.Frame != nil:
		f := p.Frame
		r := rect{x: f.X, y: f.Y, w: f.W, h: f.H, what: "", at: at, form: frameOutline(f)}
		keep(f.Name, target{r: r, kind: "frame", handSides: f.handSides})
	case p.Bar != nil:
		keep(p.Bar.Name, target{r: barRect(p.Bar, at), kind: "bar", handSides: nil})
	case p.Dot != nil:
		keep(p.Dot.Name, target{r: dotRect(p.Dot, at), kind: "dot", handSides: nil})
	case p.Circle != nil:
		// No area: no edge ends at it.
		if keep(p.Circle.Name, target{r: rect{x: 0, y: 0, w: 0, h: 0, what: "", at: at}, kind: "circle", handSides: nil}) {
			l.circles[p.Circle.Name] = *p.Circle
		}
	}
}

func (l *layout) add(at string, p part) {
	switch {
	case p.Frame != nil:
		l.addFrame(p.Frame, at)
	case p.Icon != nil:
		l.addIcon(p.Icon, at)
	case p.Box != nil:
		l.addBox(p.Box, at)
	case p.Table != nil:
		l.addTable(p.Table, at)
	case p.Edge != nil:
		l.addEdge(p.Edge, at)
	case p.Dot != nil:
		l.addDot(p.Dot, at)
	case p.Bar != nil:
		l.addBar(p.Bar, at)
	case p.Axis != nil:
		l.addAxis(p.Axis, at)
	case p.Circle != nil:
		l.addCircle(p.Circle, at)
	case p.Label != nil:
		l.addLabel(p.Label, at)
	case p.Line != nil:
		n := p.Line
		who := fmt.Sprintf("line %s,%s %s,%s", num(n.X1), num(n.Y1), num(n.X2), num(n.Y2))
		l.strokes = append(l.strokes, span([]seg{{n.X1, n.Y1, n.X2, n.Y2}}, who, at))
		l.edgeEls = append(l.edgeEls, lineEl(n.X1, n.Y1, n.X2, n.Y2, cmpOr(n.Kind, "line")))
	case p.Raw != nil:
		l.addRaw(p.Raw, at)
	}
}

func (l *layout) addDot(d *dot, at string) {
	r := dotR(d)
	l.marks = append(l.marks, rect{x: d.CX - r, y: d.CY - r, w: r * 2, h: r * 2, what: "", at: at}.named(
		"dot", d.Name, nil, ""))
	cls := "dot"
	if d.Hollow {
		cls += " hollow"
	}
	l.boxEls = append(l.boxEls, elem{Kind: "circle", X: d.CX, Y: d.CY, R: r, Class: cls, Tone: d.Tone})
}

func (l *layout) addCircle(c *circle, at string) {
	l.areas = append(l.areas, circleArea(*c, at))
	l.areaEls = append(l.areaEls, elem{Kind: "circle", X: c.CX, Y: c.CY, R: c.R, Class: "venn", Tone: c.Tone})
}

func (l *layout) addRaw(r *raw, at string) {
	svg, err := checkRaw(r.SVG)
	var bad rawElements
	switch {
	case errors.As(err, &bad):
		// LIMIT: told at the start of the value, as x/net/html keeps no place of an element; tell its line in a
		// block if long raw SVG comes to need it.
		for _, name := range bad {
			l.problem(at+"/raw/svg", "diagram_raw_element", name)
		}
	case err != nil:
		l.problems = append(l.problems, usererr.LibraryIn("", at+"/raw/svg", err.Error()))
	default:
		l.edgeEls = append(l.edgeEls, elem{Kind: "raw", Raw: svg})
	}
}

func cmpOr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// circleArea is the box of c, named as its mistakes name it.
func circleArea(c circle, at string) rect {
	return rect{x: c.CX - c.R, y: c.CY - c.R, w: c.R * 2, h: c.R * 2, what: "", at: at}.named("circle", c.Name, nil, "")
}

// units is the width of s in fiftieths of its size: a full-width character (U+2E80 and above) is 50, any other narrow
// (faceOf).
// LIMIT: an estimate of no font, as floe draws with the system's, and the narrow of bold text is the average ratio to
// regular measured in Chrome (1.05 to 1.07). Capitals run past it: a box with no w is passed by a title of capitals
// from 47 characters with spaces and 23 without in Noto Serif, 38 without in Liberation Sans and 57 in Noto Sans; a
// table's name and type may overlap, and a table's written w that was refused while types were measured in code lets
// them through to overlap. Mostly lower case is counted wider than drawn, so a w with room to spare may be refused:
// a frame of w 150 refuses "Developer machine", which is 114 wide. Measure the text if one comes to miss.
func units(s string, narrow int) int {
	n := 0
	for _, c := range s {
		if c >= 0x2e80 {
			n += 50
		} else {
			n += narrow
		}
	}
	return n
}

// widestBy is the language of t that n counts widest, and its width at size. Widths are counted in units, so that
// text as wide compares equal: English is kept against text only as wide, and of the others the first by tag.
func widestBy(t Text, size float64, n func(lang string) int) (string, float64) {
	lang, most := "en", n("en")
	for _, k := range slices.Sorted(maps.Keys(t)) {
		if w := n(k); w > most {
			lang, most = k, w
		}
	}
	return lang, float64(most) * size / 50
}

// widest is the language of t whose text is widest, and its width.
func widest(t Text, class string) (string, float64) {
	size, narrow := faceOf(class)
	return widestBy(t, size, func(lang string) int { return units(t[lang], narrow) })
}

func textWidth(t Text, class string) float64 {
	_, w := widest(t, class)
	return w
}

// words is text as a mistake names a part by it: in the language it is laid out as wide as, drawn in class (the
// widest, English of two as wide), quoted; "" for none.
func words(text Text, class string) string {
	lang, _ := widest(text, class)
	if text[lang] == "" {
		return ""
	}
	return strconv.Quote(text[lang])
}

// labelWho is what a label of text t drawn in class is called: label and its words, and for the label of a part,
// owner (an edge, an icon or a bar, as it is called), "the label <words> of <owner>".
// LIMIT: two edges of the same ends, or two icons of no name and the same icon, with labels of the same words are
// called alike; name them to tell them apart.
func labelWho(owner string, t Text, class string) string {
	if owner == "" {
		return "label " + words(t, class)
	}
	return "the label " + words(t, class) + " of " + owner
}

// calling is what a part standing at r is called in a mistake and by inspect, but its kind: its name quoted, else its
// words, else where it stands (byPlace).
func calling(name string, text Text, class string, r rect) (call string, byPlace bool) {
	switch w := words(text, class); {
	case name != "":
		return strconv.Quote(name), false
	case w != "":
		return w, false
	default:
		return placeOf(r), true
	}
}

// named is a with what it is called: its kind, then calling.
func (a rect) named(kind, name string, text Text, class string) rect {
	call, byPlace := calling(name, text, class, a)
	a.what, a.byPlace = kind+" "+call, byPlace
	return a
}

// firstRow is box b's first row's text, by which it is named, and the class it is drawn in.
func firstRow(b *box) (Text, string) {
	return b.Rows[0].Text, rowClass(b.Rows[0].Style, true)
}

// placeOf is where r stands, its top left and size.
func placeOf(r rect) string {
	return num(r.x) + "," + num(r.y) + " " + num(r.w) + "x" + num(r.h)
}

// fit refuses text that is wider than room, telling the width to write: the widest of its languages.
// LIMIT: text and the number of rows are not bounded, so a row tens of thousands of characters long asks for a width
// past what may be written (a million), and a box of 58,824 rows or more for a height past it (diagram_too_short);
// bound them if one comes to matter.
func (l *layout) fit(at, who string, t Text, class string, room, written float64) {
	lang, tw := widest(t, class)
	l.fitWidth(at, who, t, lang, tw, room, written)
}

// fitWidth refuses t, measured tw wide in lang, when it is wider than room.
func (l *layout) fitWidth(at, who string, t Text, lang string, tw, room, written float64) {
	if hundredths(tw) > hundredths(written)-(written-room)+eps {
		// LIMIT: the language's mark is made here, so no catalog picks its brackets; move it if one needs its own.
		in := ""
		if lang != "en" {
			in = " (" + lang + ")"
		}
		l.problem(at, "diagram_too_narrow", who, t[lang], in, num(math.Ceil(written+tw-room)))
	}
}

// onGrid is v on a grid of step, by round (math.Ceil, Floor or Round).
func onGrid(v, step float64, round func(float64) float64) float64 {
	return round(v/step) * step
}

// faceOf is the size of text drawn in class, as part.css gives it, and the units of its narrow characters: 30, or 32
// in bold, or 31 in code, bold or not. "" is what draws no text.
// LIMIT: of what part.css does not write, weight is inherited by every class it does not make bold and letter spacing
// by all, so a template's weight or spacing around a diagram is not measured. Tell them here if a template comes to
// write them.
func faceOf(class string) (size float64, narrow int) {
	switch class {
	case "main", "label strong", "frame grouped":
		return sizeMain, 32
	case "frame":
		return sizeSub, 32
	case "main code", "sub code", "cell code":
		return sizeSub, 31
	default:
		return sizeSub, 30
	}
}

// rowClass is the class a box's row is drawn in.
func rowClass(style string, first bool) string {
	if style != "" {
		return style
	}
	if first {
		return "main"
	}
	return "sub"
}

// labelClass is the class a label's text is drawn in.
func labelClass(strong bool) string {
	if strong {
		return "label strong"
	}
	return "label"
}

// frameClass is the class of a frame, by which its heading is drawn.
func frameClass(icon string) string {
	if icon != "" {
		return "frame grouped"
	}
	return "frame"
}

// inset is how much narrower than a box its text must be: its margins, and a hexagon's points.
func inset(b *box) float64 {
	if b.Shape == "hex" {
		return pad*2 + hexInset*2
	}
	return pad * 2
}

func boxRect(b *box, at string) rect {
	w := b.W
	if w == 0 {
		widest := 0.0
		for i, r := range b.Rows {
			widest = max(widest, textWidth(r.Text, rowClass(r.Style, i == 0)))
		}
		w = onGrid(widest+inset(b), widthStep, math.Ceil)
	}
	h := b.H
	if h == 0 {
		h = float64(len(b.Rows)*lineGap + 12)
	}
	x := b.X
	if b.Origin == "centre" {
		x -= w / 2
	}
	return rect{x: x, y: b.Y, w: w, h: h, what: "", at: at, form: outlineOf(w, h, b.Shape)}
}

func (l *layout) addBox(b *box, at string) {
	text, class := firstRow(b)
	r := boxRect(b, at).named("box", b.Name, text, class)
	kids := make([]elem, 0, len(b.Rows))
	for i, row := range b.Rows {
		style := rowClass(row.Style, i == 0)
		if b.W != 0 {
			l.fit(at, r.what, row.Text, style, b.W-inset(b), b.W)
		}
		y := r.y + r.h/2 + (float64(i)-float64(len(b.Rows)-1)/2)*lineGap
		kids = append(kids, elem{Kind: "text", X: r.x + r.w/2, Y: y, Anchor: "middle", Class: style, Text: row.Text})
	}
	if need := len(b.Rows)*lineGap + 12; float64(need) > hundredths(r.h)+eps {
		l.problem(at, "diagram_too_short", r.what, need, num(r.h))
	}
	r.graph = b.graph
	l.boxes = append(l.boxes, r)
	kids = append([]elem{r.form.el(r)}, kids...)
	l.boxEls = append(l.boxEls, elem{Kind: "g", Class: "box", Tone: b.Tone, Kids: kids})
}

func tableWidth(t *table) float64 {
	if t.W != 0 {
		return t.W
	}
	widest := textWidth(t.Title, tableTitle) + pad*2
	for _, row := range t.Rows {
		_, rw := rowWidth(row)
		widest = max(widest, rw+24)
	}
	return onGrid(widest, widthStep, math.Ceil)
}

// rowText is row as drawn in each language it is written in; none for a separator.
func rowText(row tableRow) Text {
	if row.Sep {
		return Text{}
	}
	t := row.Cells[0]
	if len(row.Cells) == 2 {
		// Each language a cell is written in, both cells in it as drawn.
		t = Text{}
		for _, c := range row.Cells {
			for lang := range c {
				t[lang] = row.Cells[0].in(i18n.Lang(lang)) + cellGap + row.Cells[1].in(i18n.Lang(lang))
			}
		}
	}
	return t
}

// tableTitle is the class a table's title is drawn in.
const tableTitle = "main"

// tableCells are the classes a row's cells are drawn in, and so measured by.
var tableCells = [2]string{"cell code", "type"}

// cellGap is written between a row's name and its type, as the least room between them.
const cellGap = "  "

// rowWidth is the language row is widest in and its width, each cell measured as drawn (tableCells), so code and
// other text are counted in one row; the gap after the name counts as the name. A separator is 0. widestBy counts at
// one size, so both cells must be drawn in it (TestTableCellsOneSize).
func rowWidth(row tableRow) (string, float64) {
	if row.Sep {
		return "en", 0
	}
	size, nameUnit := faceOf(tableCells[0])
	_, typeUnit := faceOf(tableCells[1])
	return widestBy(rowText(row), size, func(lang string) int {
		name := row.Cells[0].in(i18n.Lang(lang))
		if len(row.Cells) == 1 {
			return units(name, nameUnit)
		}
		return units(name+cellGap, nameUnit) + units(row.Cells[1].in(i18n.Lang(lang)), typeUnit)
	})
}

// tableRects are the area of t and of each of its rows.
func tableRects(t *table, at string) (rect, []rect) {
	w := tableWidth(t)
	x := t.X
	if t.Origin == "centre" {
		x -= w / 2
	}
	rows := make([]rect, len(t.Rows))
	top, h := t.Y+tableHead, float64(tableHead)
	for i, row := range t.Rows {
		if row.Sep {
			top += tableSep
			h += tableSep
			continue
		}
		rows[i] = rect{x: x, y: top, w: w, h: rowHeight, what: "row " + strconv.Quote(row.Name), at: at}
		top += rowHeight
		h += rowHeight
	}
	if len(t.Rows) > 0 {
		h += 6
	}
	r := rect{x: x, y: t.Y, w: w, h: h, what: "", at: at, form: outlineOf(w, h, "table")}
	return r.named("table", t.Name, t.Title, tableTitle), rows
}

func (l *layout) addTable(t *table, at string) {
	r, rows := tableRects(t, at)
	if t.W != 0 {
		l.fit(at, r.what, t.Title, tableTitle, t.W-pad*2, t.W)
	}
	x, y, w := r.x, r.y, r.w
	bg := r.form.el(r)
	outer := bg
	bg.Class, outer.Class = "bg", "outline"
	kids := []elem{bg, {Kind: "path", Class: "head", D: r.form.head(r, tableHead)}}
	if len(t.Rows) > 0 {
		kids = append(kids, lineEl(x, y+tableHead, x+w, y+tableHead, "sep"))
	}
	kids = append(kids, elem{
		Kind: "text", X: x + w/2, Y: y + tableHead/2, Anchor: "middle", Class: tableTitle, Text: t.Title,
	})
	top := y + tableHead
	for i, row := range t.Rows {
		if row.Sep {
			kids = append(kids, lineEl(x, top+tableSep/2.0, x+w, top+tableSep/2.0, "sep"))
			top += tableSep
			continue
		}
		if t.W != 0 {
			lang, rw := rowWidth(row)
			l.fitWidth(at, r.what, rowText(row), lang, rw, w-24, w)
		}
		rowY := rows[i].y + rowHeight/2
		kids = append(kids, elem{
			Kind: "text", X: x + 12, Y: rowY, Anchor: "start", Class: tableCells[0], Text: row.Cells[0],
		})
		if len(row.Cells) == 2 {
			kids = append(kids, elem{
				Kind: "text", X: x + w - 12, Y: rowY, Anchor: "end", Class: tableCells[1], Text: row.Cells[1],
			})
		}
		top += rowHeight
	}
	kids = append(kids, outer)
	l.boxes = append(l.boxes, r)
	l.boxEls = append(l.boxEls, elem{Kind: "g", Class: "table", Tone: t.Tone, Kids: kids})
}

// iconLabelY is how far below an icon its label's middle stands.
// LIMIT: a label written to go with an icon's, beside or under it, stands off when this changes; tie them if it matters
// LIMIT: an edge across the gap, 1 or 2 from the icon and the label, passes; refuse it if such edges come to mislead
// LIMIT: this moves the middle of target.whole, and so a side floe chooses; write the side if a change comes to matter
const iconLabelY = 12

// labelRoom is how far below an icon its label reaches.
const labelRoom = iconLabelY - labelTop + labelH

func iconSize(i *icon) float64 {
	if i.Size == 0 {
		return 48
	}
	return i.Size
}

// iconRect is where icon i stands, but its label; dotRect, where dot d does.
func iconRect(i *icon, at string) rect {
	size := iconSize(i)
	return rect{x: i.X, y: i.Y, w: size, h: size, what: "", at: at, form: outlineOf(size, size, "icon")}
}

// iconLabelW is how wide the label of icon i stands; 0 for none.
func iconLabelW(i *icon) float64 {
	if i.Label == nil {
		return 0
	}
	return labelWidth(i.Label, false)
}

// iconUnder is how far below icon i its label reaches.
func iconUnder(i *icon) float64 {
	if i.Label == nil {
		return 0
	}
	return labelRoom
}

func dotRect(d *dot, at string) rect {
	r := dotR(d)
	return rect{x: d.CX - r, y: d.CY - r, w: r * 2, h: r * 2, what: "", at: at}
}

func dotR(d *dot) float64 {
	if d.R == 0 {
		return 7
	}
	return d.R
}

func barRect(b *bar, at string) rect {
	w := math.Max(math.Abs(b.X2-b.X1), 4)
	r := rect{x: math.Min(b.X1, b.X2), y: b.Y - barH/2, w: w, h: barH, what: "", at: at, form: outlineOf(w, barH, "bar")}
	return r.named("bar", b.Name, b.Label, labelClass(false))
}

// frameIcon is how large a frame's icon stands in its top left corner.
const frameIcon = 31.0

// headed is whether group g has a heading to make room for.
func headed(g *graphGroup) bool { return g.Label != nil || g.Icon != "" }

// headParts are where a frame's words of class's width w stand from its top left corner, with an icon or not: right of
// the icon, or in the corner. The icon stands in the corner, frameIcon square.
func headParts(hasIcon bool, w float64) rect {
	if hasIcon {
		return rect{x: 40, y: 15 - labelTop, w: w, h: labelH, what: "", at: ""} //nolint:exhaustruct_v5 // an area
	}
	return rect{x: 12, y: 18 - labelTop, w: w, h: labelH, what: "", at: ""} //nolint:exhaustruct_v5 // an area
}

// headArea is all that group g's heading takes from its frame's top left corner, as addFrame draws it.
func headArea(g *graphGroup) rect {
	w := 0.0
	if g.Label != nil {
		w = textWidth(g.Label, frameClass(g.Icon))
	}
	words := headParts(g.Icon != "", w)
	if g.Icon != "" {
		//nolint:exhaustruct_v5 // an area
		return rect{x: 0, y: 0, w: max(frameIcon, words.x+w), h: frameIcon, what: "", at: ""}
	}
	return words
}

// frameOutline is the outline frame f is drawn in: of round corners, or square with an icon or written so.
func frameOutline(f *frame) outline {
	if f.Icon != "" || f.Square {
		return outlineOf(f.W, f.H, "frame square")
	}
	return outlineOf(f.W, f.H, "frame")
}

// addFrame keeps the frame's heading too: inside the top left corner, or right of the corner icon.
func (l *layout) addFrame(f *frame, at string) {
	class := frameClass(f.Icon)
	fr := rect{x: f.X, y: f.Y, w: f.W, h: f.H, what: "", at: at, graph: f.graph}.named(
		"frame", f.Name, f.Label, class)
	who := fr.what
	l.frames = append(l.frames, fr)
	words := headParts(f.Icon != "", textWidth(f.Label, class))
	hx, hy := f.X+words.x, f.Y+words.y+labelTop
	if f.Label != nil {
		hw := words.w
		head := rect{x: hx, y: hy - labelTop, w: hw, h: labelH, what: "the heading of " + who, at: at, graph: f.graph}
		l.heads = append(l.heads, head)
		// The heading keeps the margin on its right that it has on its left.
		l.fit(at, who, f.Label, class, f.W-(hx-f.X)-12, f.W)
	}
	rx, cls := frameOutline(f).radius, class
	if f.Accent {
		cls += " accent"
	}
	kids := []elem{{Kind: "rect", X: f.X, Y: f.Y, W: f.W, H: f.H, RX: rx}}
	if f.Icon != "" {
		// The icon is a part like a box: nothing may overlap it or run through it. It is checked from the frame's
		// edge, as the 1px of it outside the frame only covers the frame's line (1.2 wide, centred on its edge).
		ir := rect{
			x: f.X, y: f.Y, w: frameIcon, h: frameIcon, what: "the icon of " + who, at: at, graph: f.graph,
			form: outlineOf(frameIcon, frameIcon, "icon"),
		}
		l.boxes = append(l.boxes, ir)
		if use, ok := l.image(at, f.Icon, f.X-1, f.Y-1, 32, "the icon of "+who, ""); ok {
			// The groups' icons of the clouds paint their own ground over the frame's corner; one of one colour is laid
			// on the diagram's ground, so that the corner does not show through it.
			if icons.Mono(f.Icon) {
				kids = append(kids, elem{Kind: "rect", X: f.X - 1, Y: f.Y - 1, W: 32, H: 32, Class: "icon-ground"})
			}
			kids = append(kids, use)
		}
	}
	if f.Label != nil {
		kids = append(kids, elem{Kind: "text", X: hx, Y: hy, Anchor: "start", Text: f.Label})
	}
	l.areaEls = append(l.areaEls, elem{Kind: "g", Class: cls, Kids: kids})
}

func (l *layout) addIcon(i *icon, at string) {
	size := iconSize(i)
	r := rect{x: i.X, y: i.Y, w: size, h: size, what: "", at: at, form: outlineOf(size, size, "icon")}.named(
		"icon", i.Name, Text{"en": i.Icon}, "")
	who := r.what
	r.graph = i.graph
	l.boxes = append(l.boxes, r)
	if use, ok := l.image(at, i.Icon, i.X, i.Y, size, who, i.Tone); ok {
		l.boxEls = append(l.boxEls, use)
		// Only after image: a name of no set is told for its set, and an icon placed again is checked too. Whether an
		// icon takes a tone is known only once its name is resolved, so the schema cannot tell it.
		if i.Tone != "" && !icons.Mono(i.Icon) {
			l.problem(iconToneAt(i, at), "diagram_icon_tone", who, i.Icon)
		}
	}
	if i.Label != nil {
		n := l.label(at, who, i.Label, i.X+size/2, i.Y+size+iconLabelY, "middle", false, false)
		l.labels[n].graph, l.labels[n].offEdge = i.graph, true
	}
}

// iconToneAt is where the tone of icon i is written: an icon part is at its item of parts, a graph's at its icon.
func iconToneAt(i *icon, at string) string {
	if i.graph != "" {
		return at + "/tone"
	}
	return at + "/icon/tone"
}

// iconDef is an icon at a size, defined once and placed with <use>: the official icons' ids collide between
// icons, so an icon is an <image>, not inline <svg>. An <image> holds its own document, which no CSS or color of
// the page reaches, so an icon of one colour (Mono) is a mask, of its alpha alone, that cuts a rectangle in
// currentColor, the color of its <use>: its tone's, else its set's colour for it (Colour), else the text's.
type iconDef struct {
	ID     string
	Href   template.URL
	Size   float64
	Mono   bool
	Colour string
}

// use places the icon d at x, y in tone, else in its colour when it has one.
func use(d iconDef, x, y float64, tone string) elem {
	el := elem{Kind: "use", Ref: d.ID, X: x, Y: y, Class: "icon", Tone: tone}
	if tone == "" && d.Colour != "" {
		el.Class, el.Brand = "icon brand", d.Colour
	}
	return el
}

// image places the icon of name. A name its set does not hold is a mistake of the spec; icons not fetched or
// not read are mistakes of their own place, and a failure that is no mistake stops the drawing.
func (l *layout) image(at, name string, x, y, size float64, who, tone string) (elem, bool) {
	// An icon placed again is looked up once.
	key := name + " " + num(size)
	if i, ok := l.iconIDs[key]; ok {
		return use(l.iconDefs[i], x, y, tone), true
	}
	icon, err := l.opts.Icons.Lookup(name)
	switch {
	case errors.Is(err, icons.ErrNoSet):
		l.problem(at, "diagram_icon_set", who, name, strings.Join(icons.Sets(), ", "))
		return elem{}, false //nolint:exhaustruct // none
	case errors.Is(err, icons.ErrNoIcon):
		l.problem(at, "diagram_icon_unknown", who, name, strings.SplitN(name, "/", 2)[0])
		return elem{}, false //nolint:exhaustruct // none
	case err != nil:
		if failed := l.problems.Add(err); failed != nil && l.failure == nil {
			l.failure = failed
		}
		return elem{}, false //nolint:exhaustruct // none
	}
	l.iconIDs[key] = len(l.iconDefs)
	// A data URI of the SVG floe fetched itself (icons.Lookup reads only the set's own files).
	svg := base64.StdEncoding.EncodeToString(icon.SVG)
	href := template.URL("data:image/svg+xml;base64," + svg) //nolint:gosec // see above
	// The colour is 6 hexadecimal digits: the index's reading refuses another (icons.isColour).
	d := iconDef{
		ID: l.id + "_icon-" + strconv.Itoa(len(l.iconDefs)), Href: href, Size: size, Mono: icons.Mono(name),
		Colour: icon.Colour,
	}
	l.iconDefs = append(l.iconDefs, d)
	return use(d, x, y, tone), true
}

// label places text at x, y: 18px tall, with 5px around it, on a box of the diagram's ground (label-bg) unless plain.
// owner is what the label belongs to as it is called (an edge, an icon or a bar), "" for none. It returns the label's
// index in labels.
// LIMIT: the box is --bg, so on a coloured shape (a circle, raw's) it shows; a label may say plain (one with in has
// none unless it says plain: false), but an edge's, an icon's and a bar's cannot. Tell the shape under them if they
// are drawn there.
// LIMIT: the schema refuses empty text, not text of spaces alone, which takes room and is not seen but over a line or a
// shape; refuse it too if labels of spaces come up.
func (l *layout) label(at, owner string, t Text, x, y float64, anchor string, plain, strong bool) int {
	cls := labelClass(strong)
	r := labelArea(t, x, y, anchor, strong, at)
	x0, w := r.x, r.w
	r.what = labelWho(owner, t, cls)
	l.labels = append(l.labels, r)
	if !plain {
		l.labelEls = append(l.labelEls, elem{Kind: "rect", X: x0, Y: y - labelTop, W: w, H: labelH, Class: "label-bg"})
	}
	l.labelEls = append(l.labelEls, elem{Kind: "text", X: x, Y: y, Anchor: anchor, Class: cls, Text: t})
	return len(l.labels) - 1
}

// labelArea is where a label of t stands at x, y, by anchor.
func labelArea(t Text, x, y float64, anchor string, strong bool, at string) rect {
	return labelBox(labelWidth(t, strong), x, y, anchor, at)
}

// labelBox is where a label w wide stands at x, y, by anchor.
func labelBox(w, x, y float64, anchor, at string) rect {
	x0 := x - w/2
	switch anchor {
	case "start":
		x0 = x - 5
	case "end":
		x0 = x - w + 5
	}
	return rect{x: x0, y: y - labelTop, w: w, h: labelH, what: "", at: at}
}

// labelWidth is how wide a label of t is, with 5px around its text.
func labelWidth(t Text, strong bool) float64 {
	return textWidth(t, labelClass(strong)) + 10
}

func (l *layout) addBar(b *bar, at string) {
	r := barRect(b, at)
	l.boxes = append(l.boxes, r)
	el := r.form.el(r)
	el.Class, el.Tone = "bar", b.Tone
	l.boxEls = append(l.boxEls, el)
	if b.Label != nil {
		n := l.label(at, r.what, b.Label, r.x+r.w+10, b.Y, "start", false, false)
		l.labels[n].offEdge = true
	}
}

// tickLength is how far below an axis its ticks reach.
const tickLength = 5

// axisRuns are the lines axis a draws: itself, its grid's lines (none without grid) and its ticks.
func axisRuns(a *axis) (line seg, grid, ticks []seg) {
	for _, t := range a.Ticks {
		if a.Grid != nil {
			grid = append(grid, seg{t.X, *a.Grid, t.X, a.Y})
		}
		ticks = append(ticks, seg{t.X, a.Y, t.X, a.Y + tickLength})
	}
	return seg{a.X1, a.Y, a.X2, a.Y}, grid, ticks
}

func (l *layout) addAxis(a *axis, at string) {
	line, grid, ticks := axisRuns(a)
	l.edgeEls = append(l.edgeEls, lineEl(line[0], line[1], line[2], line[3], "axis"))
	for _, g := range grid {
		l.gridEls = append(l.gridEls, lineEl(g[0], g[1], g[2], g[3], "grid"))
	}
	for i, t := range ticks {
		l.edgeEls = append(l.edgeEls, lineEl(t[0], t[1], t[2], t[3], "axis"))
		// LIMIT: a tick empty in some languages only draws nothing on their pages, yet takes the room of the language
		// that decides its width; draw no label in those if such ticks come up.
		if text := a.Ticks[i].Text; words(text, labelClass(false)) != "" {
			l.label(at, "", text, tickTextX(a, t[0]), a.Y+17, "middle", true, false)
		}
	}
	runs := slices.Concat([]seg{line}, grid, ticks)
	l.strokes = append(l.strokes, span(runs, fmt.Sprintf("axis %s-%s at %s", num(a.X1), num(a.X2), num(a.Y)), at))
}

// tickTextX is where the text of axis a's tick at x is centred: at it, or with labels between, halfway to the nearest
// tick right of it, else to x2.
// LIMIT: a tick outside x1 to x2 is not refused, and the text of one at or right of x2 is centred at or left of
// it, past the axis's end.
// LIMIT: each tick looks through all the ticks (O(n²)); ticks are tens at most. Sort them once for thousands.
func tickTextX(a *axis, x float64) float64 {
	if a.Labels != "between" {
		return x
	}
	next, found := a.X2, false
	for _, t := range a.Ticks {
		if t.X > x && (!found || t.X < next) {
			next, found = t.X, true
		}
	}
	return (x + next) / 2
}

// rulesOf are the rules part p draws: an axis's line, grid and ticks, and a line across or down. Each keeps a loose
// run ruleGap off it, and an axis's line with ticks, past them below.
// LIMIT: edges are no rules: edges into one part share their runs on purpose, and one written later is placed after.
func rulesOf(p part) []rule {
	switch {
	case p.Axis != nil:
		line, grid, ticks := axisRuns(p.Axis)
		out := make([]rule, 0, 1+len(grid)+len(ticks))
		below := float64(ruleGap)
		if len(ticks) > 0 {
			below += tickLength
		}
		out = append(out, bandOf(line, below))
		for _, s := range slices.Concat(grid, ticks) {
			out = append(out, bandOf(s, ruleGap))
		}
		return out
	case p.Line != nil && (p.Line.X1 == p.Line.X2 || p.Line.Y1 == p.Line.Y2):
		n := p.Line
		return []rule{bandOf(seg{n.X1, n.Y1, n.X2, n.Y2}, ruleGap)}
	}
	return nil
}

func lineEl(x1, y1, x2, y2 float64, cls string) elem {
	return elem{Kind: "line", X: x1, Y: y1, X2: x2, Y2: y2, Class: cls}
}

// span is the rect that straight runs take, for the canvas check alone: a line, a lifeline or an edge may cross
// parts, but not leave the canvas.
func span(runs []seg, who, at string) rect {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, s := range runs {
		s = shownSeg(s)
		x0, x1 = min(x0, s[0], s[2]), max(x1, s[0], s[2])
		y0, y1 = min(y0, s[1], s[3]), max(y1, s[1], s[3])
	}
	return rect{x: x0, y: y0, w: x1 - x0, h: y1 - y0, what: who, at: at}
}

// num writes v for SVG and messages, to a hundredth: a sum of estimates (text widths) would show its float error.
func num(v float64) string {
	v = hundredths(v)
	if v == 0 {
		return "0" // and -0
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// marker is an end of an edge, drawn with its right end on the end of the edge, turning round at the start.
type marker struct {
	Kind, ViewBox string
	Body          template.HTML
	W, H, RX, RY  float64
}

var markers = []marker{
	{"arrow", "0 0 10 10", `<path d="M0,0 L10,5 L0,10 z" class="mk-fill"/>`, 10, 10, 9, 5},
	{"triangle", "0 0 14 14", `<path d="M1,1 L13,7 L1,13 z" class="mk-hollow"/>`, 14, 14, 13, 7},
	{"diamond", "0 0 18 10", `<path d="M1,5 L9,1 L17,5 L9,9 z" class="mk-fill"/>`, 18, 10, 17, 5},
	{"odiamond", "0 0 18 10", `<path d="M1,5 L9,1 L17,5 L9,9 z" class="mk-hollow"/>`, 18, 10, 17, 5},
	{"one", "0 0 14 14", `<path d="M6,1 V13 M10,1 V13" class="mk-line"/>`, 14, 14, 14, 7},
	{"many", "0 0 14 14", `<path d="M0,7 L14,1 M0,7 L14,7 M0,7 L14,13" class="mk-line"/>`, 14, 14, 14, 7},
	{
		"zero-one", "0 0 22 14",
		`<circle cx="6" cy="7" r="4" class="mk-hollow"/><path d="M15,1 V13" class="mk-line"/>`, 22, 14, 22, 7,
	},
	{
		"zero-many", "0 0 24 14",
		`<circle cx="5" cy="7" r="4" class="mk-hollow"/><path d="M10,7 L24,1 M10,7 L24,7 M10,7 L24,13" class="mk-line"/>`,
		24, 14, 24, 7,
	},
}

// marker is the id of the marker kind, kept for the drawing, or "" for none.
func (l *layout) marker(kind string) string {
	if kind == "none" {
		return ""
	}
	if !slices.Contains(l.markers, kind) {
		l.markers = append(l.markers, kind)
	}
	return l.id + "_" + kind
}
