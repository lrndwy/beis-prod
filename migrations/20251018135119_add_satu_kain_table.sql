-- Migration: add_satu_kain_table
-- Created: 2025-10-18 13:51:19
-- Description: add_satu_kain_table

CREATE TABLE satu_kain (
    id SERIAL PRIMARY KEY,
    full_name VARCHAR(255) NOT NULL,
    company VARCHAR(255),
    position VARCHAR(255),
    email VARCHAR(255),
    whatsapp_number VARCHAR(50),
    reason TEXT,
    company_address TEXT,
    ktp_file_path VARCHAR(500),
    request_letter_file_path VARCHAR(500),
    kain_letter_file_path VARCHAR(500),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
