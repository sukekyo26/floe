package diagram

import (
	"fmt"
	"iter"
	"math"
	"slices"
	"strconv"
	"strings"
)

// check reports the layout's mistakes: text too wide or tall for its box or frame (as it was laid out), parts
// (edges, lines and axes too) sticking out of the canvas, overlapping (frame headings too), boxes, marks and the
// labels kept off a frame's edge straddling it, edges running through boxes, labels or frame headings, and edges
// crossing. A frame's own box is compared with no other frame's, and a frame's heading is not
// kept within the frame's height or a canvas written (its width is, by addFrame): frames may cross on purpose (a group
// over two columns, bands that cross), and on the page a heading out of its frame shows below it, one out of a canvas
// written cut short or gone (a canvas left out reaches it). A frame's icon is a box and its heading a text, each
// checked as those are.
func (l *layout) check() {
	l.checkPlacement()
	l.checkEdges()
	l.checkCrossings()
}

// checked checks l (see check), but a layout that failed, and returns floe's failure in laying it out or checking
// it (two things of one graph that meet), the mistakes left in l.problems.
func (l *layout) checked() error {
	if l.failure == nil {
		l.check()
	}
	return l.failure
}

// checkPlacement reports parts sticking out of the canvas; boxes (a frame's icon among them), marks, labels and
// frame headings overlapping; and boxes, marks and the labels kept off a frame's edge (offEdge: the ones their writer
// put where they stand, a label part at an x and y and an edge's at at; and the ones of a part that may not straddle a
// frame itself, an icon and a bar) straddling a frame, told once for each edge crossed, a label by its box (5 wider
// each side than its text, with no background too, as for overlaps). Frames are not compared with one another, so a
// label heading a band across frames that cross it straddles them, as a box there does.
// LIMIT: the other labels are not kept off a frame's edge: an edge's with no at (in the middle of the edge, which may
// cross frames), an axis's (which may too), a graph edge's, and a label part's in its region of a Venn diagram, minding
// only circles. Keep them off too if one strays.
// LIMIT: the edges one part crosses are told in the order of their words (usererr.Sorted compares text), so at x 140
// comes before at x 20. Sort them by number if the order comes to matter.
// LIMIT: an edge's label is not measured against its own edge, so a label over a run little longer than itself
// hides the run and its marker (18 tall over a run 21 long). Refuse it if hidden edges come to mislead.
func (l *layout) checkPlacement() {
	l.checkOutside()
	solids := slices.Concat(l.boxes, l.marks, l.labels, l.heads)
	// LIMIT: every pair is compared (O(n²)), here and for edges. If diagrams of hundreds of parts get slow,
	// compare only the parts that share a cell of a grid.
	for i, a := range solids {
		for _, b := range solids[i+1:] {
			if sa, sb := shownRect(a), shownRect(b); sa.overlaps(sb) {
				o := overlapAxis(sa, sb)
				l.tell("diagram_overlap", []placed{{a.at, a.graph}, {b.at, b.graph}}, a.what, b.what, o.axis,
					num(o.a[0]), num(o.a[1]), num(o.b[0]), num(o.b[1]))
			}
		}
	}
	offEdge := slices.DeleteFunc(slices.Clone(l.labels), func(r rect) bool { return !r.offEdge })
	for _, b := range slices.Concat(l.boxes, l.marks, offEdge) {
		for _, f := range l.frames {
			if !shownRect(b).overlaps(shownRect(f)) {
				continue
			}
			things := []placed{{b.at, b.graph}, {f.at, f.graph}}
			for _, c := range edgesCrossed(b, f) {
				l.tell("diagram_straddle", things, b.what, f.what, c.axis, num(c.at), num(c.lo), num(c.hi))
			}
		}
	}
}

// checkOutside reports parts sticking out of the canvas, once for each axis they stick out on: a part written by hand
// itself, and the parts a tree or graph laid out as one, at the tree or graph (laidOutside).
func (l *layout) checkOutside() {
	canvas := shownRect(l.canvas())
	var laid []*laidSpan
	for _, r := range slices.Concat(l.boxes, l.marks, l.labels, l.frames, l.areas, l.strokes) {
		at, kind, err := laidBy(r)
		if err != nil {
			l.fail(err)
			return
		}
		if at == "" {
			for _, o := range outsideOn(shownRect(r), canvas) {
				l.problem(r.at, "diagram_outside", r.what, num(l.w), num(l.h), o.axis, num(o.lo), num(o.hi))
			}
			continue
		}
		i := slices.IndexFunc(laid, func(s *laidSpan) bool { return s.at == at })
		if i < 0 {
			laid = append(laid, &laidSpan{at: at, kind: kind, raw: r, shown: shownRect(r)})
			continue
		}
		laid[i].add(r)
	}
	for _, s := range laid {
		l.laidOutside(s, canvas)
	}
	for _, r := range l.strays {
		for _, o := range outsideOn(shownRect(r), canvas) {
			l.problem(r.at, "diagram_outside", r.what, num(l.w), num(l.h), o.axis, num(o.lo), num(o.hi))
		}
	}
}

// laidBy is the pointer of the tree or graph that laid r out, and which ("tree" or "graph"); "" for one written by
// hand. A pointer of no part is floe's failure.
func laidBy(r rect) (at, kind string, err error) {
	if r.graph != "" {
		return r.graph, "graph", nil
	}
	part, tree, err := partOf(r.at)
	if err != nil || !tree {
		return "", "", err
	}
	return pointer(part) + "/tree", "tree", nil
}

