-- Migration: add_organizational_structure_image_table
-- Created: 2025-09-24 01:35:11
-- Description: add_organizational_structure_image_table

-- Create table organizational_structure_image (single-row settings)
CREATE TABLE IF NOT EXISTS organizational_structure_image (
    id SERIAL PRIMARY KEY,
    image_structure_file VARCHAR(255) NOT NULL,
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

-- Create trigger for updated_at
DROP TRIGGER IF EXISTS organizational_structure_image_updated_at ON organizational_structure_image;
CREATE TRIGGER organizational_structure_image_updated_at
    BEFORE UPDATE ON organizational_structure_image
    FOR EACH ROW
    EXECUTE FUNCTION set_timestamp();

-- Seed initial data (single row)
INSERT INTO organizational_structure_image (id, image_structure_file)
VALUES (1, 'floor_plan_level_3.png')
ON CONFLICT (id) DO NOTHING;
