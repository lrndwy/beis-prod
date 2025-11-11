package seeds

import (
	"time"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// IntegrationSystemSeeder seeds the integration_system single row
type IntegrationSystemSeeder struct {
	*BaseSeeder
}

func NewIntegrationSystemSeeder(db *gorm.DB) Seeder {
	return &IntegrationSystemSeeder{NewBaseSeeder(db, "IntegrationSystemSeeder", "Seed single data for integration_system settings")}
}

func (s *IntegrationSystemSeeder) Seed() error {
	// Ensure single record exists with ID 1
	row := &models.IntegrationSystem{
		ID:        1,
		Title:     "sistem integrasi",
		Content:   "<p>Content HTML</p>",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	// Upsert logic
	var existing models.IntegrationSystem
	if err := s.DB.First(&existing).Error; err == nil {
		existing.Title = row.Title
		existing.Content = row.Content
		existing.UpdatedAt = time.Now()
		return s.DB.Save(&existing).Error
	}
	return s.DB.Create(row).Error
}

func (s *IntegrationSystemSeeder) CanRun() bool {
	var count int64
	s.DB.Model(&models.IntegrationSystem{}).Count(&count)
	return count == 0
}

func (s *IntegrationSystemSeeder) GetName() string        { return s.BaseSeeder.GetName() }
func (s *IntegrationSystemSeeder) GetDescription() string { return s.BaseSeeder.GetDescription() }
