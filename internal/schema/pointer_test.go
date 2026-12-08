package schema_test

import (
	"testing"

	"floe/internal/schema"
	"floe/internal/usererr"
	"floe/internal/yamlpos"
)

// Pointer escapes ~ and / alone, a key of % as written, and yamlpos reads each back to its value's line.
func TestPointer(t *testing.T) {
	t.Parallel()

	src := []byte("a/b: 1\na~b: 2\na%2Fb: 3\nl: [x, y]\n")
	root, _, err := yamlpos.ParseMap("d.yaml", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		at   []string
		want string
		line int
	}{
		{[]string{"a/b"}, "#/a~1b", 1},
		{[]string{"a~b"}, "#/a~0b", 2},
		{[]string{"a%2Fb"}, "#/a%2Fb", 3},
		{[]string{"l", "1"}, "#/l/1", 4},
	} {
		got := schema.Pointer(c.at)
		if got != c.want {
			t.Errorf("Pointer(%q) = %s, want %s", c.at, got, c.want)
		}
		placed := yamlpos.Place(usererr.LibraryIn("", got, "x"), "d.yaml", root, nil)
		var found usererr.List
		if failed := found.Add(placed); failed != nil || len(found) != 1 || found[0].Line() != c.line {
			t.Errorf("%s read back at %v, want line %d", got, placed, c.line)
		}
	}
}