// laidSpan is where the parts one tree or graph laid out reach, on each axis: raw as laid out, shown at the numbers
// inspect shows, which the checks compare. It holds the least and the most on each axis, of the same numbers
// outsideOn compares, so that it sticks out on an axis exactly when one of them does.
type laidSpan struct {
	at, kind   string
	raw, shown rect
}

func (s *laidSpan) add(r rect) {
	grow := func(a *rect, b rect) {
		x0, y0 := min(a.x, b.x), min(a.y, b.y)
		x1, y1 := max(a.x+a.w, b.x+b.w), max(a.y+a.h, b.y+b.h)
		a.x, a.y, a.w, a.h = x0, y0, x1-x0, y1-y0
	}
	grow(&s.raw, r)
	grow(&s.shown, shownRect(r))
}

// laidOutside tells, for each axis the parts of s stick out of canvas on, where they all span and the x or y of the
// tree or graph (its spec's, which moves all it laid out by as much) that brings them in: a range (open: with the
// canvas's size left out, which reaches right and down, the least alone; high: or a canvas grown to their end); or,
// longer than a size written, the size that holds them and the x or y that leaves 20 at each end. The range's ends
// are of the numbers as laid out, the least rounded up and the most down, so that either, written, brings them in at
// the numbers inspect shows.
func (l *layout) laidOutside(s *laidSpan, canvas rect) {
	out := outsideOn(s.shown, canvas)
	if len(out) == 0 {
		return
	}
	part, _, err := partOf(s.at)
	if err == nil && (l.s == nil || part >= len(l.s.Parts)) {
		//nolint:err113 // floe's own
		err = fmt.Errorf("diagram: %s laid out parts off the canvas, and is no part of the spec", s.at)
	}
	if err != nil {
		l.fail(err)
		return
	}
	var at [2]float64
	switch p := l.s.Parts[part]; {
	case p.Tree != nil:
		at = [2]float64{p.Tree.X, p.Tree.Y}
	case p.Graph != nil:
		at = [2]float64{p.Graph.X, p.Graph.Y}
	default:
		//nolint:err113 // floe's own
		l.fail(fmt.Errorf("diagram: %s laid out parts off the canvas, and is no tree or graph", s.at))
		return
	}
	written := [2]bool{l.s.Width != 0, l.s.Height != 0}
	for _, o := range out {
		axis := slices.Index([]string{"x", "y"}, o.axis)
		size, name := canvas.size(axis), []string{"width", "height"}[axis]
		raw := [2]float64{s.raw.lo(axis), s.raw.lo(axis) + s.raw.size(axis)}
		least := math.Ceil((at[axis]-raw[0])*100-1e-6) / 100
		most := math.Floor((at[axis]+size-raw[1])*100+1e-6) / 100
		long := hundredths(o.hi - o.lo)
		told := []any{s.kind, num(l.w), num(l.h), o.axis, num(o.lo), num(o.hi)}
		switch {
		case !written[axis]:
			l.problem(s.at, "diagram_laid_open", append(told, o.axis, num(least))...)
		// LIMIT: no x or y of hundredths brings in a span as long as the canvas at inspect's numbers when the least is
		// rounded up past the most (width 119.99, a tree's x 50.225); it is told too long, the length then the size.
		case long > size+eps || least > most:
			grown := math.Ceil((raw[1]-raw[0])*100-1e-6)/100 + 40
			l.problem(s.at, "diagram_laid_long", append(told, num(long), num(size), name, num(grown), o.axis, num(least+20))...)
		case o.lo < -eps:
			l.problem(s.at, "diagram_laid_low", append(told, o.axis, num(least), num(most))...)
		default:
			l.problem(s.at, "diagram_laid_high", append(told, o.axis, num(least), num(most), name, num(o.hi))...)
		}
	}
}

// stickOut is an axis a part sticks out of the canvas on, and where the part spans on it.
type stickOut struct {
	axis   string
	lo, hi float64
}

// outsideOn are the axes on which a sticks out of c, inside's comparison taken an axis at a time: a is inside c
// when there are none.
func outsideOn(a, c rect) []stickOut {
	var out []stickOut
	for axis, name := range []string{"x", "y"} {
		lo, hi := a.lo(axis), a.lo(axis)+a.size(axis)
		if lo < c.lo(axis)-eps || hi > c.lo(axis)+c.size(axis)+eps {
			out = append(out, stickOut{name, lo, hi})
		}
	}
	return out
}

// edgeCrossed is an edge of a frame across a part: where it stands on axis, and where the part spans on it.
type edgeCrossed struct {
	axis       string
	at, lo, hi float64
}

// edgesCrossed are the edges of frame f that a, overlapping f, runs across, at the numbers inspect shows. An end within
// eps of an edge does not cross it: a sum of those numbers is off by float error.
func edgesCrossed(a, f rect) []edgeCrossed {
	var out []edgeCrossed
	a, f = shownRect(a), shownRect(f)
	for axis, name := range []string{"x", "y"} {
		lo, hi := a.lo(axis), a.lo(axis)+a.size(axis)
		for _, at := range []float64{f.lo(axis), f.lo(axis) + f.size(axis)} {
			if lo < at-eps && at+eps < hi {
				out = append(out, edgeCrossed{name, at, lo, hi})
			}
		}
	}
	return out
}

// overlapTold is the axis an overlap is told on, and where each of the two spans on it.
type overlapTold struct {
	axis string
	a, b [2]float64
}

// overlapAxis is the axis on which the least move parts a and b, rects as inspect shows them that overlap, x when y
// needs no less beyond eps: a move is a sum of those numbers, off by float error.
func overlapAxis(a, b rect) overlapTold {
	move := func(axis int) float64 {
		return min(a.lo(axis)+a.size(axis)-b.lo(axis), b.lo(axis)+b.size(axis)-a.lo(axis))
	}
	axis := 0
	if move(1) < move(0)-eps {
		axis = 1
	}
	span := func(r rect) [2]float64 { return [2]float64{r.lo(axis), r.lo(axis) + r.size(axis)} }
	return overlapTold{[]string{"x", "y"}[axis], span(a), span(b)}
}

