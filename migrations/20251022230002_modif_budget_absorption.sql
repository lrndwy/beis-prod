-- Migration: modif_budget_absorption
-- Created: 2025-10-22 23:00:02
-- Description: modif_budget_absorption

-- Add your SQL statements here
-- Example:
-- CREATE TABLE example_table (
--     id SERIAL PRIMARY KEY,
--     name VARCHAR(255) NOT NULL,
--     created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
-- );


-- INSERT INTO example_table (name) VALUES ('example');
ALTER TABLE budget_absorption
ADD COLUMN ceiling BIGINT,
ADD COLUMN realization BIGINT;
