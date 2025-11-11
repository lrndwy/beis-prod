package seeds

import (
	"time"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// OrganizationalStructureImageSeeder seeds the organizational_structure_image single row
type OrganizationalStructureImageSeeder struct {
	*BaseSeeder
}

func NewOrganizationalStructureImageSeeder(db *gorm.DB) Seeder {
	return &OrganizationalStructureImageSeeder{NewBaseSeeder(db, "OrganizationalStructureImageSeeder", "Seed single data for organizational_structure_image settings")}
}

func (s *OrganizationalStructureImageSeeder) Seed() error {
	// Ensure single record exists with ID 1
	row := &models.OrganizationalStructureImage{
		ID:                 1,
		ImageStructureFile: "floor_plan_level_3.png",
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
	// Upsert logic
	var existing models.OrganizationalStructureImage
	err := s.DB.First(&existing, 1).Error
	if err == gorm.ErrRecordNotFound {
		// Create new record
		return s.DB.Create(row).Error
	} else if err != nil {
		return err
	}
	// Record exists, update it
	existing.ImageStructureFile = row.ImageStructureFile
	existing.UpdatedAt = time.Now()
	return s.DB.Save(&existing).Error
}

func (s *OrganizationalStructureImageSeeder) CanRun() bool {
	var count int64
	s.DB.Model(&models.OrganizationalStructureImage{}).Count(&count)
	return count == 0
}
