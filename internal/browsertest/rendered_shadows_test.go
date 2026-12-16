package browsertest_test

import "testing"

// TestRenderedShadows draws every-part in pebble and retro: a box in one that casts a shadow casts none (the colour is
// the box's alone; pebble's cells in its tables), and retro's cards keep the raised edge they draw inside themselves
// with --floe-inset.
func TestRenderedShadows(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	file := s.write(t, "every.yaml", s.everyPart(t)+shadowsExtra)
	for _, theme := range []string{"pebble", "retro"} {
		s.floe(t, "publish", file, "--slug", "shadows-"+theme, "--theme", theme)
	}
	s.b.navigate("/a/shadows-pebble/?raw")
	check(t, "held", []string{s.b.eval(measureCellShadows)}, "rgba(0, 0, 0, 0) in rgba(91, 65, 50, 0.22)")
	s.b.navigate("/a/shadows-retro/?raw")
	got := s.b.eval(`(() => { const s = getComputedStyle(document.querySelector('.card')).boxShadow; return (s.match(/inset/g) || []).length; })()`)
	check(t, "retro's raised edge", []string{got}, "3")
}
