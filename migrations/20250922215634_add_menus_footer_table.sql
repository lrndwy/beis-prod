-- Migration: add_menus_footer_table
-- Created: 2025-09-22 21:56:34
-- Description: add_menus_footer_table

-- Create menus_footer table
CREATE TABLE IF NOT EXISTS menus_footer (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    url TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for faster queries
CREATE INDEX IF NOT EXISTS idx_menus_footer_is_active ON menus_footer(is_active);
CREATE INDEX IF NOT EXISTS idx_menus_footer_position ON menus_footer(position);
