package runner

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRunConcurrent(t *testing.T) {
	taskRunner := New(2)
	taskRunner.Add("task-a", func(ctx context.Context) error {
		time.Sleep(10 * time.Millisecond)
		return nil
	})
	taskRunner.Add("task-b", func(ctx context.Context) error {
		return nil
	})

	results := taskRunner.Run(context.Background())
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	for _, result := range results {
		if result.Error != nil {
			t.Errorf("task %s failed: %v", result.TaskName, result.Error)
		}
	}
}

func TestRunWithError(t *testing.T) {
	taskRunner := New(1)
	expectedError := errors.New("something went wrong")
	taskRunner.Add("failing-task", func(ctx context.Context) error {
		return expectedError
	})

	results := taskRunner.Run(context.Background())
	if results[0].Error != expectedError {
		t.Errorf("expected error %v, got %v", expectedError, results[0].Error)
	}
}

func TestRunSequential(t *testing.T) {
	taskRunner := New(1)
	executionOrder := []string{}

	taskRunner.Add("first", func(ctx context.Context) error {
		executionOrder = append(executionOrder, "first")
		return nil
	})
	taskRunner.Add("second", func(ctx context.Context) error {
		executionOrder = append(executionOrder, "second")
		return nil
	})

	taskRunner.RunSequential(context.Background())

	if executionOrder[0] != "first" || executionOrder[1] != "second" {
		t.Errorf("expected sequential order, got %v", executionOrder)
	}
}

func TestWithTimeout(t *testing.T) {
	taskRunner := New(1).WithTimeout(50 * time.Millisecond)
	taskRunner.Add("slow-task", func(ctx context.Context) error {
		select {
		case <-time.After(200 * time.Millisecond):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	results := taskRunner.Run(context.Background())
	if results[0].Error == nil {
		t.Error("expected timeout error, got nil")
	}
}

func TestSummary(t *testing.T) {
	results := []Result{
		{TaskName: "a", Error: nil, Duration: 100 * time.Millisecond},
		{TaskName: "b", Error: errors.New("fail"), Duration: 50 * time.Millisecond},
	}

	summaryText := Summary(results)
	if summaryText == "" {
		t.Error("summary should not be empty")
	}
}

func TestConcurrencyLimit(t *testing.T) {
	// Verify that only 2 tasks run at the same time
	maxConcurrent := 0
	currentConcurrent := 0
	var mu = make(chan struct{}, 1)

	taskRunner := New(2)
	for i := 0; i < 6; i++ {
		taskRunner.Add("task", func(ctx context.Context) error {
			mu <- struct{}{}
			currentConcurrent++
			if currentConcurrent > maxConcurrent {
				maxConcurrent = currentConcurrent
			}
			<-mu

			time.Sleep(20 * time.Millisecond)

			mu <- struct{}{}
			currentConcurrent--
			<-mu
			return nil
		})
	}

	taskRunner.Run(context.Background())
	if maxConcurrent > 2 {
		t.Errorf("expected max concurrency of 2, got %d", maxConcurrent)
	}
}
