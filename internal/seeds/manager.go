package seeds

import (
	"fmt"
	"log"
	"strings"

	"gorm.io/gorm"
)

// SeedManager manages all seeders
type SeedManager struct {
	db      *gorm.DB
	seeders map[string]Seeder
}

// NewSeedManager creates a new seed manager
func NewSeedManager(db *gorm.DB) *SeedManager {
	sm := &SeedManager{
		db:      db,
		seeders: make(map[string]Seeder),
	}

	// Register all seeders
	sm.RegisterSeeder(NewBrandingSettingsSeeder(db))
	sm.RegisterSeeder(NewPassportAPISettingsSeeder(db))
	sm.RegisterSeeder(NewPageSectionsSeeder(db))
	sm.RegisterSeeder(NewSocialAccountsSeeder(db))
	sm.RegisterSeeder(NewSocialPostsSeeder(db))
	sm.RegisterSeeder(NewSocialPostsSettingsSeeder(db))
	sm.RegisterSeeder(NewServiceHoursSeeder(db))
	sm.RegisterSeeder(NewServiceAnnouncementSeeder(db))
	sm.RegisterSeeder(NewImmigrationComplexSeeder(db))
	sm.RegisterSeeder(NewShortProfileSeeder(db))
	sm.RegisterSeeder(NewVisionMissionSeeder(db))
	sm.RegisterSeeder(NewWorkingAreaSeeder(db))
	sm.RegisterSeeder(NewMenuSeeder(db))
	// Single data Integration System
	sm.RegisterSeeder(NewIntegrationSystemSeeder(db))
	// Single data Organizational Structure Image
	sm.RegisterSeeder(NewOrganizationalStructureImageSeeder(db))

	// Organizational Structure multi data per divisi
	sm.RegisterSeeder(NewOrganizationalStructureSeeder(db))

	return sm
}

// RegisterSeeder registers a new seeder
func (sm *SeedManager) RegisterSeeder(seeder Seeder) {
	sm.seeders[strings.ToLower(seeder.GetName())] = seeder
}

// RunAll runs all registered seeders
func (sm *SeedManager) RunAll() error {
	log.Println("🌱 Starting database seeding...")

	for name, seeder := range sm.seeders {
		if !seeder.CanRun() {
			log.Printf("⚠️  Skipping %s - data already exists", seeder.GetName())
			continue
		}

		if err := seeder.Seed(); err != nil {
			return fmt.Errorf("failed to run seeder %s: %v", name, err)
		}
	}

	log.Println("✅ Database seeding completed successfully!")
	return nil
}

// RunSpecific runs a specific seeder by name
func (sm *SeedManager) RunSpecific(name string) error {
	seederName := strings.ToLower(name)

	// Try with and without "seeder" suffix
	var seeder Seeder
	var exists bool

	if seeder, exists = sm.seeders[seederName]; !exists {
		// Try with "seeder" suffix
		if seeder, exists = sm.seeders[seederName+"seeder"]; !exists {
			return fmt.Errorf("seeder '%s' not found", name)
		}
	}

	log.Printf("🌱 Running seeder: %s", seeder.GetName())

	if !seeder.CanRun() {
		log.Printf("⚠️  Skipping %s - data already exists", seeder.GetName())
		return nil
	}

	if err := seeder.Seed(); err != nil {
		return fmt.Errorf("failed to run seeder %s: %v", name, err)
	}

	log.Printf("✅ Seeder %s completed successfully!", seeder.GetName())
	return nil
}

// ListSeeders lists all registered seeders
func (sm *SeedManager) ListSeeders() {
	log.Println("📋 Available Seeders:")

	for _, seeder := range sm.seeders {
		status := "✅ Ready"
		if !seeder.CanRun() {
			status = "⚠️ Data already exists"
		}

		log.Printf("• %s", seeder.GetName())
		log.Printf("  Description: %s", seeder.GetDescription())
		log.Printf("  Status: %s", status)
		log.Println()
	}
}

// ForceSeed runs a seeder even if CanRun returns false
func (sm *SeedManager) ForceSeed(name string) error {
	seederName := strings.ToLower(name)

	var seeder Seeder
	var exists bool

	if seeder, exists = sm.seeders[seederName]; !exists {
		if seeder, exists = sm.seeders[seederName+"seeder"]; !exists {
			return fmt.Errorf("seeder '%s' not found", name)
		}
	}

	log.Printf("🌱 Force running seeder: %s", seeder.GetName())

	if err := seeder.Seed(); err != nil {
		return fmt.Errorf("failed to force run seeder %s: %v", name, err)
	}

	log.Printf("✅ Seeder %s force completed successfully!", seeder.GetName())
	return nil
}
