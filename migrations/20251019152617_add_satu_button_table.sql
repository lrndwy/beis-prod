-- Migration: add_satu_button_table
-- Created: 2025-10-19 15:26:17
-- Description: add_satu_button_table

-- Add your SQL statements here
CREATE TABLE satu_button (
    id SERIAL PRIMARY KEY,
    nama VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    whatsapp_number VARCHAR(20),
    application_date DATE,
    intended_recipient VARCHAR(255),
    ktp_file_path VARCHAR(500),
    needs_notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
