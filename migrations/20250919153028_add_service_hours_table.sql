-- Migration: add_service_hours_table
-- Created: 2025-09-19 15:30:28
-- Description: add_service_hours_table

-- Create enum type (migration runs once, so IF NOT EXISTS guard is not necessary)
CREATE TYPE service_hours_title AS ENUM ('senin-kamis', 'jumat', 'sabtu');

-- Create table service_hours
CREATE TABLE IF NOT EXISTS service_hours (
    id SERIAL PRIMARY KEY,
    title service_hours_title UNIQUE NOT NULL,
    content TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Function to auto-update updated_at
CREATE OR REPLACE FUNCTION set_current_timestamp_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger to update updated_at before update
CREATE TRIGGER set_service_hours_updated_at
BEFORE UPDATE ON service_hours
FOR EACH ROW
EXECUTE FUNCTION set_current_timestamp_updated_at();

-- Seed initial rows (one per title)
INSERT INTO service_hours (title, content, is_active)
SELECT x.title, x.content, x.is_active
FROM (
    VALUES
        ('senin-kamis'::service_hours_title, '08:00 - 16:00', TRUE),
        ('jumat'::service_hours_title, '08:00 - 11:30', TRUE),
        ('sabtu'::service_hours_title, '08:00 - 12:00', FALSE)
) AS x(title, content, is_active)
ON CONFLICT (title) DO NOTHING;
