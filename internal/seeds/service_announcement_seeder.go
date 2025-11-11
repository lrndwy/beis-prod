package seeds

import (
	"log"
	"time"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// ServiceAnnouncementSeeder is for seeding service announcement
type ServiceAnnouncementSeeder struct {
	*BaseSeeder
}

// NewServiceAnnouncementSeeder creates a new service announcement seeder
func NewServiceAnnouncementSeeder(db *gorm.DB) *ServiceAnnouncementSeeder {
	return &ServiceAnnouncementSeeder{
		BaseSeeder: NewBaseSeeder(
			db,
			"ServiceAnnouncementSeeder",
			"Creates default service announcement",
		),
	}
}

// CanRun checks if seeder can run
func (sas *ServiceAnnouncementSeeder) CanRun() bool {
	var count int64
	err := sas.DB.Model(&models.ServiceAnnouncement{}).Count(&count).Error
	if err != nil {
		log.Printf("Error checking service announcement data: %v", err)
		return false
	}

	// Run if no service announcement exists
	return count == 0
}

// Seed runs the actual seeding logic
func (sas *ServiceAnnouncementSeeder) Seed() error {
	log.Printf("Running %s...", sas.GetName())

	// Default service announcement
	defaultAnnouncement := models.ServiceAnnouncement{
		Content: `<h3>Informasi Layanan Imigrasi</h3>
<p>Selamat datang di layanan Direktorat Jenderal Imigrasi. Kami berkomitmen untuk memberikan pelayanan terbaik kepada masyarakat dalam bidang keimigrasian.</p>
<h4>Layanan Tersedia:</h4>
<ul>
<li>Penerbitan Paspor Biasa dan Paspor Dinamis</li>
<li>Visa Kunjungan dan Visa Tinggal Terbatas</li>
<li>Izin Tinggal Terbatas (ITAS) dan Izin Tinggal Tetap (ITAP)</li>
<li>Layanan Keimigrasian lainnya sesuai peraturan perundang-undangan</p>
</ul>
<p>Untuk informasi lebih lanjut, silakan hubungi kantor imigrasi terdekat atau call center kami.</p>`,
		PdfFile:   "",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Create default service announcement
	if err := sas.DB.Create(&defaultAnnouncement).Error; err != nil {
		return err
	}

	log.Printf("✓ Created default service announcement")
	log.Printf("✓ %s completed successfully", sas.GetName())
	return nil
}
