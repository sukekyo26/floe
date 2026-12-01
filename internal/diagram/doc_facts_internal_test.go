package diagram

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"floe/internal/i18n"
)

// The doc of diagrams quotes the limits, sizes and mistakes of diagrams as floe makes them: each text below, made
// from floe's constants, defaults and catalog, stands in the doc as many times as said.
func TestDiagramDocFacts(t *testing.T) {
	t.Parallel()

	src, err := os.ReadFile("../../docs/agents/diagrams.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(src)
	en := i18n.EnglishCatalog()
	ab := edgeWho(`"a"`, `"b"`)
	db := rect{}.named("icon", "db", Text{"en": "aws/amazon-rds"}, "").what //nolint:exhaustruct_v5 // a name alone
	_, decimals, _ := strings.Cut(num(1.0/3), ".")
	places := len(decimals)
	for _, q := range []struct {
		text  string
		times int
	}{
		{"more than " + strconv.Itoa(maxNodes) + " boxes, icons, groups and lanes", 1},
		{"more than " + strconv.Itoa(maxPassed) + " ranks", 1},
		{"and " + strconv.Itoa(canvasPad) + " more", 2},
		{"rounded up to a multiple of " + strconv.Itoa(widthStep), 1},
		{"plus " + num(2*markers[slices.IndexFunc(markers, func(m marker) bool { return m.Kind == "arrow" })].W), 2},
		{"| `r` | a size | " + num(dotR(&dot{})) + " |", 1},
		{"| `size` | a size | " + num(iconSize(&icon{})) + " |", 1},
		{"the middle of the bar, " + num(barH) + " tall", 1},
		{"starting " + num(barGap) + " past the right end", 1},
		{"below the icon, " + strconv.Itoa(iconLabelY-labelTop) + " under it and " + strconv.Itoa(labelH) + " tall", 1},
		{"by its box, " + num(labelWidth(Text{}, false)/2) + " wider each side than its text", 1},
		{en.Msg("diagram_too_narrow", `box "a"`, "A long title here", "", "<n>"), 1},
		{en.Msg("diagram_outside", labelWho(ab, Text{"en": "HTTPS-LONG-LABEL"}, labelClass(false)), "<w>", "<h>"), 1},
		{labelWho(ab, Text{"en": "HTTPS"}, labelClass(false)) + " 80,5.5 46x18", 1},
		{labelWho(ab, Text{"en": "HTTPS"}, labelClass(false)) + "`", 1},
		{"`" + labelWho("", Text{"en": "HTTPS"}, labelClass(false)) + "`", 1},
		{"runs through " + labelWho(db, Text{"en": "RDS"}, labelClass(false)), 1},
		{"Its length along the line: " + markerLengths(), 1},
		{"with " + strconv.Itoa(places) + " decimals at most", 1},
		{"rounded to " + strconv.Itoa(places) + " places", 1},
		{en.Msg("diagram_runs_through", `edge "a"→"c"`, `box "b"`), 1},
		{en.Msg("diagram_overlap", `box "a"`, `the heading of frame "F"`), 1},
		{en.Msg("diagram_overlap", `the icon of frame "G"`, `box "a"`), 1},
		{en.Msg("diagram_straddle", `box "a"`, `frame "F"`, "x", "<n>", "<n>", "<n>"), 1},
	} {
		if got := strings.Count(doc, q.text); got != q.times {
			t.Errorf("docs/agents/diagrams.md holds %q %d times, floe makes it %d: write it as floe makes it", q.text, got, q.times)
		}
	}
}

// Of texts as wide, a part is named by its English, else by the first of the wider by tag, as the doc of diagrams
// says in Names in inspect and mistakes.
func TestWidestTie(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		text Text
		want string
	}{
		{Text{"en": "abcd", "fr": "dcba"}, `"abcd"`},
		{Text{"en": "ab", "fr": "wxyz", "de": "zyxw"}, `"zyxw"`},
	} {
		if got := words(tt.text, "main"); got != tt.want {
			t.Errorf("%v is named %s, want %s", tt.text, got, tt.want)
		}
	}
	src, err := os.ReadFile("../../docs/agents/diagrams.md")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(src), "of texts as wide, English, else the first by its tag (`de` before `fr`)"); got != 1 {
		t.Errorf("docs/agents/diagrams.md says how a tie of widths names a part %d times, want 1", got)
	}
}

// markerLengths is how the doc of diagrams gives the markers' lengths: by length, shortest first, the markers of one
// length in markers' order (`a`, `b` and `c` 14).
func markerLengths() string {
	var lengths []float64
	byLength := map[float64][]string{}
	for _, m := range markers {
		if _, ok := byLength[m.W]; !ok {
			lengths = append(lengths, m.W)
		}
		byLength[m.W] = append(byLength[m.W], "`"+m.Kind+"`")
	}
	slices.Sort(lengths)
	parts := make([]string, 0, len(lengths))
	for _, w := range lengths {
		names := byLength[w]
		said := names[0]
		if n := len(names); n > 1 {
			said = strings.Join(names[:n-1], ", ") + " and " + names[n-1]
		}
		parts = append(parts, said+" "+num(w))
	}
	return strings.Join(parts, ", ")
}

// A bar stands from the lesser of x1 and x2, centred on its y, as the doc of diagrams says in bar.
func TestBarCentred(t *testing.T) {
	t.Parallel()

	r := barRect(&bar{Name: "", X1: 120, X2: 20, Y: 40, Tone: "", Label: nil}, "")
	if r.x != 20 || r.y+r.h/2 != 40 || r.h != barH {
		t.Errorf("a bar of x1 120, x2 20, y 40 stands at %v,%v %vx%v, want x 20, its middle at 40 and %v tall",
			r.x, r.y, r.w, r.h, barH)
	}
}
