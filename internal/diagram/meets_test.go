package diagram_test

import (
	"strings"
	"testing"

	"floe/internal/yamlpos"
)

// Two trees or graphs meeting are told in one line at the one written later, with what it meets in how many places
// and the x or y, on each axis, that leaves no mistake of it: drawn again at either, nothing is told. Sticking out too,
// it is told in that line, from where it is brought inside the canvas.
func TestMeetsTold(t *testing.T) {
	t.Parallel()

	const (
		open = "title: T\nparts:\n"
		ab   = "  - tree: { x: 100, y: 20, root: { rows: [A], children: [{ rows: [B] }, { rows: [C] }] } }\n"
		de   = "  - tree: { x: 120, y: 30, root: { rows: [D], children: [{ rows: [E] }] } }\n"
		five = "  - tree: { x: 200, y: 20, root: { rows: [Root one], children: [{ rows: [A1] }, { rows: [A2] }, { rows: [A3] }, { rows: [A4] }, { rows: [A5] }] } }\n" +
			"  - tree: { x: 260, y: 60, root: { rows: [Root two], children: [{ rows: [B1] }, { rows: [B2] }, { rows: [B3] }, { rows: [B4] }, { rows: [B5] }] } }\n"
		out = "  - tree: { x: 100, y: 20, root: { rows: [Gateway], children: [{ rows: [Auth] }, { rows: [Orders] }] } }\n" +
			"  - tree: { x: 30, y: 40, root: { rows: [Billing service], children: [{ rows: [Invoices] }, { rows: [Payments] }] } }\n"
		graph = "  - graph: { x: 150, y: 20, nodes: [{ box: { name: g1, rows: [G1] } }, { box: { name: g2, rows: [G2] } }], edges: [{ from: g1, to: g2 }] }\n"
	)
	for _, c := range []struct {
		name, src, want string
		moved           []string // the spec drawn again as told, each with nothing told
	}{
		{
			"two trees", open + ab + de,
			`s.yaml:4:5: the tree meets tree 40,20 120x98 in 6 places: set the tree's x to 184, or its y to 118`,
			[]string{open + ab + strings.Replace(de, "x: 120", "x: 184", 1), open + ab + strings.Replace(de, "y: 30", "y: 118", 1)},
		},
		{
			// Each x or y takes it past the other's whole area: 576, where 547 would do.
			"two trees of five children", open + five,
			`s.yaml:4:5: the tree meets tree 12,20 376x98 in 12 places: set the tree's x to 576, or its y to 118`,
			[]string{open + strings.Replace(five, "x: 260", "x: 576", 1), open + strings.Replace(five, "y: 60", "y: 118", 1)},
		},
		{
			// The x that brings it inside is the base the y is tried from: x 116 alone leaves it meeting the other.
			"sticking out too", open + out,
			`s.yaml:4:5: the tree meets tree 8,20 184x98 in 6 places and sticks out of the 212x158 canvas: set the tree's x to 308, or its x to 116 and its y to 118`,
			[]string{open + strings.Replace(out, "x: 30,", "x: 308,", 1), open + strings.Replace(strings.Replace(out, "x: 30,", "x: 116,", 1), "y: 40", "y: 118", 1)},
		},
		{
			// x 184 would leave the tree over the box written by hand, told at the box: it is passed by.
			"a box written by hand where one move goes", open + ab + de + "  - box: { x: 170, y: 40, w: 60, h: 40, rows: [H] }\n",
			`s.yaml:4:5: the tree meets tree 40,20 120x98 in 6 places: set the tree's x to 254, or its y to 118`,
			[]string{open + ab + strings.Replace(de, "x: 120", "x: 254", 1) + "  - box: { x: 170, y: 40, w: 60, h: 40, rows: [H] }\n"},
		},
		{
			// Each tree or graph it meets, in the order written; the graph meets the first tree too.
			"a tree and a graph", open + ab + graph + strings.Replace(de, "x: 120", "x: 150", 1),
			`s.yaml:4:5: the graph meets tree 40,20 120x98 in 1 place: set the graph's x to 174, or its y to 128` + "\n" +
				`s.yaml:5:5: the tree meets tree 40,20 120x98 in 2 places, graph 150,20 56x82 in 2 places: set the tree's x to 230, or its y to 118`,
			nil,
		},
	} {
		if _, got := draw(t, c.src, inspect); got != c.want {
			t.Errorf("%s: told\n%s\nwant\n%s", c.name, got, c.want)
		}
		for _, m := range c.moved {
			if _, got := draw(t, m, inspect); got != "" {
				t.Errorf("%s, drawn again as told: told %s", c.name, got)
			}
		}
	}
}

