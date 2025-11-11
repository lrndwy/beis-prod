-- Migration: add_status_to_satu_kain
-- Created: 2025-10-19 14:01:56
-- Description: Add status field to satu_kain table

-- UP Migration (what this migration does)
-- ======================================
ALTER TABLE satu_kain ADD COLUMN status VARCHAR(20) DEFAULT 'pending' NOT NULL;
