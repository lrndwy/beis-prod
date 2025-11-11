-- Migration: add_pages_table
-- Created: 2025-09-23 00:15:54
-- Description: add_pages_table

-- Create pages table
CREATE TABLE IF NOT EXISTS pages (
    id SERIAL PRIMARY KEY,
    page_title VARCHAR(255) NOT NULL,
    page_type INTEGER NOT NULL,
    content TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_pages_page_type ON pages(page_type);
