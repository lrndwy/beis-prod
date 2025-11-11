package seeds

import (
	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// VisionMissionSeeder handles vision mission seeding
type VisionMissionSeeder struct {
	db *gorm.DB
}

// NewVisionMissionSeeder creates a new vision mission seeder
func NewVisionMissionSeeder(db *gorm.DB) Seeder {
	return &VisionMissionSeeder{db: db}
}

// GetName returns the seeder name
func (s *VisionMissionSeeder) GetName() string {
	return "VisionMissionSeeder"
}

// GetDescription returns the seeder description
func (s *VisionMissionSeeder) GetDescription() string {
	return "Seeds default vision mission data"
}

// CanRun checks if the seeder can run
func (s *VisionMissionSeeder) CanRun() bool {
	var count int64
	s.db.Model(&models.VisionMission{}).Count(&count)
	return count == 0
}

// Seed runs the seeder
func (s *VisionMissionSeeder) Seed() error {
	visionMission := models.VisionMission{
		Vision:         "Menjadi lembaga imigrasi yang modern, profesional, dan terpercaya dalam memberikan pelayanan terbaik untuk kepentingan negara dan masyarakat",
		Mission:        "Menyelenggarakan fungsi keimigrasian yang profesional, transparan, dan akuntabel untuk mendukung pembangunan nasional dan perlindungan kedaulatan negara",
		Motto:          "Melayani dengan Hati, Melindungi dengan Tekad",
		ServicePromise: "<p>Kami berkomitmen memberikan pelayanan terbaik dengan:</p><ul><li>Standar pelayanan yang tinggi dan konsisten</li><li>Proses yang cepat, mudah, dan transparan</li><li>Kepuasan pelanggan sebagai prioritas utama</li><li>Inovasi berkelanjutan dalam sistem pelayanan</li></ul>",
	}

	return s.db.Create(&visionMission).Error
}
