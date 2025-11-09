package runner

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Task represents a unit of work with a name and an executable function
type Task struct {
	Name string
	Fn   func(ctx context.Context) error
}

// Result holds the outcome of a single task execution
type Result struct {
	TaskName string
	Error    error
	Duration time.Duration
}

// Runner manages and executes a collection of tasks
type Runner struct {
	tasks       []Task
	concurrency int
	timeout     time.Duration
}

// New creates a Runner with the specified concurrency limit
func New(concurrency int) *Runner {
	return &Runner{
		tasks:       []Task{},
		concurrency: concurrency,
	}
}

// WithTimeout sets a maximum duration for each individual task
func (r *Runner) WithTimeout(duration time.Duration) *Runner {
	r.timeout = duration
	return r
}

// Add appends a task to the runner's queue
func (r *Runner) Add(name string, fn func(ctx context.Context) error) {
	r.tasks = append(r.tasks, Task{Name: name, Fn: fn})
}

// Run executes all tasks concurrently up to the concurrency limit
// and returns results for each task
func (r *Runner) Run(ctx context.Context) []Result {
	results := make([]Result, len(r.tasks))
	semaphore := make(chan struct{}, r.concurrency)
	var waitGroup sync.WaitGroup

	for i, task := range r.tasks {
		waitGroup.Add(1)
		go func(index int, currentTask Task) {
			defer waitGroup.Done()

			// Acquire a slot from the semaphore
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			// Apply per-task timeout if configured
			taskCtx := ctx
			if r.timeout > 0 {
				var cancel context.CancelFunc
				taskCtx, cancel = context.WithTimeout(ctx, r.timeout)
				defer cancel()
			}

			startTime := time.Now()
			taskError := currentTask.Fn(taskCtx)
			elapsed := time.Since(startTime)

			results[index] = Result{
				TaskName: currentTask.Name,
				Error:    taskError,
				Duration: elapsed,
			}
		}(i, task)
	}

	waitGroup.Wait()
	return results
}

// RunSequential executes all tasks one by one in the order they were added
func (r *Runner) RunSequential(ctx context.Context) []Result {
	results := make([]Result, 0, len(r.tasks))

	for _, task := range r.tasks {
		taskCtx := ctx
		if r.timeout > 0 {
			var cancel context.CancelFunc
			taskCtx, cancel = context.WithTimeout(ctx, r.timeout)
			defer cancel()
		}

		startTime := time.Now()
		taskError := task.Fn(taskCtx)
		elapsed := time.Since(startTime)

		results = append(results, Result{
			TaskName: task.Name,
			Error:    taskError,
			Duration: elapsed,
		})
	}

	return results
}

// Summary returns a formatted string summarizing all results
func Summary(results []Result) string {
	successCount := 0
	failureCount := 0
	var totalDuration time.Duration

	for _, result := range results {
		totalDuration += result.Duration
		if result.Error != nil {
			failureCount++
		} else {
			successCount++
		}
	}

	return fmt.Sprintf(
		"Tasks: %d total, %d succeeded, %d failed | Total duration: %s",
		len(results), successCount, failureCount, totalDuration.Round(time.Millisecond),
	)
}
