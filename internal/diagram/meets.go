package diagram

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"floe/internal/usererr"
)

// meet is a mistake of two trees or graphs told at the one written later (at), in laidKeys' words, and the other.
type meet struct {
	at, with string
	told     *usererr.Error
}

// outsideKeys are the words laidOutside tells a tree or graph sticking out of the canvas in.
var outsideKeys = []string{
	"diagram_laid_open", "diagram_laid_long", "diagram_laid_low", "diagram_laid_low_at", "diagram_laid_high",
	"diagram_laid_high_at",
}

// meetTries is how many x or y, on each axis, are tried for a tree or graph that meets another.
const meetTries = 12

// tellMeets tells the mistakes of two trees or graphs, for each told at one of them, in one line with its sticking out
// of the canvas, when a move of it is found that leaves no mistake of it anywhere, drawn again: which it meets and in
// how many places, and the x or y to write, for each axis the nearest found. With none found they stay as they are.
// LIMIT: each move is checked with the other trees and graphs where they are: two told a move each may meet once both
// are moved (B meeting A, and C meeting B). Check them moved in turn if writers come to meet that.
// LIMIT: an edge written by hand may end at a tree's node and moves with it; that edge meeting a part written by hand
// or sticking out once moved is no mistake of the tree (none of its things), so the move passes. Check the edges that
// end at what moves if writers come to meet that.
// LIMIT: each x or y tried draws the whole spec again: 20 graphs of 6 boxes in a group, each meeting the next, are told
// in 2.2 s, 0.13 s with no move tried (20 trees of 6 nodes: 1.5 s). Draw only what stands near if that comes to matter.
func (l *layout) tellMeets() {
	if len(l.meets) == 0 {
		return
	}
	spans, hand, err := l.laid()
	if err != nil {
		l.fail(err)
		return
	}
	canvas := shownRect(l.canvas())
	drop := map[*usererr.Error]bool{}
	var lines usererr.List
	for _, s := range spans {
		mine := slices.DeleteFunc(slices.Clone(l.meets), func(m meet) bool { return m.at != s.at })
		if len(mine) == 0 {
			continue
		}
		at, moves, err := l.movesOf(s, spans, hand, canvas)
		if err != nil {
			l.fail(err)
			return
		}
		if len(moves) == 0 {
			continue
		}
		lines = append(lines, l.meetLine(s, at, moves, spans, mine, canvas))
		for _, m := range mine {
			drop[m.told] = true
		}
		for _, p := range l.problems {
			if p.At() == s.at && slices.Contains(outsideKeys, p.Key) {
				drop[p] = true
			}
		}
	}
	l.problems = append(slices.DeleteFunc(l.problems, func(p *usererr.Error) bool { return drop[p] }), lines...)
}

// movesOf are the x and y of s, laid out from at, that leave no mistake of it, none when no move tried does: from
// where it is brought inside the canvas (base), that alone, else on each axis the x or y that takes it past one of the
// other trees and graphs or a part written by hand, nearest first.
func (l *layout) movesOf(s *laidSpan, spans []*laidSpan, hand []rect, canvas rect) (at [2]float64, moves [][2]float64,
	err error,
) {
	part, at, err := l.spanAt(s.at)
	if err != nil {
		return at, nil, err
	}
	base, ok := l.base(s, at, canvas)
	if !ok {
		return at, nil, nil
	}
	if base != at && l.clears(part, s.at, base) {
		return at, [][2]float64{base}, nil
	}
	shift := [2]float64{base[0] - at[0], base[1] - at[1]}
	m := s.shown
	m.x += shift[0]
	m.y += shift[1]
	var others []rect
	for _, o := range spans {
		if o != s {
			others = append(others, o.shown)
		}
	}
	for _, r := range hand {
		others = append(others, shownRect(r))
	}
	for axis := range 2 {
		if v, ok := l.firstClear(part, s, base, at, axis, m, others, canvas); ok {
			moved := base
			moved[axis] = v
			moves = append(moves, moved)
		}
	}
	return at, moves, nil
}

// meetLine is the line telling s's mistakes with other trees and graphs (mine), and its sticking out of canvas, with
// the moves of it, laid out from at, that leave none. Its arguments are words and numbers alone, as floe __draw copies
// them (usererr.Copy): the trees and graphs and the moves are written as inspect and the spec write them.
func (l *layout) meetLine(s *laidSpan, at [2]float64, moves [][2]float64, spans []*laidSpan, mine []meet,
	canvas rect,
) *usererr.Error {
	sets := make([]any, 0, len(moves))
	for _, mv := range moves {
		var xy []string
		if mv[0] != at[0] {
			xy = append(xy, "x: "+num(mv[0]))
		}
		if mv[1] != at[1] {
			xy = append(xy, "y: "+num(mv[1]))
		}
		sets = append(sets, strings.Join(xy, ", "))
	}
	met, n := meetsWith(spans, mine)
	key := "diagram_laid_meets"
	args := []any{s.kind, met, n}
	if len(outsideOn(s.shown, canvas)) > 0 {
		key += "_out"
		args = append(args, num(l.w), num(l.h))
	}
	if len(sets) > 1 {
		key += "_or"
	}
	return usererr.NewIn("", s.at, key, append(args, sets...)...)
}

