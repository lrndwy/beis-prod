package seeds

import (
	"fmt"
	"log"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// SocialAccountsSeeder handles seeding social accounts data
type SocialAccountsSeeder struct {
	db *gorm.DB
}

// NewSocialAccountsSeeder creates a new social accounts seeder
func NewSocialAccountsSeeder(db *gorm.DB) *SocialAccountsSeeder {
	return &SocialAccountsSeeder{db: db}
}

// GetName returns the seeder name
func (s *SocialAccountsSeeder) GetName() string {
	return "Social Accounts Seeder"
}

// GetDescription returns the seeder description
func (s *SocialAccountsSeeder) GetDescription() string {
	return "Seeds social media accounts data for Imigrasi Soekarno-Hatta"
}

// CanRun checks if the seeder can run
func (s *SocialAccountsSeeder) CanRun() bool {
	var count int64
	s.db.Model(&models.SocialAccount{}).Count(&count)
	return count == 0
}

// Seed runs the seeder
func (s *SocialAccountsSeeder) Seed() error {
	log.Println("🌱 Seeding social accounts...")

	socialAccounts := []models.SocialAccount{
		{
			Provider:    "twitter",
			Username:    "imigrasi_soetta",
			DisplayName: "Imigrasi Soekarno-Hatta",
			IsActive:    true,
		},
		{
			Provider:    "facebook",
			Username:    "imigrasi.soekarnohatta",
			DisplayName: "Imigrasi Soekarno-Hatta",
			IsActive:    true,
		},
		{
			Provider:    "instagram",
			Username:    "imigrasi.soekarnohatta",
			DisplayName: "Imigrasi Soekarno-Hatta",
			IsActive:    true,
		},
		{
			Provider:    "tiktok",
			Username:    "imigrasi.soekarnohatta",
			DisplayName: "Imigrasi Soekarno-Hatta",
			IsActive:    true,
		},
	}

	for _, account := range socialAccounts {
		if err := s.db.Create(&account).Error; err != nil {
			return fmt.Errorf("failed to create social account %s: %v", account.Provider, err)
		}
		log.Printf("✅ Created social account: %s (%s)", account.DisplayName, account.Provider)
	}

	log.Println("✅ Social accounts seeded successfully!")
	return nil
}
