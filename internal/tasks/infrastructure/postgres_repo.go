package infrastructure

import (
    "context"               // Provides context for DB calls (cancellation, deadlines)
    "errors"                // Standard Go errors package
    "time"                  // Used for timestamps (created_at, updated_at)

    "github.com/jackc/pgx/v5/pgxpool" // PostgreSQL connection pool
    "github.com/benmunyasya/taskmanager/internal/tasks/model"
)

// PostgresRepo implements outbound.Repository using PostgreSQL.
type PostgresRepo struct {
    db *pgxpool.Pool // Connection pool to Postgres
}

// NewPostgresRepo creates a new instance of PostgresRepo.
func NewPostgresRepo(db *pgxpool.Pool) *PostgresRepo {
    return &PostgresRepo{db: db}
}

// FindAll returns all tasks belonging to a specific user.
func (r *PostgresRepo) FindAll(userID int) ([]model.Task, error) {
    // Run a query to fetch tasks where user_id matches the given userID.
    rows, err := r.db.Query(context.Background(),
        `SELECT id, user_id, title, description, due_date, priority, status, created_at, updated_at
         FROM tasks WHERE user_id=$1 ORDER BY created_at DESC`, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close() // Always close rows to free resources

    var tasks []model.Task
    // Iterate through each row returned by the query
    for rows.Next() {
        var t model.Task
        // Map each column from the row into the Task struct fields
        if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Description,
            &t.DueDate, &t.Priority, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
            return nil, err
        }
        tasks = append(tasks, t) // Add the task to the slice
    }
    return tasks, nil
}

// Save inserts a new task into the database.
func (r *PostgresRepo) Save(task model.Task) (model.Task, error) {
    now := time.Now()
    err := r.db.QueryRow(context.Background(),
        `INSERT INTO tasks (user_id, title, description, due_date, priority, status, created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
         RETURNING id`,
        task.UserID, task.Title, task.Description, task.DueDate, task.Priority, task.Status, now).
        Scan(&task.ID)
    if err != nil {
        return model.Task{}, err
    }
    task.CreatedAt = now
    task.UpdatedAt = now
    return task, nil
}

// Update modifies an existing task by ID.
func (r *PostgresRepo) Update(id int, task model.Task) (model.Task, error) {
    now := time.Now()
    cmd, err := r.db.Exec(context.Background(),
        `UPDATE tasks SET title=$1, description=$2, due_date=$3, priority=$4, status=$5, updated_at=$6
         WHERE id=$7`,
        task.Title, task.Description, task.DueDate, task.Priority, task.Status, now, id)
    if err != nil {
        return model.Task{}, err
    }
    if cmd.RowsAffected() == 0 {
        return model.Task{}, errors.New("task not found")
    }
    task.ID = id
    task.UpdatedAt = now
    return task, nil
}

// Delete removes a task by ID.
func (r *PostgresRepo) Delete(id int) error {
    cmd, err := r.db.Exec(context.Background(),
        `DELETE FROM tasks WHERE id=$1`, id)
    if err != nil {
        return err
    }
    if cmd.RowsAffected() == 0 {
        return errors.New("task not found")
    }
    return nil
}
func (r *PostgresRepo) MarkOverdueTasks() error {
    _, err := r.db.Exec( context.Background(),`
        UPDATE tasks
        SET status = 'OVERDUE'
        WHERE due_date < NOW() AND status = 'PENDING' `)
    return err
}
