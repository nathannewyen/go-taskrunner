package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDoSuccess(t *testing.T) {
	callCount := 0
	strategy := DefaultStrategy()

	err := Do(context.Background(), strategy, func(ctx context.Context) error {
		callCount++
		return nil
	})

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if callCount != 1 {
		t.Errorf("expected 1 call, got %d", callCount)
	}
}

func TestDoRetryThenSuccess(t *testing.T) {
	callCount := 0
	strategy := Strategy{
		MaxAttempts: 3,
		BaseDelay:   1 * time.Millisecond,
		MaxDelay:    10 * time.Millisecond,
		Backoff:     Constant,
	}

	err := Do(context.Background(), strategy, func(ctx context.Context) error {
		callCount++
		// Succeed on the third attempt
		if callCount < 3 {
			return errors.New("temporary failure")
		}
		return nil
	})

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if callCount != 3 {
		t.Errorf("expected 3 calls, got %d", callCount)
	}
}

func TestDoAllAttemptsFail(t *testing.T) {
	strategy := Strategy{
		MaxAttempts: 3,
		BaseDelay:   1 * time.Millisecond,
		MaxDelay:    10 * time.Millisecond,
		Backoff:     Constant,
	}

	persistentError := errors.New("persistent failure")
	err := Do(context.Background(), strategy, func(ctx context.Context) error {
		return persistentError
	})

	if err != persistentError {
		t.Errorf("expected persistent error, got %v", err)
	}
}

func TestDoContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	strategy := Strategy{
		MaxAttempts: 5,
		BaseDelay:   100 * time.Millisecond,
		MaxDelay:    1 * time.Second,
		Backoff:     Constant,
	}

	callCount := 0
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	err := Do(ctx, strategy, func(ctx context.Context) error {
		callCount++
		return errors.New("keep retrying")
	})

	if err != context.Canceled {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestExponentialBackoff(t *testing.T) {
	strategy := Strategy{
		MaxAttempts: 4,
		BaseDelay:   10 * time.Millisecond,
		MaxDelay:    1 * time.Second,
		Backoff:     Exponential,
	}

	// Verify delays: 10ms, 20ms, 40ms
	expectedDelays := []time.Duration{
		10 * time.Millisecond,
		20 * time.Millisecond,
		40 * time.Millisecond,
	}

	for i, expected := range expectedDelays {
		actual := calculateDelay(strategy, i)
		if actual != expected {
			t.Errorf("attempt %d: expected %v, got %v", i, expected, actual)
		}
	}
}

func TestLinearBackoff(t *testing.T) {
	strategy := Strategy{
		MaxAttempts: 4,
		BaseDelay:   10 * time.Millisecond,
		MaxDelay:    1 * time.Second,
		Backoff:     Linear,
	}

	// Verify delays: 10ms, 20ms, 30ms
	for i := 0; i < 3; i++ {
		expected := strategy.BaseDelay * time.Duration(i+1)
		actual := calculateDelay(strategy, i)
		if actual != expected {
			t.Errorf("attempt %d: expected %v, got %v", i, expected, actual)
		}
	}
}

func TestMaxDelayCap(t *testing.T) {
	strategy := Strategy{
		MaxAttempts: 10,
		BaseDelay:   100 * time.Millisecond,
		MaxDelay:    500 * time.Millisecond,
		Backoff:     Exponential,
	}

	// At attempt 5, exponential would be 3200ms, but should be capped at 500ms
	delay := calculateDelay(strategy, 5)
	if delay > strategy.MaxDelay {
		t.Errorf("delay %v exceeds max %v", delay, strategy.MaxDelay)
	}
}