// checkEdges reports edges running through boxes, labels or frame headings: an edge across a label hides part
// of it behind the label's background, and one across text without a background strikes through it. An edge sharing a
// line with another's label passes (sharesLabel).
func (l *layout) checkEdges() {
	for _, p := range l.paths {
		for _, r := range l.throughs(p) {
			if l.sharesLabel(p, r) {
				continue
			}
			l.tell("diagram_runs_through", []placed{{p.at, p.graph}, {r.at, r.graph}}, p.what, r.what)
		}
	}
}

// throughs are the parts, then the texts but its own label, that p runs through.
func (l *layout) throughs(p path) []rect {
	var out []rect
	for _, b := range l.boxes {
		if p.runsThrough(b) {
			out = append(out, b)
		}
	}
	for i, r := range l.labels {
		if i != p.own && p.runsThrough(r) {
			out = append(out, r)
		}
	}
	for _, r := range l.heads {
		if p.runsThrough(r) {
			out = append(out, r)
		}
	}
	return out
}

// sharesLabel reports whether p may run through r: r is the label of another edge written by hand, the two go to one
// part named alike or come from one, p's ends stand off r, and all of p in r lies on a run of the other from side to
// side of r, unless the other edge's runs meet a label of p, when neither label could be told from the other. Only the
// final check asks: an edge floe moves still keeps off every label.
// LIMIT: the label of a shared run reads as either edge's, as its writer asked. Refuse it if that comes to mislead.
// LIMIT: edges from one part that meet, share a run and part again pass too, though no join or parting. Refuse them if
// their labels come to mislead.
// LIMIT: only runs across and down on exactly one line, along one run of the label's edge: a slanting run, or a label
// over a point of via, is refused. Take them in if writers come to need them.
// LIMIT: a label left by an edge floe moves off it refuses the other in the usual words, not saying the move: a via
// keeps the edge there. Say the move if writers come to miss that.
func (l *layout) sharesLabel(p path, r rect) bool {
	i := slices.Index(l.labels, r)
	if i < 0 {
		return false
	}
	at := slices.IndexFunc(l.paths, func(o path) bool { return o.own == i })
	if at < 0 {
		return false
	}
	own := l.paths[at]
	if !p.sameWay(own) || (p.own >= 0 && own.runsThrough(l.labels[p.own])) {
		return false
	}
	r = shownRect(r)
	return p.endsOff(r) && !slices.ContainsFunc(p.segs, func(s seg) bool {
		s = shownSeg(s)
		return crossedBy(s, r) && !slices.ContainsFunc(own.segs, func(o seg) bool { return onOwnRun(s, shownSeg(o), r) })
	})
}

// sameWay reports whether p and q go to one name or come from one: never an edge of a graph or tree, ending at points.
func (p path) sameWay(q path) bool {
	return (p.ends[0] != "" && p.ends[0] == q.ends[0]) || (p.ends[1] != "" && p.ends[1] == q.ends[1])
}

// onOwnRun reports whether s and o lie on one line across or down, o from side to side of r as crossedBy measures it.
func onOwnRun(s, o seg, r rect) bool {
	a := runAlong(s)
	start, size := r.x, r.w
	if a == 1 {
		start, size = r.y, r.h
	}
	return s[3-a] == s[1-a] && o[1-a] == s[1-a] && o[3-a] == s[1-a] &&
		min(o[a], o[a+2]) <= start+1+eps && max(o[a], o[a+2]) >= start+size-1-eps
}

// endsOff reports whether p's two ends stand off r by the longest marker's length, so that no marker hides behind it.
func (p path) endsOff(r rect) bool {
	m := longestMark()
	off := func(x, y float64) bool {
		return x <= r.x-m+eps || x >= r.x+r.w+m-eps || y <= r.y-m+eps || y >= r.y+r.h+m-eps
	}
	first, last := shownSeg(p.segs[0]), shownSeg(p.segs[len(p.segs)-1])
	return off(first[0], first[1]) && off(last[2], last[3])
}

// canvas is the canvas as a rect, for what must stay within it.
func (l *layout) canvas() rect {
	return rect{x: 0, y: 0, w: l.w, h: l.h, what: "", at: ""}
}

// checkCrossings reports edges crossing like an X, unless one of them allows it.
// LIMIT: edges overlapping along a stretch pass (a ↔ drawn on purpose); refuse them if accidental overlaps mislead.
func (l *layout) checkCrossings() {
	for a, b := range l.crossPairs() {
		if x, y, ok := firstCrossing(a.shown(), b.shown()); ok {
			l.tell("diagram_crossing", []placed{{a.at, a.graph}, {b.at, b.graph}}, a.what, b.what, num(x), num(y))
		}
	}
}

// crossPairs are the pairs of edges checkCrossings compares, one at a time: not two of one graph, whose crossings
// its layout keeps to those of its ranks' order, nor one allowed to cross.
func (l *layout) crossPairs() iter.Seq2[path, path] {
	return func(yield func(path, path) bool) {
		for i, a := range l.paths {
			for _, b := range l.paths[i+1:] {
				if !crossable(a, b) {
					continue
				}
				if !yield(a, b) {
					return
				}
			}
		}
	}
}

// crossable reports whether a and b are told when they cross: not two of one graph, whose crossings its layout
// keeps to those of its ranks' order, nor one allowed to cross.
func crossable(a, b path) bool {
	return !a.crossing && !b.crossing && (a.graph == "" || a.graph != b.graph)
}

