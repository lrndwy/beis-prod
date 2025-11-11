-- Migration: update_file_path_url_press_conferences
-- Created: 2025-09-11 10:34:35
-- Description: update_file_path_url_press_conferences

-- Update file_path
UPDATE press_conferences
SET file_path = REPLACE(file_path, 'storages/uploads/press_conference/', '/static/press-releases/pdfs/')
WHERE file_path LIKE 'storages/uploads/press_conference/%.pdf';

-- Update file_url
UPDATE press_conferences
SET file_url = REPLACE(file_url, 'press_conference/', '/static/press-releases/pdfs/')
WHERE file_url LIKE 'press_conference/%';

-- INSERT INTO example_table (name) VALUES ('example');
