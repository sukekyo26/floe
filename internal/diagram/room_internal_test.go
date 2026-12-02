package diagram

import (
	"math"
	"math/rand/v2"
	"testing"
)

// roomOf tells a box over a circle of out by the point of the box nearest its centre: over its middle, along an
// edge, from beside it; a box clear of it has room, one touching it none.
func TestRoomOf(t *testing.T) {
	t.Parallel()

	box := rect{x: 100, y: 100, w: 80, h: 20, what: "", at: ""}
	in := circle{Name: "a", CX: 140, CY: 110, R: 200, Tone: ""}
	for _, tt := range []struct {
		name string
		out  circle
		want func(float64) bool
	}{
		{"over its middle", circle{CX: 140, CY: 110, R: 5}, func(r float64) bool { return r < 0 }},
		{"along its bottom", circle{CX: 140, CY: 124, R: 5}, func(r float64) bool { return r < 0 }},
		{"from its left", circle{CX: 96, CY: 110, R: 5}, func(r float64) bool { return r < 0 }},
		{"from its right", circle{CX: 184, CY: 110, R: 5}, func(r float64) bool { return r < 0 }},
		{"clear of it", circle{CX: 140, CY: 140, R: 5}, func(r float64) bool { return r == 15 }},
		{"touching it", circle{CX: 140, CY: 125, R: 5}, func(r float64) bool { return r == 0 }},
	} {
		if got := (region{in: []circle{in}, out: []circle{tt.out}}).roomOf(box); !tt.want(got) {
			t.Errorf("a circle %s: roomOf = %v", tt.name, got)
		}
	}
	if got := (region{in: []circle{{CX: 140, CY: 110, R: 40}}, out: nil}).roomOf(box); got >= 0 {
		t.Errorf("a box over the edge of a circle of in: roomOf = %v, want it outside", got)
	}
}

// roomOf measures what it is given: a label whose corner is 0.00125 off a circle's edge is out, and in at the numbers
// inspect shows, as the check of a label written at x and y compares it.
func TestRoomOfShown(t *testing.T) {
	t.Parallel()

	g := region{in: []circle{{Name: "A", CX: 100.3, CY: 100, R: 50, Tone: ""}}, out: nil}
	label := rect{x: 98.7, y: 122.00125, w: 31.6, h: 18, what: "", at: ""}
	if got := g.roomOf(label); got >= -eps {
		t.Errorf("roomOf = %v, want it out", got)
	}
	if got := g.shown().roomOf(shownRect(label)); got < -eps {
		t.Errorf("roomOf shown = %v, want it in", got)
	}
}

// pick takes the most room and the nearest within eps of them, measured from the most and the nearest: rounding left
// in either, or the order the tries come in, picks no other. With no room anywhere, the most is the least short.
func TestPick(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name  string
		tries []try
		mx    float64
		want  float64 // the x picked
		best  float64
	}{
		{"room rounded apart", []try{{10, 0, 5}, {14, 0, 5 + 1e-13}}, 12, 10, 5 + 1e-13},
		{"nearness rounded apart", []try{{10, 0, 5}, {14, 0, 5}}, 12 + 1e-13, 10, 5},
		{"a chain of rooms each within eps", []try{{370, 0, 5}, {379, 0, 5 + 0.9*eps}, {400, 0, 5 + 1.5*eps}}, 380, 379, 5 + 1.5*eps},
		{"more room, farther", []try{{380, 0, 5}, {400, 0, 6}}, 380, 400, 6},
		{"none of room", []try{{380, 0, -3}, {400, 0, -1}, {420, 0, -1}}, 430, 420, -1},
	} {
		best, x, _ := pick(tt.tries, tt.mx, 0)
		if x != tt.want || best != tt.best {
			t.Errorf("%s: pick = %v, %v, want %v, %v", tt.name, best, x, tt.best, tt.want)
		}
	}
}

