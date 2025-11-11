package seeds

import (
	"log"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// ServiceHoursSeeder seeds default service hours
// Only inserts if rows for titles do not exist

type ServiceHoursSeeder struct {
	*BaseSeeder
}

func NewServiceHoursSeeder(db *gorm.DB) Seeder {
	return &ServiceHoursSeeder{
		BaseSeeder: NewBaseSeeder(db, "servicehours", "Creates default service hours rows"),
	}
}

func (s *ServiceHoursSeeder) CanRun() bool {
	var count int64
	s.DB.Model(&models.ServiceHours{}).Count(&count)
	// Can run if less than 3 records
	return count < 3
}

func (s *ServiceHoursSeeder) Seed() error {
	log.Println("🌱 Seeding service_hours...")
	defaults := []models.ServiceHours{
		{Title: "senin-kamis", Content: "08:00 - 16:00", IsActive: true},
		{Title: "jumat", Content: "08:00 - 11:30", IsActive: true},
		{Title: "sabtu", Content: "08:00 - 12:00", IsActive: false},
	}
	for _, row := range defaults {
		var existing models.ServiceHours
		if err := s.DB.Where("title = ?", row.Title).First(&existing).Error; err == nil {
			continue
		}
		if err := s.DB.Create(&row).Error; err != nil {
			return err
		}
	}
	log.Println("✅ service_hours seeded")
	return nil
}
