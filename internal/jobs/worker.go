package jobs

import (
    "context"
    "log"
    "time"

    "github.com/benmunyasya/taskmanager/internal/tasks"
)

// Worker is responsible for running background jobs.
// It holds a reference to the tasks service so it can perform operations.
type Worker struct {
    service *tasks.Service
}

// NewWorker creates a new Worker instance, injecting the tasks service.
func NewWorker(s *tasks.Service) *Worker {
    return &Worker{service: s}
}

// Start launches the worker loop in a goroutine.
// It uses a ticker to run jobs periodically (every 1 minute).
// The loop listens for either:
//   - ticker.C: time to run the job
//   - ctx.Done(): signal to stop the worker gracefully
func (w *Worker) Start(ctx context.Context) {
    ticker := time.NewTicker(1 * time.Minute) // run every minute
    defer ticker.Stop()

    log.Println("Background worker started...") // <-- log when worker starts

    for {
        select {
        case <-ticker.C:
            log.Println("Worker tick: checking overdue tasks...") // <-- log each tick
            if err := w.checkOverdueTasks(); err != nil {
                log.Printf("Job error: %v", err)
            } else {
                log.Println("Overdue task check completed successfully.") // <-- log success
            }
        case <-ctx.Done():
            // Context cancelled (e.g. server shutting down)
            log.Println("Worker shutting down...")
            return
        }
    }
}

// checkOverdueTasks calls the service layer to mark overdue tasks.
// This keeps the worker logic simple and delegates business rules to the service.
func (w *Worker) checkOverdueTasks() error {
    log.Println("Running overdue task check via service...") // <-- log before service call
    return w.service.MarkOverdue()
}
