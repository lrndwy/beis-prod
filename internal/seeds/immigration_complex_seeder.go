package seeds

import (
	"log"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// ImmigrationComplexSeeder is for seeding immigration complex data
type ImmigrationComplexSeeder struct {
	*BaseSeeder
}

// NewImmigrationComplexSeeder creates a new immigration complex seeder
func NewImmigrationComplexSeeder(db *gorm.DB) *ImmigrationComplexSeeder {
	return &ImmigrationComplexSeeder{
		BaseSeeder: NewBaseSeeder(
			db,
			"ImmigrationComplexSeeder",
			"Creates default immigration complex data",
		),
	}
}

// CanRun checks if seeder can run
func (ics *ImmigrationComplexSeeder) CanRun() bool {
	var count int64
	err := ics.DB.Model(&models.ImmigrationComplex{}).Count(&count).Error
	if err != nil {
		log.Printf("Error checking immigration complex data: %v", err)
		return false
	}

	// Run if no immigration complex data exist
	return count == 0
}

// Seed runs actual seeding logic
func (ics *ImmigrationComplexSeeder) Seed() error {
	log.Printf("Running %s...", ics.GetName())

	// Default immigration complex data
	defaultComplex := models.ImmigrationComplex{
		Filled: 0,
		Empty:  0,
	}

	// Create default complex data
	if err := ics.DB.Create(&defaultComplex).Error; err != nil {
		return err
	}

	log.Printf("✓ Created default immigration complex data")
	log.Printf("✓ %s completed successfully", ics.GetName())
	return nil
}
