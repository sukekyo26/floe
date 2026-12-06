package kit

import (
	"testing"

	floecss "floe/internal/css"
	"floe/internal/zoom"
)

// The look zoom styles the frame and the toolbar by the classes draw finds a frame by and the script works on
// (zoom.Frame, zoom.Tools): a name changed in one place alone fails here.
func TestZoomLookNames(t *testing.T) {
	t.Parallel()

	src, err := floeFiles.ReadFile("floe/parts/zoom/part.css")
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]bool{}
	toks := floecss.Tokens(src)
	for i := 1; i < len(toks); i++ {
		if toks[i-1].Type.String() == "Delim" && string(toks[i-1].Data) == "." && toks[i].Type.String() == "Ident" {
			classes[string(toks[i].Data)] = true
		}
	}
	for _, name := range []string{zoom.Frame, zoom.Tools} {
		if !classes[name] {
			t.Errorf("the look zoom's part.css styles no class %s", name)
		}
	}
}
