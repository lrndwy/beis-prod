-- Migration: remove_all_unique_constraints_satu_application_internship
-- Created: 2025-10-27 04:00:00
-- Description: Remove all unique constraints from satu_application_internship table to allow duplicate applications

-- UP Migration

-- Drop the composite unique constraint
ALTER TABLE satu_application_internship
DROP CONSTRAINT IF EXISTS satu_application_internship_email_id_card_unique;

-- Drop any remaining individual unique constraints
ALTER TABLE satu_application_internship
DROP CONSTRAINT IF EXISTS satu_application_internship_email_key;

ALTER TABLE satu_application_internship
DROP CONSTRAINT IF EXISTS satu_application_internship_id_card_number_key;

-- DOWN Migration

-- Add back the composite unique constraint (if needed in the future)
-- ALTER TABLE satu_application_internship
-- ADD CONSTRAINT satu_application_internship_email_id_card_unique
-- UNIQUE (email, id_card_number);
