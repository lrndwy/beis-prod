-- Migration: add_head_office_table
-- Created: 2025-09-24 01:21:02
-- Description: add_head_office_table

-- Create table head_office
CREATE TABLE IF NOT EXISTS head_office (
    id SERIAL PRIMARY KEY,
    year VARCHAR(100) NOT NULL,
    head_name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Helper function to set updated_at
CREATE OR REPLACE FUNCTION set_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger for head_office
DROP TRIGGER IF EXISTS set_timestamp_on_head_office ON head_office;
CREATE TRIGGER set_timestamp_on_head_office
BEFORE UPDATE ON head_office
FOR EACH ROW
EXECUTE FUNCTION set_timestamp();
