package app

import (
	"net/http"

	"github.com/matiasromera/rate-limiter/internal/config"
	"github.com/matiasromera/rate-limiter/internal/httpapi"
	"github.com/matiasromera/rate-limiter/internal/ratelimit"
	"github.com/matiasromera/rate-limiter/internal/ratelimit/slidingwindow"
	"github.com/matiasromera/rate-limiter/internal/ratelimit/store/memory"
)

func NewServer(cfg config.Config) (*http.Server, error) {
	limiter, err := newRateLimiter(cfg)
	if err != nil {
		return nil, err
	}

	return &http.Server{
		Addr:    cfg.Address,
		Handler: httpapi.NewRouter(limiter),
	}, nil
}

func newRateLimiter(cfg config.Config) (ratelimit.Limiter, error) {
	return slidingwindow.New(slidingwindow.Config{
		Limit:  cfg.Capacity,
		Window: cfg.Window,
	}, memory.NewStore(), ratelimit.SystemClock{})
}
