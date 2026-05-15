package httpapi

import (
	"math"
	"net/http"
	"strconv"

	"github.com/matiasromera/rate-limiter/internal/ratelimit"
)

func writeRateLimitHeaders(w http.ResponseWriter, decision ratelimit.Decision) {
	w.Header().Set(rateLimitLimitHeader, strconv.Itoa(decision.Limit))
	w.Header().Set(rateLimitRemainingHeader, strconv.Itoa(decision.Remaining))
	if decision.RetryAfter > 0 {
		seconds := int(math.Ceil(decision.RetryAfter.Seconds()))
		w.Header().Set(retryAfterHeader, strconv.Itoa(seconds))
	}
}
