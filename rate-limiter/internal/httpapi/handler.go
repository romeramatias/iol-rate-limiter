package httpapi

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/matiasromera/rate-limiter/internal/ratelimit"
)

type Handler struct {
	limiter ratelimit.Limiter
	logger  *slog.Logger
}

func NewHandler(rateLimiter ratelimit.Limiter) *Handler {
	return &Handler{
		limiter: rateLimiter,
		logger:  slog.Default(),
	}
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) limited(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(r.Header.Get(apiKeyHeader))
	if key == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: errorMissingAPIKey})
		return
	}

	decision, err := h.limiter.Allow(r.Context(), key)
	if err != nil {
		h.logger.Error("rate limiter failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: errorRateLimitFailed})
		return
	}

	writeRateLimitHeaders(w, decision)
	if !decision.Allowed {
		writeJSON(w, http.StatusTooManyRequests, limitedResponse{
			Error:        errorRateLimitExceeded,
			RetryAfterMS: decision.RetryAfter.Milliseconds(),
		})
		return
	}

	writeJSON(w, http.StatusOK, allowedResponse{
		Allowed:   true,
		Remaining: decision.Remaining,
	})
}