// crosses reports whether a crosses b, as checkCrossings tells it.
func crosses(a, b path) bool {
	if !crossable(a, b) {
		return false
	}
	_, _, ok := firstCrossing(a, b)
	return ok
}

// placed is where a thing is written, and the graph that laid it out ("" for one written by hand).
type placed struct{ at, graph string }

// graphKeys are the words of the mistakes their writer cannot mend where the things that make them are written,
// but only by moving what laid them out, by its x and y: of two things or more that graphs laid out (two that a tree
// laid out are told as written by hand).
var graphKeys = map[string]string{
	"diagram_overlap":      "diagram_graph_overlap",
	"diagram_runs_through": "diagram_graph_through",
	"diagram_crossing":     "diagram_graph_crossing",
	"diagram_straddle":     "diagram_graph_straddle",
}

// tell tells the mistake of key that two things or more make: at the one written by hand (no graph's nor tree's)
// written last, of the greatest part (of one part, the first given), as the one added or moved last most often made
// it; with none, at the one a tree laid out written last so (two that a tree laid out are told as written by hand);
// when graphs laid them all out, at the first's graph, in the words of graphKeys that say to move it; a key with no
// such words is floe's failure. Two things of one graph meet only by a fault of its layout, which no writer can mend:
// floe's failure.
// LIMIT: a mistake two things make named in the same words twice (two boxes of one text) told at one place with the
// same numbers is told once (usererr.Tell), where it was told at each before; name them if one comes to need both.
func (l *layout) tell(key string, things []placed, args ...any) {
	at, err := toldAt(things)
	if err != nil {
		l.fail(err)
		return
	}
	if at >= 0 {
		l.problem(things[at].at, key, args...)
		return
	}
	if !slices.ContainsFunc(things, func(t placed) bool { return t.graph != things[0].graph }) {
		l.fail(fmt.Errorf("diagram: the graph at %s laid out a mistake of its own, %s %v", //nolint:err113 // floe's own
			things[0].graph, key, args))
		return
	}
	laid, ok := graphKeys[key]
	if !ok {
		l.fail(fmt.Errorf("diagram: %s has no words for things a tree or graph laid out", key)) //nolint:err113 // floe's own
		return
	}
	l.problem(things[0].graph, laid, args...)
}

// toldAt is the index in things of the one tell tells a mistake at: the one written by hand written last, of the
// greatest part (of one part, the first given); with none, the one a tree laid out written last so; -1 when graphs
// laid them all out. A pointer of no part is floe's failure.
func toldAt(things []placed) (int, error) {
	at, part, hand := -1, 0, false
	for i, t := range things {
		if t.graph != "" {
			continue
		}
		p, isTree, err := partOf(t.at)
		if err != nil {
			return 0, err
		}
		if at < 0 || !isTree && !hand || !isTree == hand && p > part {
			at, hand, part = i, !isTree, p
		}
	}
	return at, nil
}

// fail keeps err as l's failure, unless one is kept already.
func (l *layout) fail(err error) {
	if l.failure == nil {
		l.failure = err
	}
}

// partOf is the index of the part at points to, a JSON pointer floe made under #/parts, and whether a tree laid it out;
// a pointer of no part is floe's failure.
func partOf(at string) (part int, tree bool, err error) {
	rest, ok := strings.CutPrefix(at, "#/parts/")
	n, more, _ := strings.Cut(rest, "/")
	part, err = strconv.Atoi(n)
	if !ok || err != nil {
		return 0, false, fmt.Errorf("diagram: a mistake at %q, of no part", at) //nolint:err113 // floe's own
	}
	return part, more == "tree" || strings.HasPrefix(more, "tree/"), nil
}

func (p path) runsThrough(r rect) bool {
	r = shownRect(r)
	return slices.ContainsFunc(p.segs, func(s seg) bool { return crossedBy(shownSeg(s), r) })
}

// firstCrossing finds where a run of a first crosses a run of b, rounded to whole units.
func firstCrossing(a, b path) (x, y float64, ok bool) {
	for _, s := range a.segs {
		for _, q := range b.segs {
			if x, y, ok := crossing(s, q); ok {
				return math.Floor(x + 0.5), math.Floor(y + 0.5), true
			}
		}
	}
	return 0, 0, false
}

// crossing returns where two runs cross like an X. Parallel runs (sharing a stretch included) and runs touching
// at an end (a branch, a join, a corner) do not cross.
func crossing(s, q seg) (x, y float64, ok bool) {
	x1, y1, x2, y2 := s[0], s[1], s[2], s[3]
	x3, y3, x4, y4 := q[0], q[1], q[2], q[3]
	den := (x2-x1)*(y4-y3) - (y2-y1)*(x4-x3)
	if math.Abs(den) < 1e-9 {
		return 0, 0, false
	}
	t := ((x3-x1)*(y4-y3) - (y3-y1)*(x4-x3)) / den
	u := ((x3-x1)*(y2-y1) - (y3-y1)*(x2-x1)) / den
	const e = 1e-6
	if t <= e || t >= 1-e || u <= e || u >= 1-e {
		return 0, 0, false
	}
	return x1 + t*(x2-x1), y1 + t*(y2-y1), true
}

// region is an area of a Venn diagram: inside the circles of in, outside the others.
type region struct {
	in, out []circle
}

