package seeds

import (
	"log"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// BrandingSettingsSeeder is for seeding branding settings
type BrandingSettingsSeeder struct {
	*BaseSeeder
}

// NewBrandingSettingsSeeder creates a new branding settings seeder
func NewBrandingSettingsSeeder(db *gorm.DB) *BrandingSettingsSeeder {
	return &BrandingSettingsSeeder{
		BaseSeeder: NewBaseSeeder(
			db,
			"BrandingSettingsSeeder",
			"Creates default branding settings",
		),
	}
}

// CanRun checks if seeder can run
func (bs *BrandingSettingsSeeder) CanRun() bool {
	var count int64
	err := bs.DB.Model(&models.BrandingSettings{}).Count(&count).Error
	if err != nil {
		log.Printf("Error checking branding settings data: %v", err)
		return false
	}

	// Run if no branding settings exist
	return count == 0
}

// Seed runs the actual seeding logic
func (bs *BrandingSettingsSeeder) Seed() error {
	log.Printf("Running %s...", bs.GetName())

	// Default branding settings
	defaultSettings := models.BrandingSettings{
		LogoFile1:    "/static/default_logo1.png",
		LogoFile2:    "/static/default_logo2.png",
		HeaderColor:  "#336699",
		FooterColor1: "#222222",
		FooterColor2: "#444444",
	}

	// Create default settings
	if err := bs.DB.Create(&defaultSettings).Error; err != nil {
		return err
	}

	log.Printf("✓ Created default branding settings")
	log.Printf("✓ %s completed successfully", bs.GetName())
	return nil
}
