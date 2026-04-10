-- Drop foreign key first, then users table
ALTER TABLE tasks DROP CONSTRAINT IF EXISTS fk_user;
DROP TABLE users;
