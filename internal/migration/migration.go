package migration

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Migration represents a single migration
type Migration struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Filename    string    `json:"filename"`
	ExecutedAt  time.Time `json:"executed_at"`
	Checksum    string    `json:"checksum"`
	Description string    `json:"description"`
}

// MigrationManager handles database migrations
type MigrationManager struct {
	db     *gorm.DB
	sqlDB  *sql.DB
	path   string
	config *MigrationConfig
}

// MigrationConfig holds configuration for migrations
type MigrationConfig struct {
	TableName string
	Path      string
}

// NewMigrationManager creates a new migration manager
func NewMigrationManager(db *gorm.DB, config *MigrationConfig) (*MigrationManager, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// Set default config
	if config == nil {
		config = &MigrationConfig{
			TableName: "migrations",
			Path:      "migrations",
		}
	}

	manager := &MigrationManager{
		db:     db,
		sqlDB:  sqlDB,
		path:   config.Path,
		config: config,
	}

	// Ensure migrations table exists
	if err := manager.createMigrationsTable(); err != nil {
		return nil, err
	}

	return manager, nil
}

// createMigrationsTable creates the migrations tracking table
func (m *MigrationManager) createMigrationsTable() error {
	// First create the table with minimal schema if it doesn't exist
	baseQuery := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) UNIQUE NOT NULL,
			executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`, m.config.TableName)

	if err := m.db.Exec(baseQuery).Error; err != nil {
		return err
	}

	// Then check if we need to add new columns
	hasNewColumns, err := m.hasNewColumns()
	if err != nil {
		return err
	}

	if !hasNewColumns {
		log.Println("🔄 Upgrading migrations table schema...")

		// Add new columns one by one
		columns := []string{
			fmt.Sprintf("ALTER TABLE %s ADD COLUMN IF NOT EXISTS filename VARCHAR(255)", m.config.TableName),
			fmt.Sprintf("ALTER TABLE %s ADD COLUMN IF NOT EXISTS checksum VARCHAR(64)", m.config.TableName),
			fmt.Sprintf("ALTER TABLE %s ADD COLUMN IF NOT EXISTS description TEXT", m.config.TableName),
		}

		for _, columnQuery := range columns {
			if err := m.db.Exec(columnQuery).Error; err != nil {
				// Log error but continue - some columns might already exist
				log.Printf("⚠️  Warning: %v", err)
			}
		}

		// Update existing records to have filename based on name
		updateQuery := fmt.Sprintf("UPDATE %s SET filename = name || '.sql' WHERE filename IS NULL OR filename = ''", m.config.TableName)
		if err := m.db.Exec(updateQuery).Error; err != nil {
			log.Printf("⚠️  Warning updating filenames: %v", err)
		}

		log.Println("✅ Migrations table schema upgraded")
	}

	return nil
}

// GetMigrations returns all migration files in the migrations directory
func (m *MigrationManager) GetMigrations() ([]Migration, error) {
	var migrations []Migration

	files, err := ioutil.ReadDir(m.path)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}

		// Parse filename: YYYYMMDDHHMMSS_description.sql
		parts := strings.Split(file.Name(), "_")
		if len(parts) < 2 {
			continue
		}

		timestamp := parts[0]
		description := strings.TrimSuffix(strings.Join(parts[1:], "_"), ".sql")

		// Parse timestamp
		executedAt, err := time.Parse("20060102150405", timestamp)
		if err != nil {
			continue
		}

		migration := Migration{
			Name:        timestamp + "_" + description,
			Filename:    file.Name(),
			ExecutedAt:  executedAt,
			Description: description,
		}

		migrations = append(migrations, migration)
	}

	// Sort by timestamp
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].ExecutedAt.Before(migrations[j].ExecutedAt)
	})

	return migrations, nil
}

// GetExecutedMigrations returns migrations that have been executed
func (m *MigrationManager) GetExecutedMigrations() ([]Migration, error) {
	var migrations []Migration

	// First, check if the new columns exist
	hasNewColumns, err := m.hasNewColumns()
	if err != nil {
		return nil, err
	}

	var query string
	if hasNewColumns {
		query = fmt.Sprintf("SELECT id, name, filename, executed_at, COALESCE(checksum, '') as checksum, COALESCE(description, '') as description FROM %s ORDER BY executed_at ASC", m.config.TableName)
	} else {
		// Fallback to old format
		query = fmt.Sprintf("SELECT id, name, name as filename, executed_at, '' as checksum, '' as description FROM %s ORDER BY executed_at ASC", m.config.TableName)
	}

	rows, err := m.sqlDB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var migration Migration

		if hasNewColumns {
			// For new format with COALESCE, we can scan directly to strings
			err := rows.Scan(&migration.ID, &migration.Name, &migration.Filename, &migration.ExecutedAt, &migration.Checksum, &migration.Description)
			if err != nil {
				return nil, err
			}
		} else {
			// For old format, use NullString to handle potential NULLs
			var checksum sql.NullString
			var description sql.NullString

			err := rows.Scan(&migration.ID, &migration.Name, &migration.Filename, &migration.ExecutedAt, &checksum, &description)
			if err != nil {
				return nil, err
			}

			// Handle NULL values
			if checksum.Valid {
				migration.Checksum = checksum.String
			} else {
				migration.Checksum = ""
			}

			if description.Valid {
				migration.Description = description.String
			} else {
				migration.Description = ""
			}
		}

		migrations = append(migrations, migration)
	}

	return migrations, nil
}

// hasNewColumns checks if the migrations table has the new columns
func (m *MigrationManager) hasNewColumns() (bool, error) {
	query := `
		SELECT COUNT(*)
		FROM information_schema.columns
		WHERE table_name = $1 AND column_name = 'filename'
	`

	var count int
	err := m.sqlDB.QueryRow(query, m.config.TableName).Scan(&count)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// GetPendingMigrations returns migrations that haven't been executed yet
func (m *MigrationManager) GetPendingMigrations() ([]Migration, error) {
	allMigrations, err := m.GetMigrations()
	if err != nil {
		return nil, err
	}

	executedMigrations, err := m.GetExecutedMigrations()
	if err != nil {
		return nil, err
	}

	executedMap := make(map[string]bool)
	for _, migration := range executedMigrations {
		executedMap[migration.Name] = true
	}

	var pending []Migration
	for _, migration := range allMigrations {
		if !executedMap[migration.Name] {
			pending = append(pending, migration)
		}
	}

	return pending, nil
}

// Migrate runs all pending migrations
func (m *MigrationManager) Migrate() error {
	pending, err := m.GetPendingMigrations()
	if err != nil {
		return err
	}

	if len(pending) == 0 {
		log.Println("✅ No pending migrations found")
		return nil
	}

	log.Printf("🔄 Found %d pending migrations", len(pending))

	for _, migration := range pending {
		if err := m.runMigration(migration); err != nil {
			return fmt.Errorf("failed to run migration %s: %w", migration.Name, err)
		}
	}

	log.Println("✅ All migrations completed successfully")
	return nil
}

// runMigration executes a single migration
func (m *MigrationManager) runMigration(migration Migration) error {
	log.Printf("🔄 Running migration: %s", migration.Description)

	// Read migration file
	filePath := filepath.Join(m.path, migration.Filename)
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		return err
	}

	// Calculate checksum
	checksum := calculateChecksum(string(content))

	// Parse SQL statements
	statements := parseSQLStatements(string(content))

	// Begin transaction
	tx := m.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// Execute each statement
	for _, statement := range statements {
		statement = strings.TrimSpace(statement)
		if statement == "" || strings.HasPrefix(statement, "--") {
			continue
		}

		if err := tx.Exec(statement).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute statement: %w\nStatement: %s", err, statement)
		}
	}

	// Record migration as executed - check if new columns exist
	hasNewColumns, err := m.hasNewColumns()
	if err != nil {
		tx.Rollback()
		return err
	}

	var recordQuery string
	var recordArgs []interface{}

	if hasNewColumns {
		recordQuery = fmt.Sprintf(`
			INSERT INTO %s (name, filename, executed_at, checksum, description)
			VALUES (?, ?, ?, ?, ?)
		`, m.config.TableName)
		recordArgs = []interface{}{migration.Name, migration.Filename, time.Now(), checksum, migration.Description}
	} else {
		recordQuery = fmt.Sprintf(`
			INSERT INTO %s (name, executed_at)
			VALUES (?, ?)
		`, m.config.TableName)
		recordArgs = []interface{}{migration.Name, time.Now()}
	}

	if err := tx.Exec(recordQuery, recordArgs...).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return err
	}

	log.Printf("✅ Migration completed: %s", migration.Description)
	return nil
}

// Rollback rolls back the last migration
func (m *MigrationManager) Rollback() error {
	executed, err := m.GetExecutedMigrations()
	if err != nil {
		return err
	}

	if len(executed) == 0 {
		log.Println("ℹ️  No migrations to rollback")
		return nil
	}

	// Get the last executed migration
	lastMigration := executed[len(executed)-1]

	// Look for rollback file
	rollbackFilename := strings.Replace(lastMigration.Filename, ".sql", "_rollback.sql", 1)
	rollbackPath := filepath.Join(m.path, rollbackFilename)

	if _, err := os.Stat(rollbackPath); os.IsNotExist(err) {
		return fmt.Errorf("rollback file not found: %s", rollbackFilename)
	}

	log.Printf("🔄 Rolling back migration: %s", lastMigration.Description)

	// Read rollback file
	content, err := ioutil.ReadFile(rollbackPath)
	if err != nil {
		return err
	}

	// Parse SQL statements
	statements := parseSQLStatements(string(content))

	// Begin transaction
	tx := m.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// Execute each statement
	for _, statement := range statements {
		statement = strings.TrimSpace(statement)
		if statement == "" || strings.HasPrefix(statement, "--") {
			continue
		}

		if err := tx.Exec(statement).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute rollback statement: %w\nStatement: %s", err, statement)
		}
	}

	// Remove migration record
	deleteQuery := fmt.Sprintf("DELETE FROM %s WHERE name = ?", m.config.TableName)
	if err := tx.Exec(deleteQuery, lastMigration.Name).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return err
	}

	log.Printf("✅ Rollback completed: %s", lastMigration.Description)
	return nil
}

// CreateMigration creates a new migration file
func (m *MigrationManager) CreateMigration(description string) error {
	// Ensure migrations directory exists
	if err := os.MkdirAll(m.path, 0755); err != nil {
		return err
	}

	// Generate timestamp
	timestamp := time.Now().Format("20060102150405")
	filename := fmt.Sprintf("%s_%s.sql", timestamp, description)
	filePath := filepath.Join(m.path, filename)

	// Create migration file with template
	template := fmt.Sprintf(`-- Migration: %s
