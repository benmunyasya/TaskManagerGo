package outbound // This package defines contracts (interfaces) for persistence.

// Import our Task model from the model package.
import "github.com/benmunyasya/taskmanager/internal/tasks/model"

// Repository interface defines the methods our service layer expects.
// Any type that implements these methods can be used as a repository.
type Repository interface {
    FindAll(userID int) ([]model.Task, error)   // Now takes userID
    Save(task model.Task) (model.Task, error) // Saves a new task.
    Update(id int, task model.Task) (model.Task, error) // Updates an existing task.
    Delete(id int) error     

    MarkOverdueTasks() error
                    // Deletes a task by ID.
}