// What noRoom tells is the most and the least: labels 0.01 wider than told find no room, nor do circles grown 0.01
// less than told (the grid's points 4 apart, on a canvas under 2000), or than told once everything moves; and none of
// one letter when no width is told. Random
// regions of one to three circles of in, some circles out, on a canvas that bounds them.
func TestNoRoomBounds(t *testing.T) {
	t.Parallel()

	rnd := rand.New(rand.NewPCG(3, 571)) //nolint:gosec // G404: regions to try, no secret
	grown := func(g region, d int) region {
		in := make([]circle, len(g.in))
		for i, c := range g.in {
			c.R += float64(d) / 100
			in[i] = c
		}
		return region{in: in, out: g.out}
	}
	widths, grows, moves := 0, 0, 0
	for range tries(1500) {
		canvas := rect{x: 0, y: 0, w: float64(120 + rnd.IntN(500)), h: float64(120 + rnd.IntN(400)), what: "", at: ""}
		var g region
		for j := range 1 + rnd.IntN(4) {
			r := math.Round((15+rnd.Float64()*90)*100) / 100
			c := circle{
				Name: string(rune('a' + j)), CX: math.Ceil(r + rnd.Float64()*(canvas.w-2*r-1)),
				CY: math.Ceil(r + rnd.Float64()*(canvas.h-2*r-1)), R: r, Tone: "",
			}
			if j == 0 || rnd.IntN(2) == 0 {
				g.in = append(g.in, c)
			} else {
				g.out = append(g.out, c)
			}
		}
		w, h := 20+rnd.Float64()*300, labelH*float64(1+rnd.IntN(3))
		if g.fits(w, h, canvas) || g.apart() != nil {
			continue
		}
		_, f := g.noRoom(w, h, 17.2, canvas)
		switch {
		case f.width == 0 && g.fits(17.2, h, canvas):
			t.Errorf("%+v: no width told, but labels of one letter fit", g)
		case f.width > 0 && (!g.fits(float64(f.width)/100, h, canvas) || g.fits(float64(f.width+1)/100, h, canvas)):
			t.Errorf("%+v: %v wide told the most for %vx%v, but it is not", g, f.width, w, h)
		}
		if f.width > 0 {
			widths++
		}
		if f.grow < 0 {
			// Moved, the growth is the least on no canvas, and the circles grown and moved stay on the canvas told.
			mv := f.moved
			if !mv.found {
				continue
			}
			moves++
			free := rect{x: 0, y: 0, w: math.Inf(1), h: math.Inf(1), what: "", at: ""}
			if mv.n > 1 && g.grownBy(mv.n-1, 400_000_000, 400_000_000).fits(w, h, free) {
				t.Errorf("%+v: %v told the least growth once moved for %vx%v, but it is not", g, mv.n, w, h)
			}
			told := canvas
			if mv.canvas {
				told.w, told.h = float64(mv.w)/100, float64(mv.h)/100
			}
			if moved := g.grownBy(mv.n, mv.dx, mv.dy); !moved.fits(w, h, told) || !moved.onCanvas(told) {
				t.Errorf("%+v: grown by %v and moved %v,%v, it finds no room on %+v", g, mv.n, mv.dx, mv.dy, told)
			}
			continue
		}
		grows++
		if !grown(g, f.grow).fits(w, h, canvas) || f.grow > 0 && grown(g, f.grow-1).fits(w, h, canvas) {
			t.Errorf("%+v: %v told the least growth for %vx%v, but it is not", g, f.grow, w, h)
		}
		for _, c := range grown(g, f.grow).in {
			if outsideOn(shownRect(circleArea(c, "")), shownRect(canvas)) != nil {
				t.Errorf("%+v: grown by %v, circle %s leaves the canvas", g, f.grow, c.Name)
			}
		}
	}
	if widths == 0 || grows == 0 || moves == 0 {
		t.Errorf("told a width %d times, a growth %d and a move %d: try more regions that are short", widths, grows, moves)
	}
}

// fits, which stops at the first point with room and measures each point no further than it falls to eps, tells
// what place tells: room more than eps at the point with the most. Random regions, labels and canvases.
func TestFitsAsPlaced(t *testing.T) {
	t.Parallel()

	rnd := rand.New(rand.NewPCG(11, 908)) //nolint:gosec // G404: regions to try, no secret
	for range tries(3000) {
		canvas := rect{x: 0, y: 0, w: float64(80 + rnd.IntN(400)), h: float64(80 + rnd.IntN(300)), what: "", at: ""}
		if rnd.IntN(3) == 0 {
			canvas.w, canvas.h = math.Inf(1), math.Inf(1)
		}
		var g region
		for j := range 1 + rnd.IntN(4) {
			c := circle{
				Name: string(rune('a' + j)), CX: rnd.Float64() * 300, CY: rnd.Float64() * 300, R: 10 + rnd.Float64()*120,
				Tone: "",
			}
			if j == 0 || rnd.IntN(2) == 0 {
				g.in = append(g.in, c)
			} else {
				g.out = append(g.out, c)
			}
		}
		w, h := 10+rnd.Float64()*150, labelH*float64(1+rnd.IntN(3))
		best, _, _ := g.mostOn(w, h, canvas)
		if got := g.fits(w, h, canvas); got != (best > eps) {
			t.Errorf("%+v on %+v, %vx%v: fits %v, the most room %v", g, canvas, w, h, got, best)
		}
	}
}
