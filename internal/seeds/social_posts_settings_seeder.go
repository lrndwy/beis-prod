package seeds

import (
	"fmt"
	"log"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// SocialPostsSettingsSeeder handles seeding social posts settings data
type SocialPostsSettingsSeeder struct {
	db *gorm.DB
}

// NewSocialPostsSettingsSeeder creates a new social posts settings seeder
func NewSocialPostsSettingsSeeder(db *gorm.DB) *SocialPostsSettingsSeeder {
	return &SocialPostsSettingsSeeder{db: db}
}

// GetName returns the seeder name
func (s *SocialPostsSettingsSeeder) GetName() string {
	return "Social Posts Settings Seeder"
}

// GetDescription returns the seeder description
func (s *SocialPostsSettingsSeeder) GetDescription() string {
	return "Seeds social posts settings with default interval time of 6 hours"
}

// CanRun checks if the seeder can run
func (s *SocialPostsSettingsSeeder) CanRun() bool {
	var count int64
	s.db.Model(&models.SocialPostsSettings{}).Count(&count)
	return count == 0
}

// Seed runs the seeder
func (s *SocialPostsSettingsSeeder) Seed() error {
	log.Println("🌱 Seeding social posts settings...")

	settings := models.SocialPostsSettings{
		IntervalTime: 6, // Default 6 hours interval
	}

	if err := s.db.Create(&settings).Error; err != nil {
		return fmt.Errorf("failed to create social posts settings: %v", err)
	}

	log.Printf("✅ Created social posts settings with %d hours interval", settings.IntervalTime)
	log.Println("✅ Social posts settings seeded successfully!")
	return nil
}
