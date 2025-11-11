CREATE TABLE IF NOT EXISTS immigration_laws_chapter (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS immigration_laws (
    id SERIAL PRIMARY KEY,
    immigration_laws_chapter_id INTEGER NOT NULL,
    title VARCHAR(255) NOT NULL,
    articles JSONB NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (immigration_laws_chapter_id) REFERENCES immigration_laws_chapter(id) ON DELETE CASCADE
);

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_immigration_laws_chapter_updated_at
    BEFORE UPDATE ON immigration_laws_chapter
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_immigration_laws_updated_at
    BEFORE UPDATE ON immigration_laws
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