// roomOf is how far inside the region r is: the least of R less the distance of each corner, for each circle of
// in, and of the distance of r's nearest point, less R, for each of out; negative when it is outside.
func (g region) roomOf(r rect) float64 {
	least := math.Inf(1)
	for _, c := range g.in {
		for _, p := range [4][2]float64{{r.x, r.y}, {r.x + r.w, r.y}, {r.x, r.y + r.h}, {r.x + r.w, r.y + r.h}} {
			least = min(least, c.R-math.Hypot(p[0]-c.CX, p[1]-c.CY))
		}
	}
	for _, c := range g.out {
		nx, ny := min(max(c.CX, r.x), r.x+r.w), min(max(c.CY, r.y), r.y+r.h)
		least = min(least, math.Hypot(nx-c.CX, ny-c.CY)-c.R)
	}
	return least
}

// shortfall is how a region of circles that overlap holds no room for labels w by h (the labels of the region,
// stacked): the widest labels that fit there as they are stacked (width, in hundredths: 0 when not even each of
// them of one letter does, which no text is narrower than), and by how much more r every circle of the region, grown
// alike, makes room for them while each stays on the canvas (grow, in hundredths: -1 when none does). Each is what
// the tries that place labels find, so that a label mended by it is placed.
// LIMIT: each region told so takes its own searches, of the grid of up to 501 points a side each, so drawing grows
// with how many are told and how large their circles are: 1.7 seconds for 7 regions of circles of r 1000 on
// 4200x4200, 8.9 for 25 such circles each told, 20 for 50. Past the 30 a drawing may take (guard.Time) it stops,
// and no region is told.
type shortfall struct {
	w, h        float64
	width, grow int
	moved       moving // when grow is -1: the growth that makes room once everything moves, if any
}

// none is no moving found.
var none = moving{n: 0, dx: 0, dy: 0, w: 0, h: 0, canvas: false, found: false}

// moving is a growth of every circle of a region alike, n, that makes room once everything is moved dx right and dy
// down, on a canvas w by h or larger when canvas is set (the canvas written being too small); all in hundredths.
type moving struct {
	n, dx, dy, w, h int
	canvas, found   bool
}

// noRoom is why labels w by h, none narrower than least, find no room in g on canvas: two circles of in apart, or
// else the shortfall.
func (g region) noRoom(w, h, least float64, canvas rect) ([]circle, shortfall) {
	if two := g.apart(); two != nil {
		return two, shortfall{w: w, h: h, width: 0, grow: -1, moved: none}
	}
	f := shortfall{w: w, h: h, width: g.widest(w, h, least, canvas), grow: g.growth(w, h, canvas), moved: none}
	if f.grow < 0 {
		f.moved = g.moving(w, h, canvas)
	}
	return nil, f
}

// grownBy is g with every circle of in grown by d hundredths and every circle moved dx right and dy down.
func (g region) grownBy(d, dx, dy int) region {
	shift := func(c circle) circle {
		c.CX += float64(dx) / 100
		c.CY += float64(dy) / 100
		return c
	}
	in, out := make([]circle, len(g.in)), make([]circle, len(g.out))
	for i, c := range g.in {
		c = shift(c)
		c.R += float64(d) / 100
		in[i] = c
	}
	for i, c := range g.out {
		out[i] = shift(c)
	}
	return region{in: in, out: out}
}

// onCanvas is whether every circle of g is on canvas, as checkOutside sees it.
func (g region) onCanvas(canvas rect) bool {
	for _, c := range slices.Concat(g.in, g.out) {
		if outsideOn(shownRect(circleArea(c, "")), shownRect(canvas)) != nil {
			return false
		}
	}
	return true
}

// moving is the least growth alike, in hundredths, that makes room for labels w by h in g on no canvas (leastFree),
// and how far everything moves right and down, and how large a canvas written must be, for the circles grown by it
// to stay on the canvas: checked on the canvas told (a side left out unbounded) before it is told, and not found
// when that fails, or when leastFree finds none.
// LIMIT: past a grid's range of 2000 its points are more than 4 apart and room need not grow with the circles: a
// growth found there may be more than the least, or fail the check and be told none.
func (g region) moving(w, h float64, canvas rect) moving {
	hi, ok := g.leastFree(w, h)
	if !ok {
		return none
	}
	// On an axis where the grown circles stand left of 0 or above it, everything moves by as much, and no less than
	// the growth, so that a circle that was on the canvas keeps the room it had from its edge (a line on the edge is
	// cut in half); on the other axis, not at all. In whole hundredths, rounded to a millionth first, so that a float's
	// error does not round one up.
	up := func(v float64) int { return int(math.Ceil(math.Round(v*1e8) / 1e6)) }
	grown := g.grownBy(hi, 0, 0)
	left, top, right, bottom := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, c := range slices.Concat(grown.in, grown.out) {
		left, top = min(left, c.CX-c.R), min(top, c.CY-c.R)
		right, bottom = max(right, c.CX+c.R), max(bottom, c.CY+c.R)
	}
	move := func(below float64) int {
		if n := up(below); n > 0 {
			return max(n, hi)
		}
		return 0
	}
	mv := moving{n: hi, dx: move(-left), dy: move(-top), w: 0, h: 0, canvas: false, found: false}
	mv.w, mv.h = up(right)+mv.dx, up(bottom)+mv.dy
	// A canvas told is as much larger than the circles' right and bottom as they stand from its left and top once
	// moved, so that the far edges keep room too; whether one is told is of the circles alone.
	down := func(v float64) int { return int(math.Floor(math.Round(v*1e8) / 1e6)) }
	roomW, roomH := max(0, down(left)+mv.dx), max(0, down(top)+mv.dy)
	told := canvas
	short := func(need int, side float64) bool { return !math.IsInf(side, 1) && float64(need)/100 > side }
	if short(mv.w, canvas.w) || short(mv.h, canvas.h) {
		mv.canvas = true
		// A side written is told as written when it is enough; one left out is told what the circles need with that
		// room, which the canvas floe draws reaches (it pads what is drawn).
		mv.w, mv.h = mv.w+roomW, mv.h+roomH
		if !math.IsInf(canvas.w, 1) {
			mv.w = max(mv.w, up(canvas.w))
			told.w = float64(mv.w) / 100
		}
		if !math.IsInf(canvas.h, 1) {
			mv.h = max(mv.h, up(canvas.h))
			told.h = float64(mv.h) / 100
		}
	}
	moved := g.grownBy(mv.n, mv.dx, mv.dy)
	mv.found = moved.fits(w, h, told) && moved.onCanvas(told)
	return mv
}

