-- Migration: add_working_area_table
-- Created: 2025-09-21 22:31:47
-- Description: add_working_area_table

-- Create working_area table
CREATE TABLE working_area (
    id SERIAL PRIMARY KEY,
    first_content TEXT NOT NULL,
    second_content TEXT NOT NULL,
    third_content TEXT NOT NULL,
    fourth_content TEXT NOT NULL,
    fifth_content TEXT NOT NULL,
    image_content VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert default data
INSERT INTO working_area (
    first_content,
    second_content,
    third_content,
    fourth_content,
    fifth_content,
    image_content
) VALUES (
    'Ini konten pertama',
    'Ini konten kedua',
    'Ini konten ketiga',
    'Ini konten keempat',
    'Ini konten kelima',
    'image.jpg'
);
