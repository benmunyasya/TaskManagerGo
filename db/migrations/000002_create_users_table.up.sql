-- Create users table for authentication
CREATE TABLE users (
    id SERIAL PRIMARY KEY,                  -- Auto-incrementing user ID
    username TEXT UNIQUE NOT NULL,          -- Unique username
    password_hash TEXT NOT NULL,            -- Hashed password (bcrypt/argon2)
    created_at TIMESTAMP DEFAULT now(),     -- Account creation timestamp
    updated_at TIMESTAMP DEFAULT now()      -- Last update timestamp
);

-- Optional: link tasks to users
ALTER TABLE tasks
    ADD CONSTRAINT fk_user
    FOREIGN KEY (user_id) REFERENCES users(id)
    ON DELETE CASCADE;
