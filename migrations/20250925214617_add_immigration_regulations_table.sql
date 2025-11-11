-- Migration: Add immigration_regulations table
-- ===========================================
--
-- This migration creates the immigration_regulations table for storing
-- immigration regulation documents with categories and file uploads.
--
-- UP Migration (what this migration does)
-- ======================================
-- Creates immigration_regulations table with all required fields

CREATE TABLE IF NOT EXISTS immigration_regulations (
    id SERIAL PRIMARY KEY,
    title VARCHAR(500) NOT NULL,
    category VARCHAR(100) NOT NULL CHECK (category IN ('Peraturan Presiden', 'Peraturan Pemerintah', 'Peraturan Menteri', 'Peraturan SE Dirjenim')),
    publish_date DATE NOT NULL,
    pdf_file VARCHAR(500),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_immigration_regulations_category ON immigration_regulations(category);
CREATE INDEX IF NOT EXISTS idx_immigration_regulations_is_active ON immigration_regulations(is_active);
CREATE INDEX IF NOT EXISTS idx_immigration_regulations_publish_date ON immigration_regulations(publish_date);

-- Create trigger to automatically update updated_at timestamp
CREATE OR REPLACE FUNCTION update_immigration_regulations_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER trigger_immigration_regulations_updated_at
    BEFORE UPDATE ON immigration_regulations
    FOR EACH ROW
    EXECUTE FUNCTION update_immigration_regulations_updated_at();

-- DOWN Migration (what this migration undoes)
-- ==========================================
-- Drops the immigration_regulations table and related objects

-- DROP TRIGGER IF EXISTS trigger_immigration_regulations_updated_at ON immigration_regulations;
-- DROP FUNCTION IF EXISTS update_immigration_regulations_updated_at();
-- DROP INDEX IF EXISTS idx_immigration_regulations_publish_date;
-- DROP INDEX IF EXISTS idx_immigration_regulations_is_active;
-- DROP INDEX IF EXISTS idx_immigration_regulations_category;
-- DROP TABLE IF EXISTS immigration_regulations;

