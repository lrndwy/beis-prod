package seeds

import (
	"log"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// MenuSeeder handles menu seeding
type MenuSeeder struct {
	db *gorm.DB
}

// NewMenuSeeder creates a new menu seeder
func NewMenuSeeder(db *gorm.DB) *MenuSeeder {
	return &MenuSeeder{db: db}
}

// GetName returns the seeder name
func (s *MenuSeeder) GetName() string {
	return "MenuSeeder"
}

// GetDescription returns the seeder description
func (s *MenuSeeder) GetDescription() string {
	return "Creates sample menu data for hierarchical menu management"
}

// CanRun checks if the seeder can run
func (s *MenuSeeder) CanRun() bool {
	var count int64
	s.db.Model(&models.Menu{}).Count(&count)
	return count == 0
}

// Seed runs the menu seeder
func (s *MenuSeeder) Seed() error {
	log.Println("🌱 Seeding menus...")

	// Check if menus already exist
	var count int64
	s.db.Model(&models.Menu{}).Count(&count)
	if count > 0 {
		log.Println("✅ Menus already seeded, skipping...")
		return nil
	}

	// Create sample menus
	menus := []models.Menu{
		{
			Title:    "Layanan Publik",
			Position: 1,
			IsActive: true,
		},
		{
			Title:    "Rang Berita",
			Position: 2,
			URL:      stringPtr("/berita"),
			IsActive: true,
		},
	}

	// Create parent menus first
	for i := range menus {
		if err := s.db.Create(&menus[i]).Error; err != nil {
			return err
		}
		log.Printf("✅ Created menu: %s", menus[i].Title)
	}

	// Create child menus for "Layanan Publik"
	layananPublikID := menus[0].ID
	childMenus := []models.Menu{
		{
			Title:    "Warga Negara Indonesia",
			ParentID: &layananPublikID,
			Position: 1,
			IsActive: true,
		},
		{
			Title:    "Warga Negara Asing",
			ParentID: &layananPublikID,
			Position: 2,
			IsActive: true,
		},
	}

	for i := range childMenus {
		if err := s.db.Create(&childMenus[i]).Error; err != nil {
			return err
		}
		log.Printf("✅ Created child menu: %s", childMenus[i].Title)
	}

	// Create grandchild menus for "Warga Negara Indonesia"
	wniID := childMenus[0].ID
	grandchildMenus := []models.Menu{
		{
			Title:    "Paspor Baru",
			ParentID: &wniID,
			Position: 1,
			URL:      stringPtr("/paspor-baru"),
			IsActive: true,
		},
		{
			Title:    "Pergantian Paspor",
			ParentID: &wniID,
			Position: 2,
			URL:      stringPtr("/pergantian-paspor"),
			IsActive: true,
		},
	}

	for i := range grandchildMenus {
		if err := s.db.Create(&grandchildMenus[i]).Error; err != nil {
			return err
		}
		log.Printf("✅ Created grandchild menu: %s", grandchildMenus[i].Title)
	}

	log.Println("✅ Menu seeding completed successfully!")
	return nil
}

// stringPtr returns a pointer to a string
func stringPtr(s string) *string {
	return &s
}