// With no move found, each mistake is told as before: the canvas written has no room for the later tree but where it
// meets the other.
func TestMeetsNoMove(t *testing.T) {
	t.Parallel()

	src := "width: 100\nheight: 200\ntitle: T\nparts:\n" +
		"  - tree: { x: 50, y: 20, root: { rows: [A], children: [{ rows: [B] }, { rows: [C] }] } }\n" +
		"  - tree: { x: 70, y: 30, root: { rows: [D], children: [{ rows: [E] }] } }\n"
	_, got := draw(t, src, inspect)
	if strings.Contains(got, "meets") ||
		!strings.Contains(got, `s.yaml:6:5: box "A" overlaps box "D" on y, spanning 20 to 49 and 30 to 59; move the tree or graph that laid out one of them, by its x and y`) {
		t.Errorf("no move found: told\n%s", got)
	}
}

// The places counted are the lines they would be told in: the edges to two nodes of one text through the same node
// are one.
func TestMeetsCountsLines(t *testing.T) {
	t.Parallel()

	src := "title: T\nparts:\n" +
		"  - tree: { x: 100, y: 20, root: { rows: [A], children: [{ rows: [X] }, { rows: [X] }] } }\n" +
		"  - tree: { x: 100, y: 52, root: { rows: [D] } }\n"
	_, got := draw(t, src, inspect)
	if want := `s.yaml:4:5: the tree meets tree 40,20 120x98 in 1 place: `; !strings.HasPrefix(got, want) {
		t.Errorf("told\n%s\nwant it to begin %q", got, want)
	}
}

// The words of the line in Japanese, each piece in its language.
func TestMeetsJapanese(t *testing.T) {
	t.Parallel()

	src := "title: T\nparts:\n" +
		"  - tree: { x: 100, y: 20, root: { rows: [Gateway], children: [{ rows: [Auth] }, { rows: [Orders] }] } }\n" +
		"  - tree: { x: 30, y: 40, root: { rows: [Billing service], children: [{ rows: [Invoices] }, { rows: [Payments] }] } }\n"
	want := `s.yaml:4:5: その tree が tree 8,20 184x98 と 6 か所でぶつかり、212×158 のキャンバスからはみ出しています。tree の x を 308 に、または x を 116・y を 118 にしてください`
	if got := toldInJapanese(t, src); got != want {
		t.Errorf("told\n%s\nwant\n%s", got, want)
	}
}

// The check that chooses whether edges stand straight (newLayout) is not the final one, and sees the mistakes of two
// trees each as before: with them, an edge that would stand straight stays bent, as with any other mistake.
func TestMeetsKeepStraightening(t *testing.T) {
	t.Parallel()

	ab := "title: T\nparts:\n  - box: { name: a, x: 40, y: 20, w: 120, h: 30, rows: [a] }\n  - box: { name: b, x: 90, y: 110, w: 120, h: 30, rows: [b] }\n  - edge: { from: a, to: b }\n" +
		"  - tree: { x: 400, y: 20, root: { rows: [A], children: [{ rows: [B] }, { rows: [C] }] } }\n"
	for _, c := range []struct{ name, second, want string }{
		{"apart", "  - tree: { x: 700, y: 30, root: { rows: [D], children: [{ rows: [E] }] } }\n", `edge "a"→"b" M125,50 V110`},
		{"meeting", "  - tree: { x: 420, y: 30, root: { rows: [D], children: [{ rows: [E] }] } }\n", `edge "a"→"b" M100,50 V80 H150 V110`},
	} {
		_, v, err := yamlpos.ParseMap("s.yaml", []byte(ab+c.second))
		if err != nil {
			t.Fatal(err)
		}
		got, _ := inspect(drawer(t), v) //nolint:errcheck // the meeting one is refused; its parts are what is read
		if !strings.Contains(got, c.want+"\n") {
			t.Errorf("%s: inspect\n%s\nwant %q", c.name, got, c.want)
		}
	}
}
