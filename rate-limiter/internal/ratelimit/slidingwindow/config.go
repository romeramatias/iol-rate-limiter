package slidingwindow

import "time"

type Config struct {
	Limit  int
	Window time.Duration
}
