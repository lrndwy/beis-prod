CREATE TABLE IF NOT EXISTS immigration_laws_pdf (
    id SERIAL PRIMARY KEY,
    pdf_file VARCHAR(500) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE OR REPLACE FUNCTION update_immigration_laws_pdf_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_immigration_laws_pdf_updated_at
    BEFORE UPDATE ON immigration_laws_pdf
    FOR EACH ROW EXECUTE FUNCTION update_immigration_laws_pdf_updated_at_column();
