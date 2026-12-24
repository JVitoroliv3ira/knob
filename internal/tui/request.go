package tui

// request is a change to an absolute value, in progress. Presses move wanted,
// and the command sends the value that was wanted when it started. When the
// command ends, the value wanted by then is sent if it is still not the one
// sent.
type request[T comparable] struct {
	seq      int  // tells this command from an older one
	sent     T    // value asked by the last command
	wanted   T    // value after every key press
	returned bool // the command ended and its confirmation is missing
}

// changed reports whether the value wanted differs from the one sent, so the
// command that ends must send the wanted one.
func (r request[T]) changed() bool { return r.wanted != r.sent }

// confirmed reports whether shown, the value the system lists, is the one sent.
func (r request[T]) confirmed(shown T) bool { return shown == r.sent }
