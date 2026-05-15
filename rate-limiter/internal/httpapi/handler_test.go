package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/matiasromera/rate-limiter/internal/httpapi"
	"github.com/matiasromera/rate-limiter/internal/ratelimit"
	"github.com/matiasromera/rate-limiter/internal/ratelimit/slidingwindow"
	"github.com/matiasromera/rate-limiter/internal/ratelimit/store/memory"
)

func newTestHandler(t *testing.T, capacity int) http.Handler {
	t.Helper()

	limiter, err := slidingwindow.New(slidingwindow.Config{
		Limit:  capacity,
		Window: time.Minute,
	}, memory.NewStore(), ratelimit.SystemClock{})
	if err != nil {
		t.Fatalf("create sliding window limiter: %v", err)
	}

	return httpapi.NewRouter(limiter)
}

func TestLimitedEndpointRequiresAPIKey(t *testing.T) {
	handler := newTestHandler(t, 1)
	req := httptest.NewRequest(http.MethodGet, "/limited", nil)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusBadRequest)
	}
}

func TestLimitedEndpointRejectsUnsupportedMethods(t *testing.T) {
	handler := newTestHandler(t, 1)
	req := httptest.NewRequest(http.MethodPost, "/limited", nil)
	req.Header.Set("X-API-Key", "user-123")
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusMethodNotAllowed)
	}
}

func TestLimitedEndpointRejectsBlankAPIKey(t *testing.T) {
	handler := newTestHandler(t, 1)
	req := httptest.NewRequest(http.MethodGet, "/limited", nil)
	req.Header.Set("X-API-Key", "   ")
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusBadRequest)
	}
}

func TestLimitedEndpointAllowsRequestWithinLimit(t *testing.T) {
	handler := newTestHandler(t, 1)
	req := httptest.NewRequest(http.MethodGet, "/limited", nil)
	req.Header.Set("X-API-Key", "user-123")
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
	if res.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("remaining header = %q, want 0", res.Header().Get("X-RateLimit-Remaining"))
	}
}

func TestLimitedEndpointReturnsTooManyRequestsWhenLimitIsExceeded(t *testing.T) {
	handler := newTestHandler(t, 1)

	first := httptest.NewRequest(http.MethodGet, "/limited", nil)
	first.Header.Set("X-API-Key", "user-123")
	firstRes := httptest.NewRecorder()
	handler.ServeHTTP(firstRes, first)

	second := httptest.NewRequest(http.MethodGet, "/limited", nil)
	second.Header.Set("X-API-Key", "user-123")
	secondRes := httptest.NewRecorder()
	handler.ServeHTTP(secondRes, second)

	if secondRes.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d", secondRes.Code, http.StatusTooManyRequests)
	}
	if secondRes.Header().Get("Retry-After") != "60" {
		t.Fatalf("retry-after header = %q, want 60", secondRes.Header().Get("Retry-After"))
	}
}

func TestHealthEndpointReturnsOK(t *testing.T) {
	handler := newTestHandler(t, 1)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
}
