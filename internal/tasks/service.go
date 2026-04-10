package tasks

import (
    "time"
    "github.com/benmunyasya/taskmanager/internal/tasks/model"
	 "github.com/benmunyasya/taskmanager/internal/tasks/outbound"

)




// Service struct holds dependencies (like the repository).
type Service struct {
    repo outbound.Repository
}

// Constructor function: idiomatic Go uses "NewX" naming.
func NewService(r outbound.Repository) *Service {
    return &Service{repo: r}
}

// Create a new task tied to a user.
func (s *Service) Create(task model.Task, userID int) (model.Task, error) {
    task.Status = model.Pending
    task.CreatedAt = time.Now()
    task.UpdatedAt = time.Now()
    task.UserID = userID //  assign owner
    return s.repo.Save(task)
}

// Get all tasks for a specific user.
func (s *Service) GetAll(userID int) ([]model.Task, error) {
    tasks, err := s.repo.FindAll( userID) // Pass userID to repo to filter at DB level if possible
    if err != nil {
        return nil, err
    }
    var filtered []model.Task
    for _, t := range tasks {
        if t.UserID == userID {
            filtered = append(filtered, t)
        }
    }
    return filtered, nil
}

// Update an existing task (only if owned by user).
func (s *Service) Update(id int, updated model.Task, userID int) (model.Task, error) {
    updated.UpdatedAt = time.Now()
    updated.UserID = userID
    return s.repo.Update(id, updated)
}

// Delete a task by ID (ownership enforced in repo/handler).
func (s *Service) Delete(id int, userID int) error {
    // You can enforce ownership check in repo or handler
    return s.repo.Delete(id)
}

// Filter tasks by status for a specific user.
func (s *Service) FilterByStatus(userID int, status model.Status) ([]model.Task, error) {
    tasks, err := s.repo.FindAll( userID) // Pass userID to repo to filter at DB level if possible
    if err != nil {
        return nil, err
    }
    var filtered []model.Task
    for _, t := range tasks {
        if t.UserID == userID && t.Status == status {
            filtered = append(filtered, t)
        }
    }
    return filtered, nil
}
func (s *Service) MarkOverdue() error {
    return s.repo.MarkOverdueTasks()
}

