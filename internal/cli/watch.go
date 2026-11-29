package cli

import (
	"cmp"
	"fmt"
	"time"

	"floe/internal/guard"
	"floe/internal/usererr"
)

// drawLimit is the memory the commands that draw may hold: guard.Limit, lower in a test.
var drawLimit uint64 = guard.Limit

// drawTime is how long one page, or one file of the commands that draw, may take to draw: guard.Time, shorter in a
// test. The server ends floe __draw past it.
var drawTime = guard.Time

// watchDrawing tells the watch of the memory and the time that the command draws file next, starting it at the first:
// the commands that draw call it before each page or data file, and the others never start it.
// LIMIT: a file's time runs on until the next file or drawn(): the few checks render makes of the page's path after
// the last file are timed as its, but not the page written, nor the mistakes told.
func (a *app) watchDrawing(file string) {
	if a.env.Exit == nil {
		return
	}
	if a.guard == nil {
		took := drawTime
		if a.untimed {
			took = 0
		}
		a.guard = guard.Start(drawLimit, took, a.stopDrawing)
	}
	a.guard.Drawing(file)
}

// drawn ends the watch of the memory once the command has drawn: the commands that draw call it, deferred, where they
// start to draw, so that what they hold after, the pages they write, is not watched.
// LIMIT: a watch that ends the process just as the command ends may write its mistake beside the command's output.
func (a *app) drawn() {
	a.guard.Stop()
	a.guard = nil
}

// stopDrawing tells, at file, that drawing it took more memory, or more time, than floe draws a page with, and ends
// the process.
// LIMIT: the mistakes of the files drawn before it are not told.
func (a *app) stopDrawing(file string, over guard.Over) {
	key, limit := "draw_memory", any(fmt.Sprintf("%d MiB", drawLimit>>20))
	if over == guard.OverTime {
		key, limit = "draw_time", int(drawTime/time.Second)
	}
	err := usererr.New(key, limit)
	if file != "" {
		err = usererr.NewAt(file, 0, 0, key, limit)
	}
	_, _ = fmt.Fprintln(a.env.Stderr, usererr.Tell(english, err).Render(named)) //nolint:errcheck // nowhere left to report
	a.env.Exit(cmp.Or(a.stopCode, exitFail))
}
