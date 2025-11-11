-- Migration: add_menus_table
-- Created: 2025-09-21 22:53:47
-- Description: Create menus table for hierarchical menu management

-- Create menus table
CREATE TABLE menus (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    parent_id INTEGER REFERENCES menus(id) ON DELETE CASCADE,
    position INTEGER NOT NULL DEFAULT 0,
    url VARCHAR(500),
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- Create index for better performance
CREATE INDEX idx_menus_parent_id ON menus(parent_id);
CREATE INDEX idx_menus_position ON menus(position);
CREATE INDEX idx_menus_is_active ON menus(is_active);

-- Add trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_menus_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_menus_updated_at
    BEFORE UPDATE ON menus
    FOR EACH ROW
    EXECUTE FUNCTION update_menus_updated_at();
