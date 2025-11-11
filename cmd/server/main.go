package main

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"backend-go-chi/internal/auth"
	"backend-go-chi/internal/cli"
	"backend-go-chi/internal/config"
	"backend-go-chi/internal/cron"
	"backend-go-chi/internal/handlers"
	"backend-go-chi/internal/repository"
	"backend-go-chi/internal/router"
	"backend-go-chi/internal/seeds"
	"backend-go-chi/internal/services"
)

func main() {
	// Configure logger to remove timestamps
	log.SetFlags(0)

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize configuration
	cfg := config.Load()

	// Initialize database
	db, err := initDatabase(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Manual migration is required
	// Use: go run cmd/server/main.go migrate

	// Check for CLI commands
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migration":
			// Handle new migration CLI
			migrationCLI, err := cli.NewMigrationCLI()
			if err != nil {
				log.Fatal("❌ Failed to initialize migration CLI:", err)
			}
			migrationCLI.HandleCommand(os.Args[2:])
			return
		case "migrate":
			// Legacy migrate command (for backward compatibility)
			runLegacyMigrateCommand(db, os.Args[2:])
			return
		case "seed":
			runSeedCommand(db, os.Args[2:])
			return
		default:
			log.Printf("❌ Unknown command: %s", os.Args[1])
			printUsage()
			return
		}
	}

	// Initialize repositories (hanya yang diperlukan untuk public endpoints)
	brandingRepo := repository.NewBrandingSettingsRepository(db)
	passportAPIRepo := repository.NewPassportAPISettingsRepository(db)
	serviceRepo := repository.NewServiceApplicationRepository(db)
	pressReleaseRepo := repository.NewPressReleaseRepository(db)
	pageSectionRepo := repository.NewPageSectionRepository(db)
	socialAccountRepo := repository.NewSocialAccountRepository(db)
	socialPostRepo := repository.NewSocialPostRepository(db)
	socialPostsSettingsRepo := repository.NewSocialPostsSettingsRepository(db)
	userRepo := repository.NewUserRepository(db)
	serviceHoursRepo := repository.NewServiceHoursRepository(db)
	shortProfileRepo := repository.NewShortProfileRepository(db)
	visionMissionRepo := repository.NewVisionMissionRepository(db)
	workingAreaRepo := repository.NewWorkingAreaRepository(db)
	menuRepo := repository.NewMenuRepository(db)
	menuFooterRepo := repository.NewMenuFooterRepository(db)
	menuLinkRepo := repository.NewMenuLinkRepository(db)
	pageRepo := repository.NewPageRepository(db)
	integrationSystemRepo := repository.NewIntegrationSystemRepository(db)
	headOfficeRepo := repository.NewHeadOfficeRepository(db)
	organizationalStructureImageRepo := repository.NewOrganizationalStructureImageRepository(db)
	organizationalStructureRepo := repository.NewOrganizationalStructureRepository(db)
	historyRepo := repository.NewHistoryRepository(db)
	immigrationRegulationRepo := repository.NewImmigrationRegulationRepository(db)
	immigrationLawsChapterRepo := repository.NewImmigrationLawsChapterRepository(db)
	immigrationLawsRepo := repository.NewImmigrationLawsRepository(db)
	immigrationLawsPdfRepo := repository.NewImmigrationLawsPdfRepository(db)
	magazineRepo := repository.NewMagazineRepository(db)
	satuInternalServiceRepo := repository.NewSatuInternalServiceRepository(db)
	satuKainRepo := repository.NewSatuKainRepository(db)
	satuApplicationInternshipRepo := repository.NewSatuApplicationInternshipRepository(db)
	satuButtonRepo := repository.NewSatuButtonRepository(db)
	budgetAbsorptionRepo := repository.NewBudgetAbsorptionRepository(db)
	serviceAnnouncementRepo := repository.NewServiceAnnouncementRepository(db)
	immigrationComplexRepo := repository.NewImmigrationComplexRepository(db)
	publicServiceRepo := repository.NewPublicServiceRepository(db)
	publicServiceSectionRepo := repository.NewPublicServiceSectionRepository(db)

	// Initialize services
	brandingService := services.NewBrandingSettingsService(brandingRepo)
	passportAPIService := services.NewPassportAPISettingsService(passportAPIRepo)
	serviceService := services.NewServiceApplicationService(serviceRepo)
	pressReleaseService := services.NewPressReleaseService(pressReleaseRepo)
	pageSectionService := services.NewPageSectionService(pageSectionRepo)
	socialAccountService := services.NewSocialAccountService(socialAccountRepo)
	socialPostService := services.NewSocialPostService(socialPostRepo, socialAccountRepo)
	socialPostsSettingsService := services.NewSocialPostsSettingsService(socialPostsSettingsRepo)
	userService := services.NewUserService(userRepo, cfg.JWTSecret)
	serviceHoursService := services.NewServiceHoursService(serviceHoursRepo)
	shortProfileService := services.NewShortProfileService(shortProfileRepo)
	visionMissionService := services.NewVisionMissionService(visionMissionRepo)
	workingAreaService := services.NewWorkingAreaService(workingAreaRepo)
	menuService := services.NewMenuService(menuRepo)
	menuFooterService := services.NewMenuFooterService(menuFooterRepo)
	menuLinkService := services.NewMenuLinkService(menuLinkRepo)
	pageService := services.NewPageService(pageRepo)
	integrationSystemService := services.NewIntegrationSystemService(integrationSystemRepo)
	headOfficeService := services.NewHeadOfficeService(headOfficeRepo)
	organizationalStructureImageService := services.NewOrganizationalStructureImageService(organizationalStructureImageRepo)
	organizationalStructureService := services.NewOrganizationalStructureService(organizationalStructureRepo)
	historyService := services.NewHistoryService(historyRepo)
	immigrationRegulationService := services.NewImmigrationRegulationService(immigrationRegulationRepo)
	immigrationLawsChapterService := services.NewImmigrationLawsChapterService(immigrationLawsChapterRepo)
	immigrationLawsService := services.NewImmigrationLawsService(immigrationLawsRepo)
	immigrationLawsPdfService := services.NewImmigrationLawsPdfService(immigrationLawsPdfRepo)
	magazineService := services.NewMagazineService(magazineRepo)
	satuInternalServiceService := services.NewSatuInternalServiceService(satuInternalServiceRepo)
	satuApplicationInternshipService := services.NewSatuApplicationInternshipService(satuApplicationInternshipRepo)

	// Initialize email service with environment variables and improved error handling
	var emailService services.EmailServiceInterface
	emailService = initializeEmailService()

	// Perform email service health check if enabled
	if os.Getenv("EMAIL_HEALTH_CHECK_ENABLED") == "true" {
		if err := emailService.HealthCheck(); err != nil {
			log.Printf("❌ Email service health check failed: %v", err)
			log.Printf("📧 Falling back to dummy email service")
			emailService = services.NewDummyEmailService()
		} else {
			log.Printf("✅ Email service health check passed")
		}
	}

	satuKainService := services.NewSatuKainService(satuKainRepo, emailService)
	satuButtonService := services.NewSatuButtonService(satuButtonRepo, emailService)
	budgetAbsorptionService := services.NewBudgetAbsorptionService(budgetAbsorptionRepo)
	serviceAnnouncementService := services.NewServiceAnnouncementService(serviceAnnouncementRepo)
	immigrationComplexService := services.NewImmigrationComplexService(immigrationComplexRepo)
	publicServiceService := services.NewPublicServiceService(publicServiceRepo, publicServiceSectionRepo)
	publicServiceSectionService := services.NewPublicServiceSectionService(publicServiceSectionRepo)

	// Initialize export service
	exportService := services.NewExportService(satuApplicationInternshipService, satuKainService, satuButtonService)

	// Initialize external auth service
	externalAuthService := auth.NewExternalAuthService(cfg.Auth.ExternalHost, cfg.JWTSecret)

	// Initialize media service
	staticDir := "./static"
	mediaService := services.NewMediaService(staticDir)

	// Initialize cron manager
	cronManager := cron.NewCronManager(db, socialPostService, socialPostsSettingsService, cfg.Cron.RunOnStartup, cfg.Apify, cfg)

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler(db)
	brandingHandler := handlers.NewBrandingSettingsHandler(brandingService)
	passportAPIHandler := handlers.NewPassportAPISettingsHandler(passportAPIService)
	serviceHandler := handlers.NewServiceApplicationHandler(serviceService)
	pressReleaseHandler := handlers.NewPressReleaseHandler(pressReleaseService)
	pageSectionHandler := handlers.NewPageSectionHandler(pageSectionService)
	socialAccountHandler := handlers.NewSocialAccountHandler(socialAccountService)
	socialPostHandler := handlers.NewSocialPostHandler(socialPostService)
	socialPostsSettingsHandler := handlers.NewSocialPostsSettingsHandler(socialPostsSettingsService, cronManager)
	userHandler := handlers.NewUserHandler(userService)
	mediaHandler := handlers.NewMediaHandler(mediaService)
	serviceHoursHandler := handlers.NewServiceHoursHandler(serviceHoursService)
	shortProfileHandler := handlers.NewShortProfileHandler(shortProfileService)
	visionMissionHandler := handlers.NewVisionMissionHandler(visionMissionService)
	workingAreaHandler := handlers.NewWorkingAreaHandler(workingAreaService)
	menuHandler := handlers.NewMenuHandler(menuService)
	menusFooterHandler := handlers.NewMenusFooterHandler(menuFooterService)
	menusLinksHandler := handlers.NewMenusLinksHandler(menuLinkService)
	pagesHandler := handlers.NewPagesHandler(pageService)
	integrationSystemHandler := handlers.NewIntegrationSystemHandler(integrationSystemService)
	headOfficeHandler := handlers.NewHeadOfficeHandler(headOfficeService)
	organizationalStructureImageHandler := handlers.NewOrganizationalStructureImageHandler(organizationalStructureImageService)
	organizationalStructureHandler := handlers.NewOrganizationalStructureHandler(organizationalStructureService)
	historyHandler := handlers.NewHistoryHandler(historyService)
	immigrationRegulationHandler := handlers.NewImmigrationRegulationHandler(immigrationRegulationService)
	immigrationLawsChapterHandler := handlers.NewImmigrationLawsChapterHandler(immigrationLawsChapterService)
	immigrationLawsHandler := handlers.NewImmigrationLawsHandler(immigrationLawsService)
	immigrationLawsPdfHandler := handlers.NewImmigrationLawsPdfHandler(immigrationLawsPdfService)
	satuKainHandler := handlers.NewSatuKainHandler(satuKainService)
	magazineHandler := handlers.NewMagazineHandler(magazineService)
	satuInternalServiceHandler := handlers.NewSatuInternalServiceHandler(satuInternalServiceService)
	satuApplicationInternshipHandler := handlers.NewSatuApplicationInternshipHandler(satuApplicationInternshipService, emailService)
	satuButtonHandler := handlers.NewSatuButtonHandler(satuButtonService)
	budgetAbsorptionHandler := handlers.NewBudgetAbsorptionHandler(budgetAbsorptionService)
	serviceAnnouncementHandler := handlers.NewServiceAnnouncementHandler(serviceAnnouncementService)
	immigrationComplexHandler := handlers.NewImmigrationComplexHandler(immigrationComplexService)
	publicServiceHandler := handlers.NewPublicServiceHandler(publicServiceService, publicServiceSectionService)

	// Initialize export handler
	exportHandler := handlers.NewExportHandler(exportService)

	// Initialize router dependencies
	routerDeps := router.NewRouterDependencies(
		cfg,
		externalAuthService,
		cronManager,
		healthHandler,
		brandingHandler,
		passportAPIHandler,
		serviceHandler,
		pressReleaseHandler,
		pageSectionHandler,
		socialAccountHandler,
		socialPostHandler,
		socialPostsSettingsHandler,
		userHandler,
		mediaHandler,
		serviceHoursHandler,
		shortProfileHandler,
		visionMissionHandler,
		workingAreaHandler,
		menuHandler,
		menusFooterHandler,
		menusLinksHandler,
		pagesHandler,
		historyHandler,
		integrationSystemHandler,
		headOfficeHandler,
		organizationalStructureImageHandler,
		organizationalStructureHandler,
		immigrationRegulationHandler,
		immigrationLawsChapterHandler,
		immigrationLawsHandler,
		immigrationLawsPdfHandler,
		magazineHandler,
		satuInternalServiceHandler,
		satuApplicationInternshipHandler,
		satuKainHandler,
		satuButtonHandler,
		budgetAbsorptionHandler,
		serviceAnnouncementHandler,
		immigrationComplexHandler,
		exportHandler,
		publicServiceHandler,
	)

	// Initialize router
	r := router.SetupRouter(routerDeps)

	// Setup server with optimized timeouts for file uploads
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  60 * time.Second,  // Increased for file uploads
		WriteTimeout: 60 * time.Second,  // Increased for file uploads
		IdleTimeout:  120 * time.Second, // Increased for better connection handling
	}

	// Start cron manager
	cronManager.Start()

	// Start server in goroutine
	go func() {
		log.Printf("🚀 Server starting on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start:", err)
		}
	}()

	// Graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	log.Println("🛑 Shutting down server...")

	// Stop cron jobs
	cronManager.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("✅ Server exited")
}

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
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}

