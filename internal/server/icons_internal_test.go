package server

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"syscall"
	"testing"

	"floe/internal/i18n"
	"floe/internal/icons"
	"floe/internal/usererr"
)

// A search leaves out an icon whose file the user can mend, saying why, and is refused for a failure of floe's: a
// built-in icon not read, or a name its set no longer holds as a fetch replaces it, which no file of the set mends.
// (A set's file cannot make Lookup fail so, which is why this is tested here and not through GET /api/icons.)
func TestLeftOut(t *testing.T) {
	t.Parallel()

	c := i18n.New("en")
	missing := &fs.PathError{Op: "open", Path: "cloud-sql.svg", Err: syscall.ENOENT}
	if said, mine := leftOut(c, usererr.CannotRead("gcp/cloud-sql.svg", missing)); !mine || !strings.Contains(said, "gcp/cloud-sql.svg") {
		t.Errorf("a file not there: %q, the user's %t", said, mine)
	}
	for _, err := range []error{
		fmt.Errorf("read the built-in icon lucide/user: %w", errors.New("broken")), icons.ErrNoIcon, icons.ErrNoSet,
	} {
		if said, mine := leftOut(c, err); mine {
			t.Errorf("%v: left out as the user's, %q", err, said)
		}
	}
}