// leastFree is the least growth alike, in hundredths, that makes room for labels w by h in g on no canvas: everything
// moved far right and down, the canvas unbounded; false when none to 671,088.64 does, tried doubling.
func (g region) leastFree(w, h float64) (int, bool) {
	// In hundredths: everything moved 4,000,000 right and down.
	const far, most = 400_000_000, 1 << 26
	free := rect{x: 0, y: 0, w: math.Inf(1), h: math.Inf(1), what: "", at: ""}
	fits := func(d int) bool { return g.grownBy(d, far, far).fits(w, h, free) }
	// Moving alone may make room: the circles were off the canvas.
	if fits(0) {
		return 0, true
	}
	hi := 1
	for !fits(hi) {
		if hi *= 2; hi > most {
			return 0, false
		}
	}
	lo := hi / 2
	for hi-lo > 1 {
		if m := (lo + hi) / 2; fits(m) {
			hi = m
		} else {
			lo = m
		}
	}
	return hi, true
}

// fits is whether labels w by h find room in g on canvas, as place tries them: whether a point of the grid has more
// room than eps, told at the first one, and each point's room measured no further than it takes to fall to eps.
func (g region) fits(w, h float64, canvas rect) bool {
	x0, y0, x1, y1 := g.overlap()
	mx, my := (x0+x1)/2, (y0+y1)/2
	ys := grid(y0, y1, my, canvas.h)
	for _, px := range grid(x0, x1, mx, canvas.w) {
		for _, py := range ys {
			if g.roomAbove(rect{x: px - w/2, y: py - h/2, w: w, h: h, what: "", at: ""}) {
				return true
			}
		}
	}
	return false
}

// roomAbove is whether roomOf r is more than eps, stopping at the first circle that leaves eps or less.
func (g region) roomAbove(r rect) bool {
	for _, c := range g.in {
		for _, p := range [4][2]float64{{r.x, r.y}, {r.x + r.w, r.y}, {r.x, r.y + r.h}, {r.x + r.w, r.y + r.h}} {
			if c.R-math.Hypot(p[0]-c.CX, p[1]-c.CY) <= eps {
				return false
			}
		}
	}
	for _, c := range g.out {
		nx, ny := min(max(c.CX, r.x), r.x+r.w), min(max(c.CY, r.y), r.y+r.h)
		if math.Hypot(nx-c.CX, ny-c.CY)-c.R <= eps {
			return false
		}
	}
	return true
}

// widest is the widest labels, h high, that fit in g, in hundredths: lo fits and hi does not while it halves them,
// as the room of each point the grid tries shrinks as the labels widen (the grid is of the circles and the canvas
// alone); 0 when labels as narrow as least do not.
func (g region) widest(w, h, least float64, canvas rect) int {
	lo, hi := int(math.Floor(least*100)), int(math.Ceil(w*100))
	if hi <= lo || !g.fits(least, h, canvas) {
		return 0
	}
	for hi-lo > 1 {
		if m := (lo + hi) / 2; g.fits(float64(m)/100, h, canvas) {
			lo = m
		} else {
			hi = m
		}
	}
	return lo
}

// growth is by how much more r, in hundredths, every circle of g grown alike makes room for labels w by h, each
// staying on the canvas as checkOutside sees it: the most it may grow is found first, and then the least that makes
// room, lo not making it and hi making it; -1 when the most does not (one on no canvas already).
// LIMIT: room grows with the circles only while the grid's points are 4 apart (its range within the canvas up to
// 2000): past that a smaller growth may make room too, which this does not tell. Neither does it tell how much an
// outside circle must shrink.
func (g region) growth(w, h float64, canvas rect) int {
	grown := func(d int) region {
		in := make([]circle, len(g.in))
		for i, c := range g.in {
			c.R += float64(d) / 100
			in[i] = c
		}
		return region{in: in, out: g.out}
	}
	onCanvas := func(d int) bool { return region{in: grown(d).in, out: nil}.onCanvas(canvas) }
	if !onCanvas(0) {
		return -1
	}
	// The most: a circle stays on the canvas no further than its centre is from the canvas's left or top.
	most, past := 0, 1
	for _, c := range g.in {
		past = max(past, int(math.Ceil(max(c.CX, c.CY)*100))+1)
	}
	for past-most > 1 {
		if m := (most + past) / 2; onCanvas(m) {
			most = m
		} else {
			past = m
		}
	}
	if !grown(most).fits(w, h, canvas) {
		return -1
	}
	lo, hi := 0, most
	for hi-lo > 1 {
		if m := (lo + hi) / 2; grown(m).fits(w, h, canvas) {
			hi = m
		} else {
			lo = m
		}
	}
	return hi
}

// apart is the first two circles of in, by name, that share no area (one inside the other shares it), at the
// numbers inspect shows; none when every two share some.
// LIMIT: three circles that each overlap the others may still have no area in all of them; their label is told
// short, as one of a narrow area is.
func (g region) apart() []circle {
	in := byName(g.in)
	for i, a := range in {
		for _, b := range in[i+1:] {
			if math.Hypot(hundredths(a.CX)-hundredths(b.CX), hundredths(a.CY)-hundredths(b.CY)) >=
				hundredths(a.R)+hundredths(b.R)-eps {
				return []circle{a, b}
			}
		}
	}
	return nil
}

