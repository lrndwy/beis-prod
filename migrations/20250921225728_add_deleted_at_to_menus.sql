-- Migration: add_deleted_at_to_menus
-- Created: 2025-09-21 22:57:28
-- Description: Add deleted_at column to menus table for soft delete support

-- Add deleted_at column to menus table
ALTER TABLE menus ADD COLUMN deleted_at TIMESTAMP;

-- Create index for deleted_at column for better performance
CREATE INDEX idx_menus_deleted_at ON menus(deleted_at);
