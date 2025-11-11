-- Migration: add_vision_mission_table
-- Created: 2025-09-21 21:52:24
-- Description: add_vision_mission_table

-- Create vision_mission table
CREATE TABLE vision_mission (
    id SERIAL PRIMARY KEY,
    vision TEXT NOT NULL,
    mission TEXT NOT NULL,
    motto TEXT NOT NULL,
    service_promise TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Add trigger to automatically update updated_at column
CREATE OR REPLACE FUNCTION update_vision_mission_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER vision_mission_updated_at_trigger
    BEFORE UPDATE ON vision_mission
    FOR EACH ROW
    EXECUTE FUNCTION update_vision_mission_updated_at();

-- Insert default data
INSERT INTO vision_mission (vision, mission, motto, service_promise) VALUES
(
    'Menjadi lembaga imigrasi yang modern, profesional, dan terpercaya dalam memberikan pelayanan terbaik untuk kepentingan negara dan masyarakat',
    'Menyelenggarakan fungsi keimigrasian yang profesional, transparan, dan akuntabel untuk mendukung pembangunan nasional dan perlindungan kedaulatan negara',
    'Melayani dengan Hati, Melindungi dengan Tekad',
    '<p>Kami berkomitmen memberikan pelayanan terbaik dengan:</p><ul><li>Standar pelayanan yang tinggi dan konsisten</li><li>Proses yang cepat, mudah, dan transparan</li><li>Kepuasan pelanggan sebagai prioritas utama</li><li>Inovasi berkelanjutan dalam sistem pelayanan</li></ul>'
);
