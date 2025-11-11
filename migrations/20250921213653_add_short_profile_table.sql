-- Migration: add_short_profile_table
-- Created: 2025-09-21 21:36:53
-- Description: add_short_profile_table

-- Create short_profile table
CREATE TABLE IF NOT EXISTS short_profile (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL DEFAULT 'Profil Singkat',
    content TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create index for better performance
CREATE INDEX IF NOT EXISTS idx_short_profile_id ON short_profile(id);

-- Insert default data (single record as per requirement)
INSERT INTO short_profile (title, content)
VALUES ('Profil Singkat', '<p>Ini adalah profil singkat default. Silakan update melalui admin panel.</p>')
ON CONFLICT DO NOTHING;