func byName(cs []circle) []circle {
	return slices.SortedFunc(slices.Values(cs), func(a, b circle) int { return strings.Compare(a.Name, b.Name) })
}

// regionOf is the region of the circles named in, telling a name that is no circle; false when there is one.
func (l *layout) regionOf(at string, in []string) (region, bool) {
	var g region
	ok := true
	for _, name := range in {
		c, found := l.circles[name]
		if !found {
			l.problem(at, "diagram_label_not_circle", name)
			ok = false
			continue
		}
		g.in = append(g.in, c)
	}
	// Every other circle is outside the region, one of no name too.
	for _, p := range l.s.Parts {
		if c := p.Circle; c != nil && (c.Name == "" || !slices.Contains(in, c.Name)) {
			g.out = append(g.out, *c)
		}
	}
	return g, ok
}

// addLabel places a label: where it says, or, with in alone, in its region of a Venn diagram, below the labels
// placed there before it; one at a place that says in is checked to be in that region, all of it. One with in stands
// on a circle's colour, so it has no box unless it says plain: false.
// LIMIT: a line one may cross (a divider, a lifeline) or raw's shape over a label with no box runs over its text, as
// only edges are told running through labels; tell them too if they are drawn there.
func (l *layout) addLabel(lb *label, at string) {
	anchor := cmpOr(lb.Anchor, "middle")
	plain := lb.In != nil
	if lb.Plain != nil {
		plain = *lb.Plain
	}
	var g region
	if lb.In != nil {
		var ok bool
		if g, ok = l.regionOf(at, lb.In); !ok {
			return
		}
	}
	if lb.X != nil {
		i := l.label(at, "", lb.Text, *lb.X, *lb.Y, anchor, plain, lb.Strong)
		// One out of its region is told so, and not again for a frame's edge it straddles.
		if lb.In != nil && g.shown().roomOf(shownRect(l.labels[i])) < -eps {
			l.problem(at, "diagram_label_region", l.labels[i].what, strings.Join(lb.In, ", "))
			return
		}
		l.labels[i].offEdge = true
		return
	}
	names := strings.Join(lb.In, ", ")
	x, y, st := l.place(lb, g)
	who := labelWho("", lb.Text, labelClass(lb.Strong))
	switch {
	case !st.tried:
		// LIMIT: this is before apart, so a label of circles apart whose boxes overlap off the canvas is told sticking
		// out (a{-100,-100,r50}, b{-25,-25,r50}), and apart only once the circles are in it.
		// LIMIT: the span told is of where the circles' boxes all overlap, not of the label, which is placed
		// nowhere. Tell the label's own if a writer comes to need it.
		stray := st.area
		stray.what, stray.at = who, at
		l.strays = append(l.strays, stray)
		return
	case st.apart != nil:
		a, b := st.apart[0], st.apart[1]
		l.problem(at, "diagram_label_apart", who, names, num(st.short.w), num(st.short.h), circleArea(a, "").what,
			circleArea(b, "").what)
		return
	case !st.found:
		f := st.short
		hundredth := func(v int) string { return num(float64(v) / 100) }
		key, args := "diagram_label_no_room", []any{hundredth(f.width)}
		if f.width == 0 {
			key, args = "diagram_label_no_room_high", []any{num(f.h)}
		}
		mv := f.moved
		switch {
		case f.grow >= 0:
			args = append(args, hundredth(f.grow))
		case mv.found && mv.canvas:
			key += "_canvas"
			args = append(args, hundredth(mv.n), hundredth(mv.dx), hundredth(mv.dy), hundredth(mv.w), hundredth(mv.h))
		case mv.found:
			key += "_moved"
			args = append(args, hundredth(mv.n), hundredth(mv.dx), hundredth(mv.dy))
		default:
			key += "_none"
		}
		l.problem(at, key, append([]any{who, names, num(f.w), num(f.h)}, args...)...)
		return
	}
	l.label(at, "", lb.Text, x, y, "middle", plain, lb.Strong)
}

// place finds where a label placed by its region goes: the labels of one region are stacked, the first above,
// and placed as one block where it keeps the most room; the block is placed once, for its first label.
// LIMIT: points 4 apart are tried, and at most 501 a side of where the circles all are within the canvas; try
// them closer if a region narrow enough to slip between comes to matter.
func (l *layout) place(lb *label, g region) (x, y float64, st stack) {
	key := regionKey(lb.In)
	st = l.stacks[key]
	if st.next == 0 {
		w := 0.0
		for _, m := range st.labels {
			w = max(w, labelWidth(m.Text, m.Strong))
		}
		h := labelH * float64(len(st.labels))
		x0, y0, x1, y1 := g.overlap()
		// Whether any of it is in the canvas is told at the numbers inspect shows, as the checks compare: one
		// sticking out has an axis that checkPlacement tells.
		sx0, sy0, sx1, sy1 := hundredths(x0), hundredths(y0), hundredths(x1), hundredths(y1)
		st.area = rect{x: sx0, y: sy0, w: sx1 - sx0, h: sy1 - sy0, what: "", at: ""}
		st.tried = sx0 >= sx1 || sy0 >= sy1 ||
			max(sx0, 0) < min(sx1, hundredths(l.w)) && max(sy0, 0) < min(sy1, hundredths(l.h))
		var best float64
		best, st.x, st.top = g.mostOn(w, h, l.canvas())
		// A region whose most room is eps or less holds no label: floe places none touching an edge.
		st.found = best > eps
		if !st.found {
			// No text is narrower than one letter.
			least := 0.0
			for _, m := range st.labels {
				least = max(least, labelWidth(Text{"en": "x"}, m.Strong))
			}
			st.apart, st.short = g.noRoom(w, h, least, l.canvas())
		}
	}
	n := st.next
	st.next++
	l.stacks[key] = st
	return st.x, st.top + labelH*float64(n) + labelH/2, st
}

