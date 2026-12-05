package cli

import (
	"maps"
	"time"

	"floe/internal/link"
)

// ShellWords is shellWords, for the tests outside the package to split a doc's command line as the guide's tests do.
var ShellWords = shellWords

// HomeVars, DefaultPlace and PlaceVar are homeVars, defaultPlace and placeVar, for the tests outside the package: the
// environment of a home, and the default places in it, as each system has them.
var (
	HomeKey      = link.HomeKey
	HomeVars     = homeVars
	DefaultPlace = defaultPlace
	PlaceVar     = placeVar
)

// HomeEnv is the environment of homeVars(home) with vars over it.
func HomeEnv(home string, vars map[string]string) map[string]string {
	env := homeVars(home)
	maps.Copy(env, vars)
	return env
}

// SetDrawLimit sets the memory the commands that draw may hold, for a test that runs floe as a process of its own.
func SetDrawLimit(n uint64) {
	drawLimit = n
}

// SetDrawTime sets how long one page, or one file of the commands that draw, may take to draw, for a test that
// runs floe as a process of its own.
func SetDrawTime(d time.Duration) {
	drawTime = d
}

// SetAnswersWait sets how often floe answers --wait reads the answers again, how long it reads a server gone, and how
// long one read may take, the same for every test, as the tests run side by side share them: a read is given seconds,
// as one through a proxy on a slow machine (Windows on CI) takes more than 100ms, and is then told gone.
func SetAnswersWait() {
	answersEvery, serverGone, answersRead = 10*time.Millisecond, 3*time.Second, 2*time.Second
}