// initializeEmailService initializes the email service with environment variables
func initializeEmailService() services.EmailServiceInterface {
	// Get email configuration from environment variables
	emailEnabled := os.Getenv("EMAIL_ENABLED")
	credentialsPath := getEnvWithDefault("EMAIL_CREDENTIALS_PATH", "credentials.json")
	tokenPath := getEnvWithDefault("EMAIL_TOKEN_PATH", "gmail/token.json")
	adminEmail := getEnvWithDefault("EMAIL_ADMIN_EMAIL", "satu.soetta@gmail.com")

	// If email is explicitly disabled, return dummy service
	if emailEnabled == "false" {
		log.Printf("📧 Email service is disabled, using dummy email service")
		return services.NewDummyEmailService()
	}

	log.Printf("📧 Initializing email service with:")
	log.Printf("   Credentials: %s", credentialsPath)
	log.Printf("   Token: %s", tokenPath)
	log.Printf("   Admin Email: %s", adminEmail)

	// Check if credentials file exists
	if _, err := os.Stat(credentialsPath); os.IsNotExist(err) {
		log.Printf("❌ Email credentials file not found: %s", credentialsPath)
		log.Printf("📧 Please ensure credentials.json exists and contains valid Gmail API credentials")
		log.Printf("📧 Falling back to dummy email service")
		return services.NewDummyEmailService()
	}

	// Check if token file exists
	if _, err := os.Stat(tokenPath); os.IsNotExist(err) {
		log.Printf("❌ Email token file not found: %s", tokenPath)
		log.Printf("📧 Please run 'go run gmail.go' to generate the token file")
		log.Printf("📧 Falling back to dummy email service")
		return services.NewDummyEmailService()
	}

	// Try to initialize the real email service
	emailService, err := services.NewEmailService(credentialsPath, tokenPath, adminEmail)
	if err != nil {
		log.Printf("❌ Failed to initialize email service: %v", err)
		log.Printf("📧 Falling back to dummy email service")
		return services.NewDummyEmailService()
	}

	log.Printf("✅ Email service initialized successfully")
	return emailService
}

