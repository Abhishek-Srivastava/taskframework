package db

import (
	"fmt"
	"sync"

	"taskframework/task"
)

// InMemoryDB is a mock database that stores tasks in memory.
type InMemoryDB struct {
	mu    sync.RWMutex
	tasks map[string]*task.Task
}

// New creates a new InMemoryDB instance.
func New() *InMemoryDB {
	return &InMemoryDB{
		tasks: make(map[string]*task.Task),
	}
}

// Create inserts a new task into the database.
// Returns an error if a task with the same ID already exists.
func (db *InMemoryDB) Create(t *task.Task) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.tasks[t.ID]; exists {
		return fmt.Errorf("task with ID %s already exists", t.ID)
	}
	db.tasks[t.ID] = t
	return nil
}

// Get retrieves a task by its ID.
// Returns an error if the task is not found.
func (db *InMemoryDB) Get(id string) (*task.Task, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	t, exists := db.tasks[id]
	if !exists {
		return nil, fmt.Errorf("task with ID %s not found", id)
	}
	return t, nil
}

// Update replaces an existing task in the database.
// Returns an error if the task does not exist.
func (db *InMemoryDB) Update(t *task.Task) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.tasks[t.ID]; !exists {
		return fmt.Errorf("task with ID %s not found", t.ID)
	}
	db.tasks[t.ID] = t
	return nil
}

// Delete removes a task from the database by its ID.
// Returns an error if the task does not exist.
func (db *InMemoryDB) Delete(id string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := 
db.tasks[id]; !exists {
		return fmt.Errorf("task with ID %s not found", id)
	}
	delete(db.tasks, id)
	return nil
}

// List returns all tasks in the database.
func (db *InMemoryDB) List() []*task.Task {
	db.mu.RLock()
	defer db.mu.RUnlock()

	result := make([]*task.Task, 0, len(db.tasks))
	for _, t := range db.tasks {
		result = append(result, t)
	}
	return result
}
