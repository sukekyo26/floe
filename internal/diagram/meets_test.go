package diagram_test

import (
	"errors"
	"strings"
	"testing"

	"floe/internal/usererr"
	"floe/internal/yamlpos"
)

// Two trees or graphs meeting are told in one line at the one written later, with what it meets and the x or y, on each
// axis, that leaves no mistake of it, 24 apart from what it passes: drawn again at either, nothing is told.
// Sticking out too, it is told in that line, from where it is brought inside the canvas.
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
			`s.yaml:4:5: the tree meets tree 40,20 120x98: write x: 208, or y: 142`,
			[]string{open + ab + strings.Replace(de, "x: 120", "x: 208", 1), open + ab + strings.Replace(de, "y: 30", "y: 142", 1)},
		},
		{
			// Each x or y takes it past the other's whole area: 600, where 547 would do.
			"two trees of five children", open + five,
			`s.yaml:4:5: the tree meets tree 12,20 376x98: write x: 600, or y: 142`,
			[]string{open + strings.Replace(five, "x: 260", "x: 600", 1), open + strings.Replace(five, "y: 60", "y: 142", 1)},
		},
		{
			// The x that brings it inside is the base the y is tried from: x 116 alone leaves it meeting the other.
			"sticking out too", open + out,
			`s.yaml:4:5: the tree meets tree 8,20 184x98 and sticks out of the 212x158 canvas: write x: 332, or x: 116, y: 142`,
			[]string{open + strings.Replace(out, "x: 30,", "x: 332,", 1), open + strings.Replace(strings.Replace(out, "x: 30,", "x: 116,", 1), "y: 40", "y: 142", 1)},
		},
		{
			// x 208 would leave the tree over the box written by hand, told at the box: it is passed by.
			"a box written by hand where one move goes", open + ab + de + "  - box: { x: 170, y: 40, w: 60, h: 40, rows: [H] }\n",
			`s.yaml:4:5: the tree meets tree 40,20 120x98: write x: 278, or y: 142`,
			[]string{open + ab + strings.Replace(de, "x: 120", "x: 278", 1) + "  - box: { x: 170, y: 40, w: 60, h: 40, rows: [H] }\n"},
		},
		{
			// The x alone is tried from where the tree is brought inside the canvas, within where it stands inside.
			"x alone past sticking out", open + "  - tree: { x: 30, y: 20, root: { rows: [A] } }\n" + strings.Replace(out, "  - tree: { x: 100, y: 20, root: { rows: [Gateway], children: [{ rows: [Auth] }, { rows: [Orders] }] } }\n", "", 1),
			`s.yaml:4:5: the tree meets tree 6,20 48x29 and sticks out of the 166x158 canvas: write x: 194, or x: 116, y: 73`,
			[]string{open + "  - tree: { x: 30, y: 20, root: { rows: [A] } }\n" + strings.Replace(strings.Replace(out, "  - tree: { x: 100, y: 20, root: { rows: [Gateway], children: [{ rows: [Auth] }, { rows: [Orders] }] } }\n", "", 1), "x: 30,", "x: 194,", 1)},
		},
		{
			// With no room for it 24 apart (the height written), the y touching the other is told.
			"no room apart", "width: 160\nheight: 230\n" + open + strings.Replace(ab, "x: 100", "x: 80", 1) + strings.Replace(de, "x: 120", "x: 100", 1),
			`s.yaml:6:5: the tree meets tree 20,20 120x98: write y: 118`,
			[]string{"width: 160\nheight: 230\n" + open + strings.Replace(ab, "x: 100", "x: 80", 1) + strings.Replace(strings.Replace(de, "x: 120", "x: 100", 1), "y: 30", "y: 118", 1)},
		},
		{
			// Each tree or graph it meets, in the order written; the graph meets the first tree too.
			"a tree and a graph", open + ab + graph + strings.Replace(de, "x: 120", "x: 150", 1),
			`s.yaml:4:5: the graph meets tree 40,20 120x98: write x: 184, or y: 142` + "\n" +
				`s.yaml:5:5: the tree meets tree 40,20 120x98, graph 150,20 56x82: write x: 254, or y: 126`,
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
// meets the other, or is narrower than it.
func TestMeetsNoMove(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ name, src, want string }{
		{
			"no room", "width: 100\nheight: 200\ntitle: T\nparts:\n" +
				"  - tree: { x: 50, y: 20, root: { rows: [A], children: [{ rows: [B] }, { rows: [C] }] } }\n" +
				"  - tree: { x: 70, y: 30, root: { rows: [D], children: [{ rows: [E] }] } }\n",
			`s.yaml:6:5: box "A" overlaps box "D" on y, spanning 20 to 49 and 30 to 59; move the tree or graph that laid out one of them, by its x and y`,
		},
		{
			"longer than the canvas", "width: 200\ntitle: T\nparts:\n" +
				"  - tree: { x: 100, y: 20, root: { rows: [A], children: [{ rows: [B] }, { rows: [C] }] } }\n" +
				"  - tree: { x: 100, y: 30, root: { rows: [Root two], children: [{ rows: [B1] }, { rows: [B2] }, { rows: [B3] }, { rows: [B4] }, { rows: [B5] }] } }\n",
			`s.yaml:5:5: edge "A"→"B" crosses edge "Root two"→"B1" at 64,79; move the tree or graph that laid out one of them, by its x and y`,
		},
	} {
		if _, got := draw(t, c.src, inspect); strings.Contains(got, "meets") || !strings.Contains(got, c.want) {
			t.Errorf("%s: told\n%s", c.name, got)
		}
	}
}

// The words of the line in Japanese, each piece in its language.
func TestMeetsJapanese(t *testing.T) {
	t.Parallel()

	src := "title: T\nparts:\n" +
		"  - tree: { x: 100, y: 20, root: { rows: [Gateway], children: [{ rows: [Auth] }, { rows: [Orders] }] } }\n" +
		"  - tree: { x: 30, y: 40, root: { rows: [Billing service], children: [{ rows: [Invoices] }, { rows: [Payments] }] } }\n"
	want := `s.yaml:4:5: その tree が tree 8,20 184x98 とぶつかり、212×158 のキャンバスからはみ出しています。x: 332 か x: 116, y: 142 と書いてください`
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

// The line goes through a page the server draws: floe __draw copies each mistake (usererr.Copy), which takes words and
// numbers alone.
func TestMeetsCopied(t *testing.T) {
	t.Parallel()

	src := "title: T\nparts:\n" +
		"  - tree: { x: 100, y: 20, root: { rows: [Gateway], children: [{ rows: [Auth] }, { rows: [Orders] }] } }\n" +
		"  - tree: { x: 30, y: 40, root: { rows: [Billing service], children: [{ rows: [Invoices] }, { rows: [Payments] }] } }\n" +
		"  - tree: { x: 100, y: 20, root: { rows: [A] } }\n"
	_, v, err := yamlpos.ParseMap("s.yaml", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	_, err = render("en")(drawer(t), v)
	var told usererr.List
	if !errors.As(err, &told) || len(told) == 0 {
		t.Fatalf("drawn: %v, want mistakes", err)
	}
	for _, e := range told {
		if _, err := usererr.Copy(e); err != nil {
			t.Error(err)
		}
	}
}