// getEnvWithDefault gets environment variable value or returns default
func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}


// runSeedCommand handles seed commands
func runSeedCommand(db *gorm.DB, args []string) {
	seedManager := seeds.NewSeedManager(db)

	if len(args) == 0 {
		// No arguments, run all seeders
		if err := seedManager.RunAll(); err != nil {
			log.Fatal("Failed to run seeders:", err)
		}
		return
	}

	switch args[0] {
	case "all":
		// Explicitly run all seeders
		if err := seedManager.RunAll(); err != nil {
			log.Fatal("Failed to run all seeders:", err)
		}
	case "list":
		// List all available seeders
		seedManager.ListSeeders()
	case "force":
		// Force run a specific seeder
		if len(args) < 2 {
			log.Fatal("Force command requires seeder name. Usage: seed force <seeder_name>")
		}
		if err := seedManager.ForceSeed(args[1]); err != nil {
			log.Fatal("Failed to force run seeder:", err)
		}
	default:
		// Run specific seeder
		if err := seedManager.RunSpecific(args[0]); err != nil {
			log.Fatal("Failed to run specific seeder:", err)
		}
	}
}

// runLegacyMigrateCommand handles legacy database migration
func runLegacyMigrateCommand(db *gorm.DB, args []string) {
	log.Println("🔄 Starting database migration...")

	// Check if migrations tracking table exists, create if not
	if err := createMigrationsTable(db); err != nil {
		log.Fatal("Failed to create migrations table:", err)
	}

	// Check for force flag
	forceMode := len(args) > 0 && args[0] == "force"

	// Check if migration has already been run (unless force mode)
	if !forceMode && hasRunMigration(db, "initial_migration") {
		log.Println("✅ Database migration has already been run.")
		log.Println("💡 Use 'migrate force' to run migration again (be careful with this!).")
		return
	}

	if forceMode {
		log.Println("⚠️  Force mode enabled - migration will run regardless of previous executions.")
	}

	// Read and execute the migration file
	migrationPath := filepath.Join("migrations", "migrate.sql")
	sqlContent, err := ioutil.ReadFile(migrationPath)
	if err != nil {
		log.Fatal("Failed to read migration file:", err)
	}

	// Parse SQL content properly to handle PostgreSQL functions
	statements := parseSQLStatements(string(sqlContent))

	// Begin transaction
	tx := db.Begin()
	if tx.Error != nil {
		log.Fatal("Failed to begin transaction:", tx.Error)
	}

	for _, statement := range statements {
		statement = strings.TrimSpace(statement)
		if statement == "" || strings.HasPrefix(statement, "--") {
			continue
		}

		if err := tx.Exec(statement).Error; err != nil {
			tx.Rollback()
			log.Fatalf("Failed to execute migration statement: %v\nStatement: %s", err, statement)
		}
	}

	// Record this migration as completed (or update if force mode)
	if forceMode {
		if err := tx.Exec("INSERT INTO migrations (name, executed_at) VALUES (?, ?) ON CONFLICT (name) DO UPDATE SET executed_at = ?", "initial_migration", time.Now(), time.Now()).Error; err != nil {
			tx.Rollback()
			log.Fatal("Failed to record migration:", err)
		}
	} else {
		if err := tx.Exec("INSERT INTO migrations (name, executed_at) VALUES (?, ?)", "initial_migration", time.Now()).Error; err != nil {
			tx.Rollback()
			log.Fatal("Failed to record migration:", err)
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		log.Fatal("Failed to commit migration:", err)
	}

	if forceMode {
		log.Println("✅ Database force migration completed successfully!")
	} else {
		log.Println("✅ Database migration completed successfully!")
	}
}

// createMigrationsTable creates the migrations tracking table if it doesn't exist
func createMigrationsTable(db *gorm.DB) error {
	return db.Exec(`
		CREATE TABLE IF NOT EXISTS migrations (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) UNIQUE NOT NULL,
			executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`).Error
}

// hasRunMigration checks if a specific migration has been run
func hasRunMigration(db *gorm.DB, name string) bool {
	var count int64
	db.Raw("SELECT COUNT(*) FROM migrations WHERE name = ?", name).Scan(&count)
	return count > 0
}

// parseSQLStatements parses SQL content and splits it into proper statements
// This handles PostgreSQL functions with $func$ delimiters correctly
func parseSQLStatements(sqlContent string) []string {
	var statements []string
	var currentStatement strings.Builder
	var inFunction bool
	var functionDelimiter string

	lines := strings.Split(sqlContent, "\n")

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// Skip empty lines and comments
		if trimmedLine == "" || strings.HasPrefix(trimmedLine, "--") {
			continue
		}

		// Check for function start
		if strings.Contains(trimmedLine, "CREATE OR REPLACE FUNCTION") || strings.Contains(trimmedLine, "CREATE FUNCTION") {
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

		// If not in function and line ends with semicolon, it's a complete statement
		if !inFunction && strings.HasSuffix(trimmedLine, ";") {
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

// printUsage prints usage information
func printUsage() {
	log.Println("📋 Usage:")
	log.Println("  go run cmd/server/main.go                    - Start the server")
	log.Println("  go run cmd/server/main.go migration <cmd>    - Run migration commands")
	log.Println("  go run cmd/server/main.go migrate            - Run legacy database migration")
	log.Println("  go run cmd/server/main.go migrate force      - Force run legacy migration")
	log.Println("  go run cmd/server/main.go seed               - Run all seeders")
	log.Println("  go run cmd/server/main.go seed all           - Run all seeders")
	log.Println("  go run cmd/server/main.go seed list          - List available seeders")
	log.Println("  go run cmd/server/main.go seed <name>        - Run specific seeder")
	log.Println("  go run cmd/server/main.go seed force <name>  - Force run seeder (ignore conditions)")
	log.Println("")
	log.Println("🗄️  Migration Commands (New System):")
	log.Println("  migration create <name>     - Create a new migration file")
	log.Println("  migration migrate           - Run all pending migrations")
	log.Println("  migration rollback          - Rollback the last migration")
	log.Println("  migration status            - Show migration status")
	log.Println("  migration list              - List all migrations")
	log.Println("  migration help              - Show migration help")
	log.Println("")
	log.Println("🗄️  Legacy Migration:")
	log.Println("  - migrate                : Run SQL migration from migrations/migrate.sql")
	log.Println("  - migrate force          : Force run migration (be careful!)")
	log.Println("")
	log.Println("🌱 Available seeders:")
	log.Println("  - brandingsettings       : Creates default branding settings")
	log.Println("  - immigrationcomplex     : Creates default immigration complex data")
	log.Println("  - passportapisettings    : Creates default passport API settings")
	log.Println("  - shortprofile           : Creates default short profile data")
	log.Println("")
	log.Println("🔐 Authentication:")
	log.Println("  - This server uses external authentication only")
	log.Println("  - No internal user management or registration")
	log.Println("  - All protected endpoints require valid external token")
}
