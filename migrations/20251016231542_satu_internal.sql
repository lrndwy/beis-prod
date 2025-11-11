-- Migration: satu_internal
-- Created: 2025-10-16 23:15:42
-- Description: satu_internal

-- Add your SQL statements here
-- Example:
-- Create the new table with the required structure
CREATE TABLE satu_internal_service (
    id SERIAL PRIMARY KEY,
    title VARCHAR(500) NOT NULL,
    category VARCHAR(50) NOT NULL CHECK (category IN ('kepegawaian', 'umum', 'keuangan')),
    image VARCHAR(500),
    description TEXT,
    published_date TIMESTAMP,
    url VARCHAR(500),
    show_in_home_page BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- INSERT INTO example_table (name) VALUES ('example');