// overlap is where the circles of g's in all are: their boxes' overlap, in no order of in.
func (g region) overlap() (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = math.Inf(-1), math.Inf(-1), math.Inf(1), math.Inf(1)
	for _, c := range g.in {
		x0, y0, x1, y1 = max(x0, c.CX-c.R), max(y0, c.CY-c.R), min(x1, c.CX+c.R), min(y1, c.CY+c.R)
	}
	return x0, y0, x1, y1
}

// mostOn is the most room of labels w by h in g on canvas, and where they go (most), tried at the points of a grid
// over where the circles of in all are, those within the canvas alone: a label sticks out when none of it has room
// in the canvas. Circles whose boxes do not overlap hold no room, wherever they are.
func (g region) mostOn(w, h float64, canvas rect) (best, x, top float64) {
	x0, y0, x1, y1 := g.overlap()
	mx, my := (x0+x1)/2, (y0+y1)/2
	return g.most(grid(x0, x1, mx, canvas.w), grid(y0, y1, my, canvas.h), w, h, mx, my)
}

// grid is at most 501 points from lo to hi within 0 and size, step apart, step being 4 or more: counted from mid,
// the middle of lo and hi, so that mid is one when the canvas holds it, and the canvas cutting the range moves no
// point while step is 4; or, when the range the canvas leaves holds no point mid and whole steps away, the one
// point where the canvas cuts it.
// LIMIT: step grows with the range within the canvas past 2000, so the canvas cutting it moves the points there.
func grid(lo, hi, mid, size float64) []float64 {
	from, to := max(lo, 0), min(hi, size)
	if from > to {
		return nil
	}
	step := max(4, (to-from)/500)
	// Each point is mid and a whole number of steps, so that mid itself is one exactly.
	first := math.Ceil((from - mid) / step)
	if mid+first*step > to {
		return []float64{from}
	}
	var out []float64
	for i := range 501 {
		p := mid + (first+float64(i))*step
		if p > to {
			break
		}
		out = append(out, p)
	}
	return out
}

// most is the room of the point of xs and ys where a block w by h, centred on it, keeps the most room, and where
// the block goes then (its middle and top), negative for none of room and -Inf for no point: of points of one room,
// the one nearest mx, my, the middle of the circles' boxes, as room told by the point of a box nearest a circle is
// one while the box covers its centre, and a label stays on the axis of a Venn diagram of one, the middle being a
// point of the grid.
// LIMIT: the label stands on the axis only when the circles in and out of its region are all symmetric about it and
// the most room is not split into two points either side of it: then the left one is picked, off the axis. Pick
// the point nearer the axis among those if diagrams need it.
func (g region) most(xs, ys []float64, w, h, mx, my float64) (best, x, top float64) {
	tries := make([]try, 0, len(xs)*len(ys))
	for _, px := range xs {
		for _, py := range ys {
			box := rect{x: px - w/2, y: py - h/2, w: w, h: h, what: "", at: ""}
			tries = append(tries, try{x: px, y: py, room: g.roomOf(box)})
		}
	}
	best, x, y := pick(tries, mx, my)
	return best, x, y - h/2
}

// try is a point a block is tried centred on, and the room it keeps there.
type try struct{ x, y, room float64 }

// pick is the most room of tries (negative when none has any, -Inf when there are none) and the first try of the
// nearest to mx, my of those within eps of it: room and nearness less than eps apart are one, measured from the most
// and the nearest, so that neither a float's rounding nor the order the tries come in picks one.
func pick(tries []try, mx, my float64) (best, x, y float64) {
	best = math.Inf(-1)
	for _, s := range tries {
		best = max(best, s.room)
	}
	near := math.Inf(1)
	for _, s := range tries {
		if s.room >= best-eps {
			near = min(near, math.Hypot(s.x-mx, s.y-my))
		}
	}
	for _, s := range tries {
		if s.room >= best-eps && math.Hypot(s.x-mx, s.y-my) <= near+eps {
			return best, s.x, s.y
		}
	}
	return best, 0, 0
}

// stack is the labels of one region of a Venn diagram placed by it, and where their block went.
type stack struct {
	labels []*label
	next   int
	x, top float64
	short  shortfall
	apart  []circle // two circles of the region that do not overlap, when the label finds no room for that
	tried  bool     // false when the box of where the circles all are has no area in the canvas: the label sticks out
	area   rect     // that box, its ends to a hundredth: where a label sticking out is told to span
	found  bool
}

func regionKey(in []string) string {
	return strings.Join(slices.Sorted(slices.Values(in)), "\x00")
}

// shown is g with its circles at the numbers inspect shows.
func (g region) shown() region {
	var o region
	for _, c := range g.in {
		o.in = append(o.in, c.shown())
	}
	for _, c := range g.out {
		o.out = append(o.out, c.shown())
	}
	return o
}

// shown is c at the numbers inspect shows.
func (c circle) shown() circle {
	c.CX, c.CY, c.R = hundredths(c.CX), hundredths(c.CY), hundredths(c.R)
	return c
}

// shown is p with its runs at the numbers inspect shows.
func (p path) shown() path {
	segs := make([]seg, len(p.segs))
	for i, s := range p.segs {
		segs[i] = shownSeg(s)
	}
	p.segs = segs
	return p
}
