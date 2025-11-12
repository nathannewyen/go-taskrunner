package main

import (
	"context"
	"fmt"
	"time"

	"github.com/nathannewyen/go-taskrunner/runner"
)

func main() {
	// Create a runner that executes up to 3 tasks concurrently
	taskRunner := runner.New(3).WithTimeout(2 * time.Second)

	// Add sample tasks that simulate real work
	taskRunner.Add("fetch-users", func(ctx context.Context) error {
		time.Sleep(100 * time.Millisecond)
		fmt.Println("  fetched users")
		return nil
	})

	taskRunner.Add("fetch-orders", func(ctx context.Context) error {
		time.Sleep(150 * time.Millisecond)
		fmt.Println("  fetched orders")
		return nil
	})

	taskRunner.Add("fetch-products", func(ctx context.Context) error {
		time.Sleep(80 * time.Millisecond)
		fmt.Println("  fetched products")
		return nil
	})

	taskRunner.Add("generate-report", func(ctx context.Context) error {
		time.Sleep(200 * time.Millisecond)
		fmt.Println("  generated report")
		return nil
	})

	fmt.Println("Running tasks concurrently...")
	results := taskRunner.Run(context.Background())

	for _, result := range results {
		status := "OK"
		if result.Error != nil {
			status = result.Error.Error()
		}
		fmt.Printf("  [%s] %s (%s)\n", result.TaskName, status, result.Duration.Round(time.Millisecond))
	}

	fmt.Println(runner.Summary(results))
}
