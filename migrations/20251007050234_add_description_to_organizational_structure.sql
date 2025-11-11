-- Migration: add_description_to_organizational_structure
-- Created: 2025-10-07 05:02:34
-- Description: add_description_to_organizational_structure

-- Add description column to organizational_structure table
ALTER TABLE organizational_structure
ADD COLUMN description TEXT;

-- Add comment for the new column
COMMENT ON COLUMN organizational_structure.description IS 'Description of the organizational structure position';
