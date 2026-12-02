package diagram

import (
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
)

// An overlap is told on the axis the least move parts the two on, x when y needs as little within eps.
func TestOverlapAxis(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name string
		a, b rect
		want overlapTold
	}{
		{"side by side", rect{x: 234.29, y: 10, w: 71.43, h: 40}, rect{x: 305.71, y: 10, w: 71.43, h: 40}, overlapTold{"x", [2]float64{234.29, 305.72}, [2]float64{305.71, 377.14}}}, //nolint:exhaustruct_v5 // its place
		{"one above the other", rect{x: 10, y: 10, w: 80, h: 40}, rect{x: 20, y: 45, w: 80, h: 40}, overlapTold{"y", [2]float64{10, 50}, [2]float64{45, 85}}},                        //nolint:exhaustruct_v5 // its place
		{"as much either way", rect{x: 40, y: 140, w: 60, h: 30}, rect{x: 43, y: 143, w: 14, h: 14}, overlapTold{"x", [2]float64{40, 100}, [2]float64{43, 57}}},                      //nolint:exhaustruct_v5 // its place
		{"as much, off by float error", rect{x: 0.1, y: 0, w: 0.2, h: 0.3}, rect{x: 0, y: 0, w: 1, h: 1}, overlapTold{"x", [2]float64{0.1, 0.30000000000000004}, [2]float64{0, 1}}},  //nolint:exhaustruct_v5 // its place
		{"within, by the move", rect{x: 10, y: 0, w: 100, h: 30}, rect{x: 20, y: 15, w: 10, h: 30}, overlapTold{"y", [2]float64{0, 30}, [2]float64{15, 45}}},                         //nolint:exhaustruct_v5 // its place
	} {
		if got := overlapAxis(c.a, c.b); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestEdgesCrossed(t *testing.T) {
	t.Parallel()

	f := rect{x: 20, y: 20, w: 100, h: 50} //nolint:exhaustruct_v5 // a frame's four sides
	for _, c := range []struct {
		name string
		a    rect
		want []edgeCrossed
	}{
		{"right", rect{x: 100, y: 30, w: 40, h: 10}, []edgeCrossed{{"x", 120, 100, 140}}},                                                                //nolint:exhaustruct_v5 // its place
		{"left", rect{x: 10, y: 30, w: 20, h: 10}, []edgeCrossed{{"x", 20, 10, 30}}},                                                                     //nolint:exhaustruct_v5 // its place
		{"top", rect{x: 40, y: 10, w: 10, h: 20}, []edgeCrossed{{"y", 20, 10, 30}}},                                                                      //nolint:exhaustruct_v5 // its place
		{"bottom", rect{x: 40, y: 60, w: 10, h: 20}, []edgeCrossed{{"y", 70, 60, 80}}},                                                                   //nolint:exhaustruct_v5 // its place
		{"a corner", rect{x: 100, y: 60, w: 40, h: 20}, []edgeCrossed{{"x", 120, 100, 140}, {"y", 70, 60, 80}}},                                          //nolint:exhaustruct_v5 // its place
		{"wider", rect{x: 10, y: 30, w: 200, h: 10}, []edgeCrossed{{"x", 20, 10, 210}, {"x", 120, 10, 210}}},                                             //nolint:exhaustruct_v5 // its place
		{"over all of it", rect{x: 0, y: 0, w: 200, h: 200}, []edgeCrossed{{"x", 20, 0, 200}, {"x", 120, 0, 200}, {"y", 20, 0, 200}, {"y", 70, 0, 200}}}, //nolint:exhaustruct_v5 // its place
		{"from an edge on", rect{x: 120, y: 30, w: 40, h: 10}, nil},                                                                                      //nolint:exhaustruct_v5 // its place
		{"inside, on the edges", rect{x: 20, y: 20, w: 100, h: 50}, nil},                                                                                 //nolint:exhaustruct_v5 // its place
	} {
		if got := edgesCrossed(c.a, f); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}

	// A frame written to the numbers told passes, though a label's end is off them by float error.
	var off int
	for _, text := range []string{"DNS", "Lambda", "Internet Gateway", "a long label on a bar", "ab", "abc", "the middle"} {
		for x := 100.0; x < 400; x++ {
			a := labelArea(Text{"en": text}, x, 60, "middle", false, "")
			edge, err := strconv.ParseFloat(num(a.x+a.w), 64)
			if err != nil {
				t.Fatal(err)
			}
			if edge != a.x+a.w {
				off++
			}
			to := rect{x: 0, y: 0, w: edge, h: 200} //nolint:exhaustruct_v5 // its place
			if got := edgesCrossed(a, to); got != nil {
				t.Errorf("%q at x %v, in a frame to %v: %v", text, x, edge, got)
			}
		}
	}
	if off == 0 {
		t.Error("no label's end was off its number, so nothing was tried")
	}

	// Whatever straddles a frame by more than float error crosses an edge of it: a mistake is never lost for want of one.
	rnd := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // G404: rectangles to try, no secret
	straddling := 0
	for range 5000 {
		//nolint:exhaustruct_v5 // its place
		a := rect{x: rnd.Float64() * 140, y: rnd.Float64() * 90, w: rnd.Float64() * 120, h: rnd.Float64() * 70}
		if a.overlaps(f) && !a.inside(f) {
			straddling++
			if len(edgesCrossed(a, f)) == 0 {
				t.Fatalf("%+v straddles %+v and crosses none of its edges", a, f)
			}
		}
	}
	if straddling == 0 {
		t.Error("no rectangle straddled the frame")
	}
}

// A part sticks out on each axis it is not inside the canvas on, spanning where it is on that axis; on none
// exactly when inside holds.
func TestOutsideOn(t *testing.T) {
	t.Parallel()

	c := rect{x: 0, y: 0, w: 200, h: 100} //nolint:exhaustruct_v5 // the canvas
	for _, tt := range []struct {
		name string
		a    rect
		want []stickOut
	}{
		{"left", rect{x: -12, y: 10, w: 60, h: 30}, []stickOut{{"x", -12, 48}}},                       //nolint:exhaustruct_v5 // its place
		{"right", rect{x: 150, y: 10, w: 80, h: 30}, []stickOut{{"x", 150, 230}}},                     //nolint:exhaustruct_v5 // its place
		{"top", rect{x: 10, y: -5, w: 60, h: 30}, []stickOut{{"y", -5, 25}}},                          //nolint:exhaustruct_v5 // its place
		{"bottom", rect{x: 10, y: 80, w: 60, h: 30}, []stickOut{{"y", 80, 110}}},                      //nolint:exhaustruct_v5 // its place
		{"a corner", rect{x: 180, y: 90, w: 40, h: 20}, []stickOut{{"x", 180, 220}, {"y", 90, 110}}},  //nolint:exhaustruct_v5 // its place
		{"both sides", rect{x: -10, y: 10, w: 300, h: 30}, []stickOut{{"x", -10, 290}}},               //nolint:exhaustruct_v5 // its place
		{"on the edges", rect{x: 0, y: 0, w: 200, h: 100}, nil},                                       //nolint:exhaustruct_v5 // its place
		{"off by float error", rect{x: 0.1, y: 0, w: 199.9 + 1e-12, h: 100}, nil},                     //nolint:exhaustruct_v5 // its place
		{"a hundredth out", rect{x: -0.01, y: 0, w: 10, h: 10}, []stickOut{{"x", -0.01, -0.01 + 10}}}, //nolint:exhaustruct_v5 // its place
	} {
		if got := outsideOn(tt.a, c); !slices.Equal(got, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}

	r := rand.New(rand.NewPCG(5, 61)) //nolint:gosec // a test's fixed draws
	for range 10000 {
		at := func() float64 { return float64(r.IntN(30000)-5000) / 100 }
		a := rect{x: at(), y: at(), w: float64(r.IntN(30000)) / 100, h: float64(r.IntN(30000)) / 100} //nolint:exhaustruct_v5 // its place
		if got := outsideOn(a, c); (len(got) == 0) != a.inside(c) {
			t.Errorf("%v: sticks out on %v, inside %v", a, got, a.inside(c))
		}
	}
}

// The parts a tree or graph laid out, held as one span, stick out on an axis exactly when one of them does.
func TestLaidSpan(t *testing.T) {
	t.Parallel()

	c := rect{x: 0, y: 0, w: 200, h: 100} //nolint:exhaustruct_v5 // the canvas
	r := rand.New(rand.NewPCG(7, 23))     //nolint:gosec // a test's fixed draws
	at := func() float64 { return float64(r.IntN(30000)-5000) / 1000 * 3 }
	for range 5000 {
		var s *laidSpan
		axes := map[string]bool{}
		for range 1 + r.IntN(6) {
			a := rect{x: at(), y: at(), w: float64(r.IntN(9000)) / 1000 * 3, h: float64(r.IntN(9000)) / 1000 * 3} //nolint:exhaustruct_v5 // its place
			for _, o := range outsideOn(shownRect(a), c) {
				axes[o.axis] = true
			}
			if s == nil {
				s = &laidSpan{at: "", kind: "", raw: a, shown: shownRect(a)}
			} else {
				s.add(a)
			}
		}
		got := map[string]bool{}
		for _, o := range outsideOn(s.shown, c) {
			got[o.axis] = true
		}
		if !maps.Equal(got, axes) {
			t.Fatalf("%+v: out on %v, its parts on %v", s, got, axes)
		}
	}
}
