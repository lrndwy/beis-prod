-- Migration: update_unique_constraints_satu_application_internship
-- Created: 2025-10-27 03:00:00
-- Description: Remove unique constraint from email field and add composite unique constraint on (email, id_card_number)

-- UP Migration

-- First, drop the existing unique constraint on email
-- Note: In PostgreSQL, when you specify UNIQUE in column definition, it creates a constraint
-- We need to find and drop the constraint by name
ALTER TABLE satu_application_internship DROP CONSTRAINT IF EXISTS satu_application_internship_email_key;

-- Drop the existing unique constraint on id_card_number as well
ALTER TABLE satu_application_internship DROP CONSTRAINT IF EXISTS satu_application_internship_id_card_number_key;

-- Add a composite unique constraint on (email, id_card_number)
ALTER TABLE satu_application_internship
ADD CONSTRAINT satu_application_internship_email_id_card_unique
UNIQUE (email, id_card_number);

-- DOWN Migration

-- Drop the composite unique constraint
ALTER TABLE satu_application_internship
DROP CONSTRAINT IF EXISTS satu_application_internship_email_id_card_unique;

-- Add back the individual unique constraints
ALTER TABLE satu_application_internship
ADD CONSTRAINT satu_application_internship_email_key
UNIQUE (email);

ALTER TABLE satu_application_internship
ADD CONSTRAINT satu_application_internship_id_card_number_key
UNIQUE (id_card_number);
