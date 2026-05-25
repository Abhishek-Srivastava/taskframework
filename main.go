package main

import (
	"fmt"
	"log"
	"time"

	"taskframework/db"
	"taskframework/task"
	"taskframework/worker"
)

func main() {
	// Initialise the in-memory database.
	database := db.New()

	// Define a simple handler that simulates work.
	handler := func(payload map[string]interface{}) (string, error) {
		duration, ok := payload["duration_ms"].(int)
		if !ok {
			duration = 500
		}
		time.Sleep(time.Duration(duration) * time.Millisecond)

		if msg, ok := payload["fail"].(bool); ok && msg {
			return "", fmt.Errorf("simulated failure")
		}

		return fmt.Sprintf("processed with payload keys: %d", len(payload)), nil
	}

	// Create and start a worker pool with 3 workers and a queue capacity of 10.
	pool := worker.NewPool(3, 10, database, handler)
	pool.Start()

	// Create some tasks and persist them in the DB.
	tasks := []*task.Task{
		{
			ID:        "task-1",
			Name:      "Quick Job",
			Payload:   map[string]interface{}{"duration_ms": 200, "data": "hello"},
			Status:    task.StatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "task-2",
			Name:      "Slow Job",
			Payload:   map[string]interface{}{"duration_ms": 1000, "data": "world"},
			Status:    task.StatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "task-3",
			Name:      "Failing Job",
			Payload:   map[string]interface{}{"duration_ms": 300, "fail": true},
			Status:    task.StatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),

		},
	}

	for _, t := range tasks {
		if err := database.Create(t); err != nil {
			log.Fatalf("failed to create task %s: %v", t.ID, err)
		}
		pool.Submit(t.ID)
	}

	// Give workers time to finish.
	time.Sleep(3 * time.Second)

	// Print final task states.
	fmt.Println("\n--- Final Task States ---")
	for _, t := range database.List() {
		fmt.Printf("ID: %s | Name: %s | Status: %s | Result: %s | Error: %s\n",
			t.ID, t.Name, t.Status, t.Result, t.Error)
	}

	pool.Stop()
}
