package seeds

import (
	"log"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// WorkingAreaSeeder handles working area seeding
type WorkingAreaSeeder struct {
	*BaseSeeder
}

// NewWorkingAreaSeeder creates a new working area seeder
func NewWorkingAreaSeeder(db *gorm.DB) Seeder {
	return &WorkingAreaSeeder{
		BaseSeeder: NewBaseSeeder(db, "Working Area", "Creates default working area data"),
	}
}

// Seed runs the seeder
func (s *WorkingAreaSeeder) Seed() error {
	// Check if working area already exists
	var count int64
	if err := s.DB.Model(&models.WorkingArea{}).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		log.Printf("✅ Working area data already exists, skipping...")
		return nil
	}

	// Create default working area data
	workingArea := models.WorkingArea{
		FirstContent:  "Ini konten pertama",
		SecondContent: "Ini konten kedua",
		ThirdContent:  "Ini konten ketiga",
		FourthContent: "Ini konten keempat",
		FifthContent:  "Ini konten kelima",
		ImageContent:  "image.jpg",
	}

	if err := s.DB.Create(&workingArea).Error; err != nil {
		return err
	}

	log.Printf("✅ Working area data created successfully")
	return nil
}

// CanRun checks if the seeder can run
func (s *WorkingAreaSeeder) CanRun() bool {
	var count int64
	if err := s.DB.Model(&models.WorkingArea{}).Count(&count).Error; err != nil {
		return false
	}
	return count == 0
}