// base is the x and y from which moves of s, laid out from at, are tried: at, but on each axis s sticks out of canvas
// on, the whole number nearest at that brings it in; false when none does.
func (l *layout) base(s *laidSpan, at [2]float64, canvas rect) ([2]float64, bool) {
	base := at
	for _, o := range outsideOn(s.shown, canvas) {
		axis := slices.Index([]string{"x", "y"}, o.axis)
		f := l.inside(s, at, canvas, axis)
		if f.long {
			return base, false
		}
		v := math.Floor(f.most + 1e-9)
		if o.lo < -eps {
			v = math.Ceil(f.least - 1e-9)
		}
		if v < f.least-eps || v > f.most+eps {
			return base, false
		}
		base[axis] = v
	}
	return base, true
}

// firstClear is the x or y, on axis, of the tree or graph at by (of part, laid out from at, its area m as laid out from
// base) that leaves no mistake of it, drawn again with the other at base's; false when none of the first meetTries
// does. Those tried take m past one of others, nearest at first: each first treeGapAcross past it, as a tree's boxes
// stand apart, then touching it. Each is a whole number, rounded away from where it moves from; those that would leave
// it out of the canvas written (inside) are not tried.
// LIMIT: each takes it past the whole area of another, so a less move into a gap within that area is not told (two
// trees of five children: x 600, where 547 parts them). Try the ends of the parts too if writers come to need it.
func (l *layout) firstClear(part int, s *laidSpan, base, at [2]float64, axis int, m rect, others []rect,
	canvas rect,
) (float64, bool) {
	in := l.inside(s, base, canvas, axis)
	if in.long {
		return 0, false
	}
	type pair struct{ apart, touching float64 }
	var pairs []pair
	for _, r := range others {
		if d := r.lo(axis) + r.size(axis) - m.lo(axis); d > eps {
			pairs = append(pairs, pair{math.Ceil(base[axis] + d + treeGapAcross - 1e-9), math.Ceil(base[axis] + d - 1e-9)})
		}
		if d := r.lo(axis) - m.lo(axis) - m.size(axis); d < -eps {
			pairs = append(pairs, pair{math.Floor(base[axis] + d - treeGapAcross + 1e-9), math.Floor(base[axis] + d + 1e-9)})
		}
	}
	slices.SortFunc(pairs, func(a, b pair) int {
		da, db := math.Abs(a.apart-at[axis]), math.Abs(b.apart-at[axis])
		return cmp.Or(cmp.Compare(da, db), cmp.Compare(a.apart, b.apart))
	})
	var tries []float64
	for _, p := range pairs {
		for _, v := range []float64{p.apart, p.touching} {
			if v >= in.least-eps && v <= in.most+eps && !slices.Contains(tries, v) {
				tries = append(tries, v)
			}
		}
	}
	for _, v := range tries[:min(len(tries), meetTries)] {
		moved := base
		moved[axis] = v
		if l.clears(part, s.at, moved) {
			return v, true
		}
	}
	return 0, false
}

// clears reports whether the spec drawn again with the tree or graph at by (of part) written at xy has no mistake of
// it: none of its things in a mistake told, nor it sticking out. It reads a check that is not the final one, as the
// final one draws again itself.
func (l *layout) clears(part int, by string, xy [2]float64) bool {
	moved := *l.s
	moved.Parts = slices.Clone(l.s.Parts)
	p := moved.Parts[part]
	switch {
	case p.Tree != nil:
		t := *p.Tree
		t.X, t.Y = xy[0], xy[1]
		p.Tree = &t
	case p.Graph != nil:
		g := *p.Graph
		g.X, g.Y = xy[0], xy[1]
		p.Graph = &g
	}
	moved.Parts[part] = p
	again := newLayout(&moved, l.opts)
	if again.failure == nil {
		again.check()
	}
	return again.failure == nil && !again.met[by]
}

// meetsWith are the trees and graphs mine meet, in the order spans are, each named as inspect names its area, and in
// how many places in all: the lines they would be told in, those of the same words one.
func meetsWith(spans []*laidSpan, mine []meet) (string, int) {
	var names []string
	n := 0
	for _, s := range spans {
		seen := map[string]bool{}
		for _, m := range mine {
			if m.with == s.at {
				seen[m.told.Key+fmt.Sprint(m.told.Args)] = true
			}
		}
		if len(seen) > 0 {
			names = append(names, s.kind+" "+placeOf(s.shown))
			n += len(seen)
		}
	}
	return strings.Join(names, ", "), n
}
