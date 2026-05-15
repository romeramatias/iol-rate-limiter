package slidingwindow

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/matiasromera/rate-limiter/internal/ratelimit"
	"github.com/matiasromera/rate-limiter/internal/ratelimit/store"
)

type Limiter struct {
	limit  int
	window time.Duration
	store  store.WindowStore
	clock  ratelimit.Clock
}

func New(config Config, windowStore store.WindowStore, clock ratelimit.Clock) (*Limiter, error) {
	if config.Limit <= 0 {
		return nil, fmt.Errorf("limit must be positive: %d", config.Limit)
	}
	if config.Window <= 0 {
		return nil, fmt.Errorf("window must be positive: %s", config.Window)
	}
	if windowStore == nil {
		return nil, errors.New("store is required")
	}
	if clock == nil {
		return nil, errors.New("clock is required")
	}

	return &Limiter{
		limit:  config.Limit,
		window: config.Window,
		store:  windowStore,
		clock:  clock,
	}, nil
}

func (l *Limiter) Allow(ctx context.Context, key string) (ratelimit.Decision, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return ratelimit.Decision{}, ratelimit.ErrKeyRequired
	}

	now := l.clock.Now()
	var decision ratelimit.Decision

	_, err := l.store.UpdateWindow(ctx, key, func(current store.WindowState, _ bool) (store.WindowState, error) {
		activeRequests := l.activeRequests(current.Requests, now)

		if len(activeRequests) >= l.limit {
			decision = ratelimit.Decision{
				Allowed:    false,
				Limit:      l.limit,
				Remaining:  0,
				RetryAfter: l.retryAfter(activeRequests[0], now),
			}

			return store.WindowState{Requests: activeRequests}, nil
		}

		nextRequests := append(activeRequests, now)
		decision = ratelimit.Decision{
			Allowed:   true,
			Limit:     l.limit,
			Remaining: l.limit - len(nextRequests),
		}

		return store.WindowState{Requests: nextRequests}, nil
	})
	if err != nil {
		return ratelimit.Decision{}, fmt.Errorf("update window %q: %w", key, err)
	}

	return decision, nil
}

func (l *Limiter) activeRequests(requests []time.Time, now time.Time) []time.Time {
	windowStart := now.Add(-l.window)
	active := make([]time.Time, 0, len(requests))

	for _, requestTime := range requests {
		if requestTime.After(windowStart) {
			active = append(active, requestTime)
		}
	}

	return active
}

func (l *Limiter) retryAfter(oldestRequest time.Time, now time.Time) time.Duration {
	retryAfter := oldestRequest.Add(l.window).Sub(now)
	if retryAfter <= 0 {
		return 0
	}

	return retryAfter
}
