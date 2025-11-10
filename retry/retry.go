package retry

import (
	"context"
	"math"
	"time"
)

// Strategy defines how retries are performed
type Strategy struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
	Backoff     BackoffType
}

// BackoffType determines the delay calculation between retry attempts
type BackoffType int

const (
	// Linear increases delay by baseDelay each attempt
	Linear BackoffType = iota
	// Exponential doubles the delay each attempt
	Exponential
	// Constant keeps the same delay between each attempt
	Constant
)

// DefaultStrategy returns a strategy with sensible defaults
func DefaultStrategy() Strategy {
	return Strategy{
		MaxAttempts: 3,
		BaseDelay:   100 * time.Millisecond,
		MaxDelay:    5 * time.Second,
		Backoff:     Exponential,
	}
}

// Do executes the function with retries according to the strategy
func Do(ctx context.Context, strategy Strategy, fn func(ctx context.Context) error) error {
	var lastError error

	for attempt := 0; attempt < strategy.MaxAttempts; attempt++ {
		lastError = fn(ctx)
		if lastError == nil {
			return nil
		}

		// Don't sleep after the last attempt
		if attempt < strategy.MaxAttempts-1 {
			delay := calculateDelay(strategy, attempt)
			select {
			case <-time.After(delay):
				// Continue to next attempt
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}

	return lastError
}

// calculateDelay returns the appropriate delay for the given attempt number
func calculateDelay(strategy Strategy, attempt int) time.Duration {
	var delay time.Duration

	switch strategy.Backoff {
	case Constant:
		delay = strategy.BaseDelay
	case Linear:
		delay = strategy.BaseDelay * time.Duration(attempt+1)
	case Exponential:
		multiplier := math.Pow(2, float64(attempt))
		delay = time.Duration(float64(strategy.BaseDelay) * multiplier)
	}

	// Cap the delay at the maximum
	if delay > strategy.MaxDelay {
		delay = strategy.MaxDelay
	}

	return delay
}
