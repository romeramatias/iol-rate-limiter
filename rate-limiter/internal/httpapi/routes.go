package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/matiasromera/rate-limiter/internal/ratelimit"
)

func NewRouter(rateLimiter ratelimit.Limiter) http.Handler {
	router := chi.NewRouter()
	NewHandler(rateLimiter).RegisterRoutes(router)

	return router
}

func (h *Handler) RegisterRoutes(router chi.Router) {
	router.Get(healthPath, h.health)
	router.Get(limitedPath, h.limited)
}
