package memory

import (
	"context"
	"sync"

	"github.com/matiasromera/rate-limiter/internal/ratelimit/store"
)

type Store struct {
	mu      sync.Mutex
	windows map[string]store.WindowState
}

func NewStore() *Store {
	return &Store{
		windows: make(map[string]store.WindowState),
	}
}

func (s *Store) UpdateWindow(ctx context.Context, key string, mutate store.WindowMutator) (store.WindowState, error) {
	if err := ctx.Err(); err != nil {
		return store.WindowState{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	current, exists := s.windows[key]
	next, err := mutate(current, exists)
	if err != nil {
		return store.WindowState{}, err
	}

	s.windows[key] = next
	return next, nil
}
