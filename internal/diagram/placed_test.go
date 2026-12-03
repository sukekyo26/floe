package diagram_test

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// spec is a diagram of width w and height h holding parts.
func spec(w, h string, parts ...string) string {
	return fmt.Sprintf("title: T\nwidth: %s\nheight: %s\nparts:\n  - %s\n", w, h, strings.Join(parts, "\n  - "))
}

// The checks compare the numbers inspect shows: parts placed to touch by them pass, though their sums or a third
// place written are off them; parts that overlap, stick out or lack room by them are refused, though the numbers
// written keep clear.
func TestPlacedAsShown(t *testing.T) {
	t.Parallel()

	// joined is edges a→c and b→c sharing a run along y 85, a's labelled at x at: a down at x own, b at x b.
	joined := func(at, own, c, b string) []string {
		return []string{
			"box: { name: a, x: 20, y: 20, w: 60, h: 30, rows: [a] }",
			"box: { name: b, x: 20, y: 120, w: 60, h: 30, rows: [b] }",
			"box: { name: c, x: " + c + ", y: 70, w: 60, h: 30, rows: [c] }",
			"edge: { from: a, to: c, fromSide: right, toSide: left, via: [[" + own + ", 35], [" + own + ", 85]], label: \"Ab cd\", at: [" + at + ", 85] }",
			"edge: { from: b, to: c, fromSide: right, toSide: left, via: [[" + b + ", 135], [" + b + ", 85]] }",
		}
	}
	for _, c := range []struct {
		name, src, want string // want is in what is told; "" for nothing told
	}{
		{"a sum of two places", spec("400", "60", "box: { x: 20.1, y: 20, w: 100.2, rows: [A] }", "box: { x: 120.3, y: 20, rows: [B] }"), ""},
		{"two places", spec("400", "60", "box: { x: 20.01, y: 20, w: 100.01, rows: [A] }", "box: { x: 120.02, y: 20, rows: [B] }"), ""},
		{"a centred box at its left", spec("400", "60", "box: { x: 200, y: 20, w: 100.13, origin: centre, rows: [A] }", "box: { x: 101.94, y: 20, rows: [B] }"), ""},
		{"a centred box at its right", spec("400", "60", "box: { x: 100.07, y: 20, w: 100.11, origin: centre, rows: [A] }", "box: { x: 150.12, y: 20, rows: [B] }"), ""},
		{"a third place", spec("400", "60", "box: { x: 20, y: 20, w: 100, rows: [A] }", "box: { x: 119.996, y: 20, rows: [B] }"), ""},
		{"the canvas at a third place", spec("119.996", "60", "box: { x: 20, y: 20, w: 100, rows: [A] }"), ""},
		{"the canvas at a sum", spec("120.3", "60", "box: { x: 20.1, y: 20, w: 100.2, rows: [A] }"), ""},
		{"a frame's edge", spec("400", "200", "frame: { x: 10, y: 10, w: 100, h: 100, label: F }", "box: { x: 69.004, y: 40, w: 41, h: 40, rows: [A] }"), ""},
		{"a frame's edge by a centred box", spec("400", "200", "frame: { x: 10, y: 10, w: 100, h: 100, label: F }", "box: { x: 89.49, y: 40, w: 41.03, h: 40, origin: centre, rows: [A] }"), ""},
		{"an edge's end on the canvas", spec("300.01", "100", "box: { name: a, x: 100, y: 20, w: 48.01, h: 29, rows: [A] }", "edge: { from: a, fromSide: bottom, to: [300.01, 80] }"), ""},
		{"an edge by a centred box", spec("400", "100", "box: { x: 200, y: 20, w: 100.13, origin: centre, rows: [A] }", "edge: { from: [150.94, 5], to: [150.94, 90] }"), ""},
		{"an edge along a box", spec("400", "100", "box: { name: a, x: 100, y: 20, w: 80, rows: [A] }", "edge: { from: [20, 47.996], to: [300, 47.996] }"), ""},
		{"a via along a box", spec("400", "100", "box: { name: a, x: 100, y: 20, w: 80, rows: [A] }", "edge: { from: [20, 10], to: [300, 10], via: [[20, 47.996], [300, 47.996]] }"), ""},
		{"edges meeting", spec("400", "100", "edge: { from: [100, 10], to: [100, 90] }", "edge: { from: [20, 50], to: [100.004, 50] }"), ""},
		{
			"an edge meeting one from a box",
			spec("400", "120", "box: { name: a, x: 100, y: 10, w: 48.01, h: 29, rows: [A] }", "edge: { from: a, fromSide: bottom, to: [124.01, 100] }",
				"edge: { from: [20, 70], to: [124.01, 70] }", "edge: { from: [20, 80], to: [124, 80] }"),
			"",
		},
		{"a box's height", spec("400", "100", "box: { x: 20, y: 20, w: 100, h: 28.996, rows: [A] }"), ""},
		{"a box's width at a third place", spec("400", "100", "box: { x: 20, y: 20, w: 40.316, rows: [A] }"), ""},
		{"a box's width at half", spec("400", "100", "box: { x: 20, y: 20, w: 40.315, rows: [A] }"), ""},
		{"a label on a circle's edge", spec("400", "200", "circle: { name: A, cx: 100.3, cy: 100, r: 50 }", "label: { text: Mon, in: [A], x: 114.5, y: 131.00125, plain: true }"), ""},
		{"a label on the edge of a circle at a third place", spec("400", "200", "circle: { name: A, cx: 100.296, cy: 100, r: 50 }", "label: { text: Mon, in: [A], x: 114.5, y: 131, plain: true }"), ""},
		{"an edge's end off a shared label", spec("600", "200", joined("150.42", "120", "197.42", "120")...), ""},
		{"an edge's end off a shared label at a third place", spec("600", "200", joined("150.42", "120", "197.416", "120")...), ""},
		{"an edge joining at a shared label's side", spec("600", "200", joined("150.42", "120", "200", "128.424")...), ""},
		{"an edge joining at the side of a shared label at a third place", spec("600", "200", joined("150.426", "120", "200", "128.43")...), ""},
		{"a shared run from a shared label's side", spec("600", "200", joined("150.46", "128.464", "200", "120")...), ""},

		{"boxes overlapping as shown", spec("400", "100", "box: { x: 20.005, y: 20, w: 100.005, rows: [A] }", "box: { x: 120.014, y: 20, rows: [B] }"), "overlaps"},
		{
			"boxes a seventh of 500 wide",
			spec("400", "60", "box: { name: thu, x: 234.285714, y: 10, w: 71.428571, h: 40, rows: [thu] }", "box: { name: fri, x: 305.714285, y: 10, w: 71.428571, h: 40, rows: [fri] }"),
			`box "thu" overlaps box "fri" on x, spanning 234.29 to 305.72 and 305.71 to 377.14`,
		},
		{"boxes overlapping", spec("400", "60", "box: { x: 20, y: 20, w: 100.12, rows: [A] }", "box: { x: 120.11, y: 20, rows: [B] }"), "overlaps"},
		{"a frame's edge across a box as shown", spec("400", "200", "frame: { x: 105.014, y: 10, w: 100, h: 100, label: F }", "box: { x: 5.006, y: 40, w: 100.006, h: 40, rows: [A] }"), "straddles"},
		{"a label off a circle", spec("400", "200", "circle: { name: A, cx: 100.3, cy: 100, r: 50 }", "label: { text: Mon, in: [A], x: 114.5, y: 131.01, plain: true }"), "is not all inside"},
		{"a box too narrow", spec("400", "100", "box: { x: 20, y: 20, w: 40.31, rows: [A] }"), "needs w"},
		{"an edge through a box", spec("400", "200", "box: { name: a, x: 100, y: 20, w: 80, rows: [A] }", "edge: { from: [20, 47.99], to: [300, 47.99] }"), "runs through"},
		{"an edge of no length shown", spec("400", "100", "edge: { from: [100.004, 34], to: [100, 34] }"), "starts where it ends"},
		{"an edge of no length shown, its ends apart", spec("400", "200", "edge: { from: [200.001, 100], to: [200.004, 100] }"), "starts where it ends"},
		{"an edge joining in a shared label", spec("600", "200", joined("150.42", "120", "200", "128.43")...), "runs through"},
	} {
		if _, told := draw(t, c.src, render("en")); !told2(told, c.want) {
			t.Errorf("%s: told %q, want %q", c.name, told, c.want)
		}
	}

	// inspect says whether a label is in a circle as the check of a label written at x and y measures it.
	for _, c := range []struct {
		x, cx string
		in    bool
	}{{"149.996", "100", false}, {"149.99", "100", true}, {"150", "100.004", false}} {
		got, told := draw(t, spec("400", "200", "circle: { name: A, cx: "+c.cx+", cy: 100, r: 50 }", "label: { text: Mon, x: "+c.x+", y: 100, plain: true }"), inspect)
		if strings.Contains(got, " in A") != c.in || told != "" {
			t.Errorf("a label at x %s by a circle at x %s: %q, told %q", c.x, c.cx, got, told)
		}
	}
}

