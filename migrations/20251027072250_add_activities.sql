-- Migration: add_activities
-- Created: 2025-10-27 07:22:50
-- Description: add_activities

-- Add your SQL statements here
-- Example:
-- CREATE TABLE example_table (
--     id SERIAL PRIMARY KEY,
--     name VARCHAR(255) NOT NULL,
--     created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
-- );

-- INSERT INTO example_table (name) VALUES ('example');
ALTER TABLE budget_absorption
ADD COLUMN activities INT;
