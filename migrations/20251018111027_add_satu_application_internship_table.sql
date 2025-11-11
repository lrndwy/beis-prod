-- Migration: add_satu_application_internship_table
-- Created: 2025-10-18 11:10:27
-- Description: Create table for SATU application internship

-- UP Migration
CREATE TABLE IF NOT EXISTS satu_application_internship (
    id SERIAL PRIMARY KEY,
    full_name VARCHAR(255) NOT NULL,
    id_card_number VARCHAR(50) UNIQUE NOT NULL,
    university_name VARCHAR(255) NOT NULL,
    major VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    whatsapp_number VARCHAR(20) NOT NULL,
    internship_start_date DATE NOT NULL,
    internship_end_date DATE NOT NULL,
    applied_position VARCHAR(255) NOT NULL,
    application_date DATE DEFAULT CURRENT_DATE,
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    notes TEXT,
    ktp_file_path VARCHAR(500),
    student_card_file_path VARCHAR(500),
    recommendation_letter_file_path VARCHAR(500),
    internship_acceptance_letter_file_path VARCHAR(500),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_satu_application_internship_email ON satu_application_internship(email);
CREATE INDEX IF NOT EXISTS idx_satu_application_internship_id_card_number ON satu_application_internship(id_card_number);
CREATE INDEX IF NOT EXISTS idx_satu_application_internship_status ON satu_application_internship(status);
CREATE INDEX IF NOT EXISTS idx_satu_application_internship_application_date ON satu_application_internship(application_date);
CREATE INDEX IF NOT EXISTS idx_satu_application_internship_internship_dates ON satu_application_internship(internship_start_date, internship_end_date);

-- Create trigger to automatically update updated_at timestamp
CREATE OR REPLACE FUNCTION update_satu_application_internship_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER trigger_update_satu_application_internship_updated_at
    BEFORE UPDATE ON satu_application_internship
    FOR EACH ROW
    EXECUTE FUNCTION update_satu_application_internship_updated_at();

-- DOWN Migration
-- DROP TRIGGER IF EXISTS trigger_update_satu_application_internship_updated_at ON satu_application_internship;
-- DROP FUNCTION IF EXISTS update_satu_application_internship_updated_at();
-- DROP INDEX IF EXISTS idx_satu_application_internship_internship_dates;
-- DROP INDEX IF EXISTS idx_satu_application_internship_application_date;
-- DROP INDEX IF EXISTS idx_satu_application_internship_status;
-- DROP INDEX IF EXISTS idx_satu_application_internship_id_card_number;
-- DROP INDEX IF EXISTS idx_satu_application_internship_email;
-- DROP TABLE IF EXISTS satu_application_internship;