// cents is a number inspect shows, in hundredths, read apart from the package's rounding.
func cents(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatal(err)
	}
	return int(math.Round(v * 100))
}

// shown is n hundredths as inspect shows it.
func shown(n int) string {
	return strconv.FormatFloat(float64(n)/100, 'f', -1, 64)
}

var placeOf = regexp.MustCompile(`(-?[\d.]+),(-?[\d.]+) ([\d.]+)x([\d.]+)`)

// Each kind of part, at places and sizes of two places, is touched by a box at the end inspect shows for it, and
// overlapped by one 0.01 short of it; a box, by the canvas, an edge and a frame's edge too.
func TestPlacedAsShownEvery(t *testing.T) {
	t.Parallel()

	for i := 0; i <= 30; i += 3 {
		x, w := 2000+i, 10000+(i*7)%31
		for _, k := range []struct {
			name, part string
			x          int
		}{
			{"box", "box: { x: %[1]s, y: 40, w: %[2]s, h: 30, rows: [A] }", x},
			{"centred box", "box: { x: %[1]s, y: 40, w: %[2]s, h: 30, origin: centre, rows: [A] }", x + 6000},
			{"table", "table: { name: t, x: %[1]s, y: 40, w: %[2]s, title: T, rows: [{ name: id, cells: [id, int] }] }", x},
			{"icon", "icon: { icon: aws/aws-lambda, x: %[1]s, y: 40 }", x},
			{"dot", "dot: { name: d, cx: %[1]s, cy: 55 }", x},
			{"label", "label: { text: Mon, x: %[1]s, y: 55 }", x},
		} {
			part := fmt.Sprintf(k.part, shown(k.x), shown(w))
			got, told := draw(t, spec("400", "200", part), inspect)
			at := placeOf.FindStringSubmatch(got)
			if told != "" || at == nil {
				t.Fatalf("%s %s: %q, told %q", k.name, part, got, told)
			}
			right := cents(t, at[1]) + cents(t, at[3])
			for _, c := range []struct {
				x    int
				want string
			}{{right, ""}, {right - 1, "overlaps"}} {
				b := fmt.Sprintf("box: { x: %s, y: %s, w: 60, h: 30, rows: [B] }", shown(c.x), at[2])
				if _, told := draw(t, spec("400", "200", part, b), render("en")); !told2(told, c.want) {
					t.Errorf("%s %s and %s: told %q, want %q", k.name, part, b, told, c.want)
				}
			}
			if k.name != "box" {
				continue
			}
			for _, c := range []struct {
				src, want string
			}{
				{spec(shown(right), "200", part), ""},
				{spec(shown(right-1), "200", part), "sticks out"},
				{spec("400", "200", part, fmt.Sprintf("edge: { from: [%[1]s, 5], to: [%[1]s, 90] }", shown(right-100))), ""},
				{spec("400", "200", part, fmt.Sprintf("edge: { from: [%[1]s, 5], to: [%[1]s, 90] }", shown(right-101))), "runs through"},
				{spec("400", "200", part, fmt.Sprintf("frame: { x: 10, y: 10, w: %s, h: 100, label: F }", shown(right-1000))), ""},
				{spec("400", "200", part, fmt.Sprintf("frame: { x: 10, y: 10, w: %s, h: 100, label: F }", shown(right-1001))), "straddles"},
			} {
				if _, told := draw(t, c.src, render("en")); !told2(told, c.want) {
					t.Errorf("%s: told %q, want %q", c.src, told, c.want)
				}
			}
		}
	}
}

// told2 reports whether told is what want asks: nothing for "", else told holding want.
func told2(told, want string) bool {
	if want == "" {
		return told == ""
	}
	return strings.Contains(told, want)
}
