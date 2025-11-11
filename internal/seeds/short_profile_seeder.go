package seeds

import (
	"fmt"
	"log"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// ShortProfileSeeder handles seeding short profile data
type ShortProfileSeeder struct {
	*BaseSeeder
}

// NewShortProfileSeeder creates a new short profile seeder
func NewShortProfileSeeder(db *gorm.DB) *ShortProfileSeeder {
	return &ShortProfileSeeder{
		BaseSeeder: NewBaseSeeder(
			db,
			"ShortProfileSeeder",
			"Creates default short profile data",
		),
	}
}

// CanRun checks if seeder can run
func (sps *ShortProfileSeeder) CanRun() bool {
	// Check if short profile data already exists
	var count int64
	err := sps.DB.Model(&models.ShortProfile{}).Count(&count).Error
	if err != nil {
		log.Printf("Error checking short profile data: %v", err)
		return false
	}

	// Return true if no data exists, false if data already exists
	return count == 0
}

// Seed runs the actual seeding logic
func (sps *ShortProfileSeeder) Seed() error {
	log.Printf("Running %s...", sps.GetName())

	// Create default short profile data
	shortProfileData := models.ShortProfile{
		Title: "Profil Singkat",
		Content: `<div class="short-profile">
	<h2>Profil Singkat</h2>
	<p>Selamat datang di website resmi Kantor Imigrasi. Kami berkomitmen untuk memberikan pelayanan terbaik dalam hal keimigrasian.</p>

	<h3>Visi</h3>
	<p>Menjadi institusi keimigrasian yang profesional, transparan, dan berorientasi pada pelayanan prima.</p>

	<h3>Misi</h3>
	<ul>
		<li>Menyelenggarakan pelayanan keimigrasian yang cepat, tepat, dan akurat</li>
		<li>Meningkatkan kualitas sumber daya manusia yang profesional</li>
		<li>Mengembangkan sistem teknologi informasi yang terintegrasi</li>
		<li>Membangun kemitraan yang harmonis dengan stakeholder</li>
	</ul>

	<h3>Layanan Kami</h3>
	<p>Kami menyediakan berbagai layanan keimigrasian termasuk:</p>
	<ul>
		<li>Pembuatan dan perpanjangan paspor</li>
		<li>Visa dan izin tinggal</li>
		<li>Layanan keimigrasian lainnya</li>
	</ul>

	<p>Untuk informasi lebih lanjut, silakan hubungi kami atau kunjungi kantor terdekat.</p>
</div>`,
	}

	// Check if data already exists
	var existing models.ShortProfile
	err := sps.DB.First(&existing).Error

	if err == gorm.ErrRecordNotFound {
		// Data doesn't exist, create new
		if err := sps.DB.Create(&shortProfileData).Error; err != nil {
			return fmt.Errorf("failed to create short profile data: %v", err)
		}
		log.Printf("✓ Created short profile data")
	} else if err != nil {
		return fmt.Errorf("error checking short profile data existence: %v", err)
	} else {
		log.Printf("- Short profile data already exists")
	}

	log.Printf("✓ %s completed successfully", sps.GetName())
	return nil
}
