package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Address  string
	Capacity int
	Window   time.Duration
}

func FromEnv() (Config, error) {
	capacity, err := intFromEnv("RATE_LIMIT_CAPACITY", DefaultCapacity)
	if err != nil {
		return Config{}, err
	}

	window, err := durationFromEnv("RATE_LIMIT_WINDOW", DefaultWindow)
	if err != nil {
		return Config{}, err
	}

	if capacity <= 0 {
		return Config{}, fmt.Errorf("RATE_LIMIT_CAPACITY must be positive: %d", capacity)
	}

	if window <= 0 {
		return Config{}, fmt.Errorf("RATE_LIMIT_WINDOW must be positive: %s", window)
	}

	return Config{
		Address:  stringFromEnv("HTTP_ADDR", DefaultAddress),
		Capacity: capacity,
		Window:   window,
	}, nil
}

func stringFromEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func intFromEnv(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}

	return parsed, nil
}

func durationFromEnv(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}

	return parsed, nil
}
