package task

import "time"

// Status represents the current state of a task.
type Status string

const (
	StatusPending    Status = "PENDING"
	StatusInProgress Status = "IN_PROGRESS"
	StatusCompleted  Status = "COMPLETED"
	StatusFailed     Status = "FAILED"
)

// Task represents a unit of work to be processed by a worker.
type Task struct {
	ID        string
	Name      string
	Payload   map[string]interface{}
	Status    Status
	Result    string
	Error     string
	CreatedAt time.Time
	UpdatedAt time.Time
}
