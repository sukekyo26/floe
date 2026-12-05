package server

import (
	"os"
	"strings"
	"testing"
)

// TestAskIcon tells the mark of the page's answer buttons is the management page's AnswerIcon, which the frame's
// bar shows: one mark for the pane in both.
func TestAskIcon(t *testing.T) {
	t.Parallel()

	icons, err := os.ReadFile("../ui/web/src/components/icons.tsx")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(icons), `<path d="`+askIcon+`" />`) {
		t.Errorf("AnswerIcon in icons.tsx is not the path %q of askIcon", askIcon)
	}
}
