package browsertest_test

import (
	"fmt"
	"strings"
	"testing"
)

// TestUINoDuplicateIDs: a wait that holds fails the test on the ids the management page holds twice, naming the page, the id and
// the elements; a frame's document, a page drawn whole and empty ids are not read.
func TestUINoDuplicateIDs(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	for _, c := range []struct { //nolint:paralleltest // the browser tests share one Chrome
		name, path, add, ready string
		want                   []string // what the one failure names; none for no failure
	}{
		{
			name:  "twice",
			path:  "/",
			add:   "document.body.append(Object.assign(document.createElement('i'), { id: 'twice' })); document.getElementById('keys').append(Object.assign(document.createElement('i'), { id: 'twice' }))",
			ready: "true",
			want:  []string{"once what was added was waited for, on /:", `id "twice" is on 2 elements`, `<i id="twice"> in dialog#keys; <i id="twice">`},
		},
		{
			name:  "frame",
			path:  "/",
			add:   "const f = document.createElement('iframe'); f.srcdoc = '<i id=\"x\"></i><i id=\"x\"></i><i id=\"list\"></i>'; f.onload = () => { window.inUp = f.contentDocument.querySelectorAll('[id]').length === 3; }; document.body.append(f)",
			ready: "window.inUp",
		},
		{
			name:  "raw",
			path:  "/a/own/?raw",
			add:   "for (let i = 0; i < 2; i++) document.body.append(Object.assign(document.createElement('i'), { id: 'twice' }))",
			ready: "true",
		},
		{
			name:  "empty",
			path:  "/",
			add:   "for (let i = 0; i < 2; i++) { const e = document.createElement('i'); e.id = ''; document.body.append(e); }",
			ready: "document.querySelectorAll('[id=\"\"]').length >= 2",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := newSite(t)
			s.floe(t, "publish", s.page(t, "own.yaml", "own", "<p>own</p>"), "--slug", "own")
			b := s.b
			b.navigate(c.path)
			var failed []string
			b.fail = func(format string, args ...any) { failed = append(failed, fmt.Sprintf(format, args...)) }
			b.eval(c.add)
			b.until("what was added", c.ready)
			switch {
			case c.want == nil && len(failed) > 0:
				t.Fatalf("failed on what it does not read: %q", failed)
			case c.want != nil && len(failed) != 1:
				t.Fatalf("failed %d times, want once: %q", len(failed), failed)
			}
			for _, w := range c.want {
				if !strings.Contains(failed[0], w) {
					t.Errorf("the failure does not name %s: %s", w, failed[0])
				}
			}
		})
	}
}
