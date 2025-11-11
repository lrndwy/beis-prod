-- Migration: add_image_to_vision_mission
-- Created: 2025-01-27 00:00:01
-- Description: Add image field to vision_mission table

-- Add image column to vision_mission table
ALTER TABLE vision_mission ADD COLUMN IF NOT EXISTS image VARCHAR(500);

-- Add index for image field if needed
CREATE INDEX IF NOT EXISTS idx_vision_mission_image ON vision_mission(image);
