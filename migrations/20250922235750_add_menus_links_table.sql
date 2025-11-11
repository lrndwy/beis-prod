-- Migration: add_menus_links_table
-- Created: 2025-09-22 23:57:50
-- Description: add_menus_links_table

-- Create menus_links table
CREATE TABLE IF NOT EXISTS menus_links (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    url TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_menus_links_is_active ON menus_links(is_active);
CREATE INDEX IF NOT EXISTS idx_menus_links_position ON menus_links(position);
