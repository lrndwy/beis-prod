-- Simple migration script for Kanim Soetta Backend
-- Menambahkan table dan field baru tanpa function dan trigger yang kompleks

-- ========================================
-- Modify press_conferences table
-- ========================================

ALTER TABLE public.press_conferences
ADD COLUMN IF NOT EXISTS image_url TEXT;

-- Tidak menambahkan is_active dan release_date karena sudah ada is_publish dan publish_date

ALTER TABLE public.press_conferences
ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE public.press_conferences
ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;

-- ========================================
-- Create new tables
-- ========================================

CREATE TABLE IF NOT EXISTS service_applications (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    type VARCHAR(20) NOT NULL CHECK (type IN ('single', 'multiple')),
    service_icon TEXT,
    is_active BOOLEAN DEFAULT true,
    publish_at TIMESTAMP,
    created_by INTEGER,
    updated_by INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE TABLE IF NOT EXISTS service_application_images (
    id SERIAL PRIMARY KEY,
    service_application_id INTEGER NOT NULL REFERENCES service_applications(id) ON DELETE CASCADE,
    image_url TEXT NOT NULL,
    position INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS service_application_links (
    id SERIAL PRIMARY KEY,
    service_application_id INTEGER NOT NULL REFERENCES service_applications(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    position INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS branding_settings (
    id SERIAL PRIMARY KEY,
    logo_file1 TEXT,
    logo_file2 TEXT,
    header_color VARCHAR(7),
    footer_color1 VARCHAR(7),
    footer_color2 VARCHAR(7),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE TABLE IF NOT EXISTS cek_pasport_api (
    id SERIAL PRIMARY KEY,
    url TEXT NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE TABLE IF NOT EXISTS page_sections (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    key VARCHAR(100) UNIQUE NOT NULL,
    order_index INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE TABLE IF NOT EXISTS social_accounts (
    id SERIAL PRIMARY KEY,
    provider VARCHAR(20) NOT NULL CHECK (provider IN ('twitter', 'tiktok', 'instagram', 'facebook')),
    username VARCHAR(255) NOT NULL,
    display_name VARCHAR(255) NOT NULL,
    last_synced_at TIMESTAMP,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS social_posts (
    id SERIAL PRIMARY KEY,
    social_accounts_id INTEGER NOT NULL REFERENCES social_accounts(id) ON DELETE CASCADE,
    posts_content JSONB NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS social_posts_settings (
    id SERIAL PRIMARY KEY,
    interval_time INTEGER NOT NULL DEFAULT 6,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ========================================
-- Update existing data
-- ========================================

-- Tidak perlu update data karena menggunakan field existing (is_publish dan publish_date)

UPDATE public.press_conferences
SET updated_at = COALESCE(updated_date, created_date)
WHERE updated_at IS NULL;

-- ========================================
-- Create indexes
-- ========================================

CREATE INDEX IF NOT EXISTS idx_press_conferences_news_category_id ON press_conferences(news_category_id);
CREATE INDEX IF NOT EXISTS idx_press_conferences_is_publish ON press_conferences(is_publish);
CREATE INDEX IF NOT EXISTS idx_press_conferences_publish_date ON press_conferences(publish_date);
CREATE INDEX IF NOT EXISTS idx_press_conferences_deleted_at ON press_conferences(deleted_at);

CREATE INDEX IF NOT EXISTS idx_service_applications_is_active ON service_applications(is_active);
CREATE INDEX IF NOT EXISTS idx_service_applications_publish_at ON service_applications(publish_at);
CREATE INDEX IF NOT EXISTS idx_service_applications_type ON service_applications(type);
CREATE INDEX IF NOT EXISTS idx_service_applications_created_by ON service_applications(created_by);
CREATE INDEX IF NOT EXISTS idx_service_applications_deleted_at ON service_applications(deleted_at);

CREATE INDEX IF NOT EXISTS idx_service_application_images_service_id ON service_application_images(service_application_id);
CREATE INDEX IF NOT EXISTS idx_service_application_images_position ON service_application_images(position);

CREATE INDEX IF NOT EXISTS idx_service_application_links_service_id ON service_application_links(service_application_id);
CREATE INDEX IF NOT EXISTS idx_service_application_links_position ON service_application_links(position);

CREATE INDEX IF NOT EXISTS idx_page_sections_key ON page_sections(key);
CREATE INDEX IF NOT EXISTS idx_page_sections_is_active ON page_sections(is_active);
CREATE INDEX IF NOT EXISTS idx_page_sections_order_index ON page_sections(order_index);
CREATE INDEX IF NOT EXISTS idx_page_sections_deleted_at ON page_sections(deleted_at);

CREATE INDEX IF NOT EXISTS idx_social_accounts_provider ON social_accounts(provider);
CREATE INDEX IF NOT EXISTS idx_social_accounts_is_active ON social_accounts(is_active);

CREATE INDEX IF NOT EXISTS idx_social_posts_social_accounts_id ON social_posts(social_accounts_id);
CREATE INDEX IF NOT EXISTS idx_social_posts_updated_at ON social_posts(updated_at);
