package main

import (
	"errors"
	"sync"
)

// errClosing refuses a change asked after the program started to end.
var errClosing = errors.New("program is closing")

// changes runs the audio changes of the program and keeps track of the ones in
// progress, so the program can wait for them before it ends.
type changes struct {
	mu      sync.Mutex
	closed  bool
	running sync.WaitGroup
}

// do runs change and returns its error. After close, it refuses the change
// without running it.
func (c *changes) do(change func() error) error {
	// The count is raised under the lock, so close cannot start waiting
	// between the check and the raise.
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return errClosing
	}
	c.running.Add(1)
	c.mu.Unlock()
	defer c.running.Done()
	return change()
}

// close refuses the changes asked from now on, and waits for the ones in
// progress to end.
func (c *changes) close() {
	c.mu.Lock()
	c.closed = true
	c.mu.Unlock()
	c.running.Wait()
}
