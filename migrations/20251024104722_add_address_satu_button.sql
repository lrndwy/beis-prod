-- Migration: add_address_satu_button
-- Created: 2025-10-24 10:47:22
-- Description: add_address_satu_button

-- Add your SQL statements here
-- Example:
-- CREATE TABLE example_table (
--     id SERIAL PRIMARY KEY,
--     name VARCHAR(255) NOT NULL,
--     created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
-- );

-- INSERT INTO example_table (name) VALUES ('example');
ALTER TABLE satu_button
ADD COLUMN "address" VARCHAR(512);
