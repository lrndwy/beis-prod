-- Migration: add_service_type_and_pdf_file_path_to_satu_internal_service
-- Created: 2025-10-18 01:49:21
-- Description: add_service_type_and_pdf_file_path_to_satu_internal_service

-- Add service_type and pdf_file_path columns to satu_internal_service table
ALTER TABLE satu_internal_service
ADD COLUMN service_type VARCHAR(10) CHECK (service_type IN ('pdf', 'url')),
ADD COLUMN pdf_file_path VARCHAR(500);

-- Create index for better performance
CREATE INDEX idx_satu_internal_service_service_type ON satu_internal_service(service_type);
