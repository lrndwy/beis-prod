-- Migration: add_organizational_structure_table
-- Created: 2025-09-24 01:56:56
-- Description: add_organizational_structure_table

-- Enum type for divisions
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'organizational_division') THEN
        CREATE TYPE organizational_division AS ENUM (
            'Kepala Kantor',
            'Tata Usaha',
            'Teknologi Informasi dan Komunikasi',
            'Dokumen Perjalanan dan Izin Tinggal',
            'Intelijen dan Penindakan',
            'Tempat Pemeriksaan'
        );
    END IF;
END $$;

-- Create table organizational_structure
CREATE TABLE IF NOT EXISTS organizational_structure (
    id SERIAL PRIMARY KEY,
    title VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    division organizational_division NOT NULL,
    position VARCHAR(255) NOT NULL,
    nip VARCHAR(50) NOT NULL,
    image_url VARCHAR(500) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_head_division BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Helper to set updated_at
CREATE OR REPLACE FUNCTION set_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger for updated_at
DROP TRIGGER IF EXISTS organizational_structure_updated_at ON organizational_structure;
CREATE TRIGGER organizational_structure_updated_at
    BEFORE UPDATE ON organizational_structure
    FOR EACH ROW
    EXECUTE FUNCTION set_timestamp();

-- Seed initial data per division
INSERT INTO organizational_structure (title, name, division, position, nip, image_url, is_active, is_head_division)
VALUES
    -- Kepala Kantor (1)
    ('Drs.', 'Ahmad Fauzi', 'Kepala Kantor', 'Kepala Kantor Imigrasi Kelas I', '197508122005011001', 'https://example.com/images/ahmad_fauzi.jpg', TRUE, TRUE),

    -- Tata Usaha (3)
    ('S.E.', 'Dewi Sartika', 'Tata Usaha', 'Kasubag Tata Usaha', '198203252008022002', 'https://example.com/images/dewi_sartika.jpg', TRUE, TRUE),
    ('S.Sos.', 'Budi Hartono', 'Tata Usaha', 'Analis Kepegawaian', '198901102012031005', 'https://example.com/images/budi_hartono.jpg', TRUE, FALSE),
    ('A.Md.', 'Siti Aminah', 'Tata Usaha', 'Staf Tata Usaha', '199509172018012006', 'https://example.com/images/siti_aminah.jpg', TRUE, FALSE),

    -- Teknologi Informasi dan Komunikasi (3)
    ('S.Kom.', 'Rizky Pratama', 'Teknologi Informasi dan Komunikasi', 'Kasubsi TIK', '199001232014041003', 'https://example.com/images/rizky_pratama.jpg', TRUE, TRUE),
    ('S.Kom.', 'Nadia Putri', 'Teknologi Informasi dan Komunikasi', 'Administrator Sistem', '199311112016072001', 'https://example.com/images/nadia_putri.jpg', TRUE, FALSE),
    ('A.Md.', 'Yoga Saputra', 'Teknologi Informasi dan Komunikasi', 'Teknisi Jaringan', '199507212017082004', 'https://example.com/images/yoga_saputra.jpg', TRUE, FALSE),

    -- Dokumen Perjalanan dan Izin Tinggal (3)
    ('S.H.', 'Dian Wijaya', 'Dokumen Perjalanan dan Izin Tinggal', 'Kasubsi Dokumen Perjalanan', '198812052013032004', 'https://example.com/images/dian_wijaya.jpg', TRUE, TRUE),
    ('S.Sos.', 'Lina Marlina', 'Dokumen Perjalanan dan Izin Tinggal', 'Analis Keimigrasian', '199206252015052002', 'https://example.com/images/lina_marlina.jpg', TRUE, FALSE),
    ('A.Md.', 'Hendra Kurniawan', 'Dokumen Perjalanan dan Izin Tinggal', 'Staf Layanan', '199408162016062003', 'https://example.com/images/hendra_kurniawan.jpg', TRUE, FALSE),

    -- Intelijen dan Penindakan (3)
    ('S.H.', 'Farhan Akbar', 'Intelijen dan Penindakan', 'Kasubsi Intelijen', '198911302013032003', 'https://example.com/images/farhan_akbar.jpg', TRUE, TRUE),
    ('S.Sos.', 'Mega Sari', 'Intelijen dan Penindakan', 'Analis Intelijen', '199210202016082002', 'https://example.com/images/mega_sari.jpg', TRUE, FALSE),
    ('A.Md.', 'Dimas Aditya', 'Intelijen dan Penindakan', 'Staf Penindakan', '199506112017082005', 'https://example.com/images/dimas_aditya.jpg', TRUE, FALSE),

    -- Tempat Pemeriksaan (5)
    ('S.E.', 'Rama Pradana', 'Tempat Pemeriksaan', 'Kepala Regu Pemeriksaan', '198905142013032002', 'https://example.com/images/rama_pradana.jpg', TRUE, TRUE),
    ('A.Md.', 'Sari Wulandari', 'Tempat Pemeriksaan', 'Pemeriksa Dokumen', '199408032016062004', 'https://example.com/images/sari_wulandari.jpg', TRUE, FALSE),
    ('A.Md.', 'Agus Salim', 'Tempat Pemeriksaan', 'Pemeriksa Dokumen', '199312102016072003', 'https://example.com/images/agus_salim.jpg', TRUE, FALSE),
    ('A.Md.', 'Putri Ayu', 'Tempat Pemeriksaan', 'Pemeriksa Dokumen', '199602222018012007', 'https://example.com/images/putri_ayu.jpg', TRUE, FALSE),
    ('A.Md.', 'Bayu Ramadhan', 'Tempat Pemeriksaan', 'Pemeriksa Dokumen', '199511112017082006', 'https://example.com/images/bayu_ramadhan.jpg', TRUE, FALSE)
ON CONFLICT DO NOTHING;
