package httpapi

const (
	apiKeyHeader = "X-API-Key"

	healthPath  = "/health"
	limitedPath = "/limited"

	contentTypeHeader = "Content-Type"
	jsonContentType   = "application/json"

	rateLimitLimitHeader     = "X-RateLimit-Limit"
	rateLimitRemainingHeader = "X-RateLimit-Remaining"
	retryAfterHeader         = "Retry-After"
)

const (
	errorMissingAPIKey     = "missing X-API-Key header"
	errorRateLimitFailed   = "rate limiter failed"
	errorRateLimitExceeded = "rate limit exceeded"
)
