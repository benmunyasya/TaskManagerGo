package infrastructure // This package contains concrete implementations of repositories.

import (
    "errors" // Standard library package for creating error values.
    "github.com/benmunyasya/taskmanager/internal/tasks/model"
)

// MemoryRepo is a struct that stores tasks in memory.
// In Go, structs are used to group related data together.
type MemoryRepo struct {
    tasks []model.Task // Slice of Task structs.
}

// Constructor function: idiomatic Go uses "NewX" naming.
func NewMemoryRepo() *MemoryRepo {
    return &MemoryRepo{tasks: []model.Task{}} // Initialize with an empty slice.
}

// FindAll returns all tasks.
func (r *MemoryRepo) FindAll() ([]model.Task, error) {
    return r.tasks, nil // nil means "no error".
}

// Save adds a new task to the slice.
func (r *MemoryRepo) Save(task model.Task) (model.Task, error) {
    task.ID = len(r.tasks) + 1 // Assign ID based on slice length.
    r.tasks = append(r.tasks, task) // append adds an element to a slice.
    return task, nil
}

// Update modifies an existing task.
func (r *MemoryRepo) Update(id int, updated model.Task) (model.Task, error) {
    for i, t := range r.tasks { // range loops over slice elements.
        if t.ID == id {
            updated.ID = id
            r.tasks[i] = updated
            return updated, nil
        }
    }
    return model.Task{}, errors.New("task not found") // Return empty Task + error.
}

// Delete removes a task by ID.
func (r *MemoryRepo) Delete(id int) error {
    for i, t := range r.tasks {
        if t.ID == id {
            // Slice trick: remove element at index i.
            r.tasks = append(r.tasks[:i], r.tasks[i+1:]...)
            return nil
        }
    }
    return errors.New("task not found")
}
