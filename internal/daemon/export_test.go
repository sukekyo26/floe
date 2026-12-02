package daemon

import "context"

// Background is background, for the tests to start a child as start does.
var Background = background

// Serves is serves, for the tests to start from a port seen as free.
func (s Server) Serves(ctx context.Context, p Status) (bool, error) { return s.serves(ctx, p) }
