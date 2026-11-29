package drawproc

import (
	"fmt"
	"os"
	"time"
)

// Probe is a temporary measure for S522 (removed before merge): it appends what happened, when, to FLOE_PROBE_LOG.
func Probe(what string) {
	path := os.Getenv("FLOE_PROBE_LOG")
	if path == "" {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // temporary probe
	if err != nil {
		return
	}
	defer f.Close() //nolint:errcheck // temporary probe
	_, _ = fmt.Fprintf(f, "%s pid=%d %s\n", time.Now().UTC().Format("15:04:05.000"), os.Getpid(), what)
}
