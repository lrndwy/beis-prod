-- Migration: add_integration_system_table
-- Created: 2025-09-24 01:05:50
-- Description: add_integration_system_table


-- Create table: integration_system (single-row settings)
CREATE TABLE IF NOT EXISTS integration_system (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL DEFAULT 'sistem integrasi',
    content TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Ensure only a single row is used by app logic (not DB constraint)

-- Seed initial single row if table is empty (id = 1)
INSERT INTO integration_system (id, title, content)
SELECT 1, 'sistem integrasi', '<p>Content HTML</p>'
WHERE NOT EXISTS (SELECT 1 FROM integration_system);

-- Trigger to auto-update updated_at on row modification
-- Create helper function to set updated_at timestamp
CREATE OR REPLACE FUNCTION set_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS set_timestamp_on_integration_system ON integration_system;
CREATE TRIGGER set_timestamp_on_integration_system
BEFORE UPDATE ON integration_system
FOR EACH ROW
EXECUTE FUNCTION set_timestamp();
