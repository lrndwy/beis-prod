package seeds

import (
	"log"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// PassportAPISettingsSeeder is for seeding passport API settings
type PassportAPISettingsSeeder struct {
	*BaseSeeder
}

// NewPassportAPISettingsSeeder creates a new passport API settings seeder
func NewPassportAPISettingsSeeder(db *gorm.DB) *PassportAPISettingsSeeder {
	return &PassportAPISettingsSeeder{
		BaseSeeder: NewBaseSeeder(
			db,
			"PassportAPISettingsSeeder",
			"Creates default passport API settings",
		),
	}
}

// CanRun checks if seeder can run
func (ps *PassportAPISettingsSeeder) CanRun() bool {
	var count int64
	err := ps.DB.Model(&models.PassportAPISettings{}).Count(&count).Error
	if err != nil {
		log.Printf("Error checking passport API settings data: %v", err)
		return false
	}

	// Run if no passport API settings exist
	return count == 0
}

// Seed runs the actual seeding logic
func (ps *PassportAPISettingsSeeder) Seed() error {
	log.Printf("Running %s...", ps.GetName())

	// Default passport API settings
	defaultSettings := models.PassportAPISettings{
		URL:      "https://api.example.com/passport-check",
		IsActive: true,
	}

	// Create default settings
	if err := ps.DB.Create(&defaultSettings).Error; err != nil {
		return err
	}

	log.Printf("✓ Created default passport API settings")
	log.Printf("✓ %s completed successfully", ps.GetName())
	return nil
}
