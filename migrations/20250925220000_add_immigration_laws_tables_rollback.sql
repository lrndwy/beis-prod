DROP TRIGGER IF EXISTS update_immigration_laws_updated_at ON immigration_laws;
DROP TRIGGER IF EXISTS update_immigration_laws_chapter_updated_at ON immigration_laws_chapter;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS immigration_laws;
DROP TABLE IF EXISTS immigration_laws_chapter;
