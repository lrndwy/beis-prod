-- Migration: add_timeline_title_to_history
-- Created: 2025-01-27 00:00:00
-- Description: Add timeline_title field to history table

-- Add timeline_title column to history table
ALTER TABLE history ADD COLUMN IF NOT EXISTS timeline_title VARCHAR(255);

-- Add index for timeline_title if needed
CREATE INDEX IF NOT EXISTS idx_history_timeline_title ON history(timeline_title);