-- Created: %s
-- Description: %s

-- Add your SQL statements here
-- Example:
-- CREATE TABLE example_table (
--     id SERIAL PRIMARY KEY,
--     name VARCHAR(255) NOT NULL,
--     created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
-- );

-- INSERT INTO example_table (name) VALUES ('example');
`, description, time.Now().Format("2006-01-02 15:04:05"), description)

	if err := ioutil.WriteFile(filePath, []byte(template), 0644); err != nil {
		return err
	}

	log.Printf("✅ Created migration: %s", filename)
	return nil
}

// Status shows the status of all migrations
func (m *MigrationManager) Status() error {
	allMigrations, err := m.GetMigrations()
	if err != nil {
		return err
	}

	executedMigrations, err := m.GetExecutedMigrations()
	if err != nil {
		return err
	}

	executedMap := make(map[string]Migration)
	for _, migration := range executedMigrations {
		executedMap[migration.Name] = migration
	}

	log.Println("📊 Migration Status:")
	log.Println("==================")

	for _, migration := range allMigrations {
		if executed, exists := executedMap[migration.Name]; exists {
			log.Printf("✅ %s - %s (executed: %s)", migration.Name, migration.Description, executed.ExecutedAt.Format("2006-01-02 15:04:05"))
		} else {
			log.Printf("⏳ %s - %s (pending)", migration.Name, migration.Description)
		}
	}

	return nil
}

// parseSQLStatements parses SQL content and splits it into proper statements
func parseSQLStatements(sqlContent string) []string {
	var statements []string
	var currentStatement strings.Builder
	var inFunction bool
	var functionDelimiter string
	var inDollarQuote bool
	var dollarQuoteTag string

	lines := strings.Split(sqlContent, "\n")

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// Skip empty lines and comments
		if trimmedLine == "" || strings.HasPrefix(trimmedLine, "--") {
			continue
		}

		// Check for dollar-quoted string start
		if strings.Contains(trimmedLine, "$$") && !inDollarQuote {
			inDollarQuote = true
			// Extract the tag between $$
			parts := strings.Split(trimmedLine, "$$")
			if len(parts) >= 2 {
				dollarQuoteTag = "$$" + parts[1] + "$$"
			} else {
				dollarQuoteTag = "$$"
			}
		}

		// Check for dollar-quoted string end
		if inDollarQuote && strings.Contains(trimmedLine, dollarQuoteTag) {
			inDollarQuote = false
			dollarQuoteTag = ""
		}

		// Check for function start
		if !inDollarQuote && (strings.Contains(trimmedLine, "CREATE OR REPLACE FUNCTION") || strings.Contains(trimmedLine, "CREATE FUNCTION")) {
			inFunction = true
			// Look for the delimiter (e.g., $func$)
			if strings.Contains(trimmedLine, "$") {
				parts := strings.Split(trimmedLine, "$")
				if len(parts) >= 2 {
					functionDelimiter = "$" + parts[1] + "$"
				}
			}
		}

		// Add line to current statement
		currentStatement.WriteString(line)
		currentStatement.WriteString("\n")

		// Check for function end
		if inFunction && functionDelimiter != "" && strings.Contains(trimmedLine, functionDelimiter) {
			inFunction = false
			functionDelimiter = ""
		}

		// If not in function, not in dollar quote, and line ends with semicolon, it's a complete statement
		if !inFunction && !inDollarQuote && strings.HasSuffix(trimmedLine, ";") {
			statement := strings.TrimSpace(currentStatement.String())
			if statement != "" {
				statements = append(statements, statement)
			}
			currentStatement.Reset()
		}
	}

	// Add any remaining statement
	if currentStatement.Len() > 0 {
		statement := strings.TrimSpace(currentStatement.String())
		if statement != "" {
			statements = append(statements, statement)
		}
	}

	return statements
}

// calculateChecksum calculates a simple checksum for the content
func calculateChecksum(content string) string {
	// Simple checksum implementation
	hash := 0
	for _, char := range content {
		hash = hash*31 + int(char)
	}
	return fmt.Sprintf("%x", hash)
}
