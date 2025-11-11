package cli

import (
	"fmt"
	"log"
	"strings"

	"backend-go-chi/internal/config"
	"backend-go-chi/internal/migration"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// MigrationCLI handles migration CLI commands
type MigrationCLI struct {
	manager *migration.MigrationManager
}

// NewMigrationCLI creates a new migration CLI
func NewMigrationCLI() (*MigrationCLI, error) {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := initDatabase(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Create migration manager
	migrationConfig := &migration.MigrationConfig{
		TableName: "migrations",
		Path:      "migrations",
	}

	manager, err := migration.NewMigrationManager(db, migrationConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create migration manager: %w", err)
	}

	return &MigrationCLI{
		manager: manager,
	}, nil
}

// initDatabase initializes database connection
func initDatabase(cfg *config.Config) (*gorm.DB, error) {
	// Prefer DATABASE_URL if provided, otherwise build DSN from parts
	dsn := cfg.Database.URL
	if dsn == "" {
		dsn = fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Jakarta",
			cfg.Database.Host,
			cfg.Database.User,
			cfg.Database.Password,
			cfg.Database.Name,
			cfg.Database.Port,
			cfg.Database.SSLMode,
		)
	}

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	}

	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return nil, err
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	return db, nil
}

// HandleCommand handles migration CLI commands
func (m *MigrationCLI) HandleCommand(args []string) {
	if len(args) == 0 {
		m.printUsage()
		return
	}

	command := args[0]

	switch command {
	case "create":
		if len(args) < 2 {
			log.Fatal("❌ Migration name is required. Usage: migration create <name>")
		}
		description := strings.Join(args[1:], " ")
		if err := m.manager.CreateMigration(description); err != nil {
			log.Fatal("❌ Failed to create migration:", err)
		}

	case "migrate":
		if err := m.manager.Migrate(); err != nil {
			log.Fatal("❌ Migration failed:", err)
		}

	case "rollback":
		if err := m.manager.Rollback(); err != nil {
			log.Fatal("❌ Rollback failed:", err)
		}

	case "status":
		if err := m.manager.Status(); err != nil {
			log.Fatal("❌ Failed to get status:", err)
		}

	case "list":
		m.listMigrations()

	case "help":
		m.printUsage()

	default:
		log.Printf("❌ Unknown command: %s", command)
		m.printUsage()
	}
}

// listMigrations lists all migrations
func (m *MigrationCLI) listMigrations() {
	allMigrations, err := m.manager.GetMigrations()
	if err != nil {
		log.Fatal("❌ Failed to get migrations:", err)
	}

	executedMigrations, err := m.manager.GetExecutedMigrations()
	if err != nil {
		log.Fatal("❌ Failed to get executed migrations:", err)
	}

	executedMap := make(map[string]bool)
	for _, migration := range executedMigrations {
		executedMap[migration.Name] = true
	}

	log.Println("📋 Available Migrations:")
	log.Println("========================")

	if len(allMigrations) == 0 {
		log.Println("No migrations found in migrations/ directory")
		return
	}

	for _, migration := range allMigrations {
		status := "⏳ Pending"
		if executedMap[migration.Name] {
			status = "✅ Executed"
		}
		log.Printf("%s %s - %s", status, migration.Name, migration.Description)
	}
}

// printUsage prints usage information
func (m *MigrationCLI) printUsage() {
	log.Println("🗄️  Migration CLI Commands:")
	log.Println("==========================")
	log.Println("")
	log.Println("Usage: go run cmd/server/main.go migration <command> [options]")
	log.Println("")
	log.Println("Commands:")
	log.Println("  create <name>     Create a new migration file")
	log.Println("  migrate           Run all pending migrations")
	log.Println("  rollback          Rollback the last migration")
	log.Println("  status            Show migration status")
	log.Println("  list              List all migrations")
	log.Println("  help              Show this help message")
	log.Println("")
	log.Println("Examples:")
	log.Println("  go run cmd/server/main.go migration create add_users_table")
	log.Println("  go run cmd/server/main.go migration migrate")
	log.Println("  go run cmd/server/main.go migration rollback")
	log.Println("  go run cmd/server/main.go migration status")
	log.Println("")
	log.Println("Migration File Format:")
	log.Println("  - Files should be named: YYYYMMDDHHMMSS_description.sql")
	log.Println("  - Example: 20240101120000_add_users_table.sql")
	log.Println("  - For rollback, create: 20240101120000_add_users_table_rollback.sql")
	log.Println("")
	log.Println("Migration Directory:")
	log.Println("  - All migration files should be placed in: migrations/")
	log.Println("  - The directory will be created automatically if it doesn't exist")
}
