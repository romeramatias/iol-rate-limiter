# Rate Limiter

Small Go prototype for the System Design implementation challenge.

## Run

```bash
go run ./cmd/server
```

Optional configuration:

```bash
HTTP_ADDR=:8080 \
RATE_LIMIT_CAPACITY=5 \
RATE_LIMIT_WINDOW=1m \
go run ./cmd/server
```

## Try it

```bash
curl -i -H 'X-API-Key: user-123' http://localhost:8080/limited
```

After the key reaches the configured capacity inside the active window, the
service returns `429 Too Many Requests`.

## Test

```bash
go test ./...
```

## Structure

```text
cmd/server                 server entrypoint
internal/app               dependency wiring
internal/config            environment configuration
internal/httpapi           Chi routes, handlers, DTOs, headers, responses
internal/ratelimit         domain contracts and shared types
internal/ratelimit/slidingwindow
                           sliding window implementation
internal/ratelimit/store   storage interface
internal/ratelimit/store/memory
                           in-memory window store
```

See `DESIGN.md` for architecture and trade-offs.
