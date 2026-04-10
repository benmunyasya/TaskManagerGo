package model // Package name matches folder. This file defines our Task entity.

import "time" // Importing Go's standard time library.

type Status string // Define a new type "Status" based on string. Helps enforce valid values.

const ( // Constants in Go are grouped with const().
    Pending    Status = "PENDING"
    InProgress Status = "IN_PROGRESS"
    Completed  Status = "COMPLETED"
    Archived   Status = "ARCHIVED"
)

// Structs in Go are like classes in other languages, but without methods.
// They group related fields together.
type Task struct {
    ID          int       `json:"id"`
    Title       string    `json:"title" validate:"required,min=3"`
    Description string    `json:"description" validate:"required"`
    DueDate     time.Time `json:"due_date" validate:"gte"`
    Priority    int       `json:"priority" validate:"min=1,max=5"`
    Tags        []string  `json:"tags"`
    Status      Status    `json:"status"`
    UserID      int       `json:"user_id"`
    CreatedBy   string    `json:"created_by"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
