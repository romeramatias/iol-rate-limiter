package store

import (
	"context"
	"time"
)

type WindowState struct {
	Requests []time.Time
}

type WindowMutator func(current WindowState, exists bool) (WindowState, error)

type WindowStore interface {
	UpdateWindow(ctx context.Context, key string, mutate WindowMutator) (WindowState, error)
}
