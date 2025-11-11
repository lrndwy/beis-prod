package seeds

import (
	"log"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// PageSectionsSeeder is for seeding page sections
type PageSectionsSeeder struct {
	*BaseSeeder
}

// NewPageSectionsSeeder creates a new page sections seeder
func NewPageSectionsSeeder(db *gorm.DB) *PageSectionsSeeder {
	return &PageSectionsSeeder{
		BaseSeeder: NewBaseSeeder(
			db,
			"PageSectionsSeeder",
			"Creates default page sections with predefined order",
		),
	}
}

// CanRun checks if seeder can run
func (ps *PageSectionsSeeder) CanRun() bool {
	var count int64
	err := ps.DB.Model(&models.PageSection{}).Count(&count).Error
	if err != nil {
		log.Printf("Error checking page sections data: %v", err)
		return false
	}

	// Run if no page sections exist
	return count == 0
}

// Seed runs the actual seeding logic
func (ps *PageSectionsSeeder) Seed() error {
	log.Printf("Running %s...", ps.GetName())

	// Default page sections as requested by user
	pageSections := []models.PageSection{
		{
			Name:       "Hero Section",
			Key:        "hero_section",
			OrderIndex: 0,
			IsActive:   true,
		},
		{
			Name:       "Cek Status Permohonan Layanan Keimigrasian Section",
			Key:        "check_status_section",
			OrderIndex: 1,
			IsActive:   true,
		},
		{
			Name:       "Ruang Berita Section",
			Key:        "news_section",
			OrderIndex: 3,
			IsActive:   true,
		},
		{
			Name:       "Aplikasi Pelayanan Section",
			Key:        "services_section",
			OrderIndex: 4,
			IsActive:   true,
		},
		{
			Name:       "Media Sosial Section",
			Key:        "social_media_section",
			OrderIndex: 5,
			IsActive:   true,
		},
		{
			Name:       "Video Section",
			Key:        "video_section",
			OrderIndex: 6,
			IsActive:   true,
		},
	}

	// Create page sections
	for _, section := range pageSections {
		if err := ps.DB.Create(&section).Error; err != nil {
			log.Printf("✗ Failed to create page section '%s': %v", section.Name, err)
			return err
		}
		log.Printf("✓ Created page section: %s (order: %d)", section.Name, section.OrderIndex)
	}

	log.Printf("✓ %s completed successfully", ps.GetName())
	return nil
}
