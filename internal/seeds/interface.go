package seeds

import "gorm.io/gorm"

// Seeder interface defines the contract for all seeders
type Seeder interface {
	// Seed runs the seeder
	Seed() error
	// GetName returns the name of the seeder
	GetName() string
	// GetDescription returns the description of the seeder
	GetDescription() string
	// CanRun checks if the seeder can run (e.g., check if data already exists)
	CanRun() bool
}

// BaseSeeder provides common functionality for all seeders
type BaseSeeder struct {
	DB   *gorm.DB
	Name string
	Desc string
}

// GetName returns the seeder name
func (bs *BaseSeeder) GetName() string {
	return bs.Name
}

// GetDescription returns the seeder description
func (bs *BaseSeeder) GetDescription() string {
	return bs.Desc
}

// NewBaseSeeder creates a new base seeder
func NewBaseSeeder(db *gorm.DB, name, description string) *BaseSeeder {
	return &BaseSeeder{
		DB:   db,
		Name: name,
		Desc: description,
	}
}
