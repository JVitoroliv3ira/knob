package config

import "sync"

// Store saves the settings to one file. Each choice has a number that grows,
// so the last choice stays even when the calls arrive out of order.
type Store struct {
	path string

	mu   sync.Mutex
	last int // highest number received
}

// NewStore returns the store of the file at path.
func NewStore(path string) *Store {
	return &Store{path: path}
}

// Save saves the settings of the choice seq. A choice older than one already
// received is ignored, even if that one failed: it is no longer what the user
// wants.
func (s *Store) Save(seq int, settings Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if seq < s.last {
		return nil
	}
	s.last = seq
	return Save(s.path, settings)
}
