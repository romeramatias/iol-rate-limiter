package slidingwindow_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/matiasromera/rate-limiter/internal/ratelimit"
	"github.com/matiasromera/rate-limiter/internal/ratelimit/slidingwindow"
	"github.com/matiasromera/rate-limiter/internal/ratelimit/store/memory"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 2, 24, 15, 41, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.now
}

func (c *fakeClock) Add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.now = c.now.Add(d)
}

func newLimiter(t *testing.T, limit int, window time.Duration, clock ratelimit.Clock) *slidingwindow.Limiter {
	t.Helper()

	limiter, err := slidingwindow.New(slidingwindow.Config{
		Limit:  limit,
		Window: window,
	}, memory.NewStore(), clock)
	if err != nil {
		t.Fatalf("create sliding window limiter: %v", err)
	}

	return limiter
}

func TestSlidingWindowAllowsRequestsUntilLimitIsExhausted(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	limiter := newLimiter(t, 2, time.Minute, clock)

	first, err := limiter.Allow(ctx, "user-123")
	if err != nil {
		t.Fatalf("allow first request: %v", err)
	}

	second, err := limiter.Allow(ctx, "user-123")
	if err != nil {
		t.Fatalf("allow second request: %v", err)
	}

	third, err := limiter.Allow(ctx, "user-123")
	if err != nil {
		t.Fatalf("allow third request: %v", err)
	}

	if !first.Allowed || first.Remaining != 1 {
		t.Fatalf("first decision = %+v, want allowed with 1 request remaining", first)
	}
	if !second.Allowed || second.Remaining != 0 {
		t.Fatalf("second decision = %+v, want allowed with 0 requests remaining", second)
	}
	if third.Allowed {
		t.Fatalf("third decision = %+v, want rejected", third)
	}
	if third.RetryAfter != time.Minute {
		t.Fatalf("retry after = %s, want 1m", third.RetryAfter)
	}
}

func TestSlidingWindowDoesNotAllowExtraRequestsBeforeWindowExpires(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	limiter := newLimiter(t, 5, time.Minute, clock)

	for i := 0; i < 5; i++ {
		decision, err := limiter.Allow(ctx, "user-123")
		if err != nil {
			t.Fatalf("allow request %d: %v", i+1, err)
		}
		if !decision.Allowed {
			t.Fatalf("request %d rejected before limit was exhausted", i+1)
		}
	}

	clock.Add(5 * time.Second)

	for i := 0; i < 5; i++ {
		decision, err := limiter.Allow(ctx, "user-123")
		if err != nil {
			t.Fatalf("allow extra request %d: %v", i+1, err)
		}
		if decision.Allowed {
			t.Fatalf("extra request %d was allowed before the window expired", i+1)
		}
	}
}

func TestSlidingWindowAllowsRequestsAfterWindowExpires(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	limiter := newLimiter(t, 1, time.Minute, clock)

	first, err := limiter.Allow(ctx, "user-123")
	if err != nil {
		t.Fatalf("allow first request: %v", err)
	}

	clock.Add(time.Minute)

	second, err := limiter.Allow(ctx, "user-123")
	if err != nil {
		t.Fatalf("allow after window expires: %v", err)
	}

	if !first.Allowed {
		t.Fatalf("first decision = %+v, want allowed", first)
	}
	if !second.Allowed {
		t.Fatalf("second decision = %+v, want allowed after window expires", second)
	}
}

func TestSlidingWindowSeparatesStateByKey(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	limiter := newLimiter(t, 1, time.Minute, clock)

	firstUser, err := limiter.Allow(ctx, "user-123")
	if err != nil {
		t.Fatalf("allow first user: %v", err)
	}

	secondUser, err := limiter.Allow(ctx, "user-456")
	if err != nil {
		t.Fatalf("allow second user: %v", err)
	}

	firstUserAgain, err := limiter.Allow(ctx, "user-123")
	if err != nil {
		t.Fatalf("allow first user again: %v", err)
	}

	if !firstUser.Allowed {
		t.Fatalf("first user decision = %+v, want allowed", firstUser)
	}
	if !secondUser.Allowed {
		t.Fatalf("second user decision = %+v, want allowed with independent window", secondUser)
	}
	if firstUserAgain.Allowed {
		t.Fatalf("first user again decision = %+v, want rejected", firstUserAgain)
	}
}

func TestSlidingWindowRejectsEmptyKeys(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	limiter := newLimiter(t, 1, time.Minute, clock)

	_, err := limiter.Allow(ctx, "")
	if err == nil {
		t.Fatal("expected error for empty key")
	}
}

func TestSlidingWindowHandlesConcurrentRequestsAtomically(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	limiter := newLimiter(t, 10, time.Minute, clock)

	var allowed int64
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			decision, err := limiter.Allow(ctx, "user-123")
			if err != nil {
				t.Errorf("allow concurrent request: %v", err)
				return
			}
			if decision.Allowed {
				atomic.AddInt64(&allowed, 1)
			}
		}()
	}
	wg.Wait()

	if allowed != 10 {
		t.Fatalf("allowed requests = %d, want exactly limit 10", allowed)
	}
}
