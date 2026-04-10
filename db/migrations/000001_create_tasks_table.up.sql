-- Create tasks table to match Go model.Task
CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,                  -- Auto-incrementing ID
    title TEXT NOT NULL,                    -- Task title
    description TEXT NOT NULL,              -- Task description
    due_date TIMESTAMP NOT NULL,            -- Deadline
    priority INT NOT NULL CHECK (priority BETWEEN 1 AND 5), -- Priority 1–5
    tags TEXT[] DEFAULT '{}',               -- Array of tags (Go []string)
    status TEXT NOT NULL DEFAULT 'PENDING', -- Task status (Pending/InProgress/Completed/Archived)
    user_id INT NOT NULL,                   -- Owner of the task
    created_by TEXT NOT NULL,               -- Username or identifier of creator
    created_at TIMESTAMP DEFAULT now(),     -- Creation timestamp
    updated_at TIMESTAMP DEFAULT now()      -- Last update timestamp
);
