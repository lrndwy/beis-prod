package seeds

import (
	"time"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// OrganizationalStructureSeeder seeds initial data per division
type OrganizationalStructureSeeder struct {
	*BaseSeeder
}

func NewOrganizationalStructureSeeder(db *gorm.DB) Seeder {
	return &OrganizationalStructureSeeder{NewBaseSeeder(db, "OrganizationalStructureSeeder", "Seed initial data for organizational_structure per division")}
}

func (s *OrganizationalStructureSeeder) Seed() error {
	rows := []models.OrganizationalStructure{
		// Kepala Kantor (1)
		{Title: "Drs.", Name: "Ahmad Fauzi", Division: "Kepala Kantor", Position: "Kepala Kantor Imigrasi Kelas I", NIP: "197508122005011001", ImageURL: "https://example.com/images/ahmad_fauzi.jpg", IsActive: true, IsHeadDivision: true, CreatedAt: time.Now(), UpdatedAt: time.Now()},

		// Tata Usaha (3)
		{Title: "S.E.", Name: "Dewi Sartika", Division: "Tata Usaha", Position: "Kasubag Tata Usaha", NIP: "198203252008022002", ImageURL: "https://example.com/images/dewi_sartika.jpg", IsActive: true, IsHeadDivision: true, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Title: "S.Sos.", Name: "Budi Hartono", Division: "Tata Usaha", Position: "Analis Kepegawaian", NIP: "198901102012031005", ImageURL: "https://example.com/images/budi_hartono.jpg", IsActive: true, IsHeadDivision: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Title: "A.Md.", Name: "Siti Aminah", Division: "Tata Usaha", Position: "Staf Tata Usaha", NIP: "199509172018012006", ImageURL: "https://example.com/images/siti_aminah.jpg", IsActive: true, IsHeadDivision: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},

		// TIK (3)
		{Title: "S.Kom.", Name: "Rizky Pratama", Division: "Teknologi Informasi dan Komunikasi", Position: "Kasubsi TIK", NIP: "199001232014041003", ImageURL: "https://example.com/images/rizky_pratama.jpg", IsActive: true, IsHeadDivision: true, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Title: "S.Kom.", Name: "Nadia Putri", Division: "Teknologi Informasi dan Komunikasi", Position: "Administrator Sistem", NIP: "199311112016072001", ImageURL: "https://example.com/images/nadia_putri.jpg", IsActive: true, IsHeadDivision: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Title: "A.Md.", Name: "Yoga Saputra", Division: "Teknologi Informasi dan Komunikasi", Position: "Teknisi Jaringan", NIP: "199507212017082004", ImageURL: "https://example.com/images/yoga_saputra.jpg", IsActive: true, IsHeadDivision: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},

		// Dokumen Perjalanan dan Izin Tinggal (3)
		{Title: "S.H.", Name: "Dian Wijaya", Division: "Dokumen Perjalanan dan Izin Tinggal", Position: "Kasubsi Dokumen Perjalanan", NIP: "198812052013032004", ImageURL: "https://example.com/images/dian_wijaya.jpg", IsActive: true, IsHeadDivision: true, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Title: "S.Sos.", Name: "Lina Marlina", Division: "Dokumen Perjalanan dan Izin Tinggal", Position: "Analis Keimigrasian", NIP: "199206252015052002", ImageURL: "https://example.com/images/lina_marlina.jpg", IsActive: true, IsHeadDivision: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Title: "A.Md.", Name: "Hendra Kurniawan", Division: "Dokumen Perjalanan dan Izin Tinggal", Position: "Staf Layanan", NIP: "199408162016062003", ImageURL: "https://example.com/images/hendra_kurniawan.jpg", IsActive: true, IsHeadDivision: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},

		// Intelijen dan Penindakan (3)
		{Title: "S.H.", Name: "Farhan Akbar", Division: "Intelijen dan Penindakan", Position: "Kasubsi Intelijen", NIP: "198911302013032003", ImageURL: "https://example.com/images/farhan_akbar.jpg", IsActive: true, IsHeadDivision: true, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Title: "S.Sos.", Name: "Mega Sari", Division: "Intelijen dan Penindakan", Position: "Analis Intelijen", NIP: "199210202016082002", ImageURL: "https://example.com/images/mega_sari.jpg", IsActive: true, IsHeadDivision: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Title: "A.Md.", Name: "Dimas Aditya", Division: "Intelijen dan Penindakan", Position: "Staf Penindakan", NIP: "199506112017082005", ImageURL: "https://example.com/images/dimas_aditya.jpg", IsActive: true, IsHeadDivision: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},

		// Tempat Pemeriksaan (5)
		{Title: "S.E.", Name: "Rama Pradana", Division: "Tempat Pemeriksaan", Position: "Kepala Regu Pemeriksaan", NIP: "198905142013032002", ImageURL: "https://example.com/images/rama_pradana.jpg", IsActive: true, IsHeadDivision: true, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Title: "A.Md.", Name: "Sari Wulandari", Division: "Tempat Pemeriksaan", Position: "Pemeriksa Dokumen", NIP: "199408032016062004", ImageURL: "https://example.com/images/sari_wulandari.jpg", IsActive: true, IsHeadDivision: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Title: "A.Md.", Name: "Agus Salim", Division: "Tempat Pemeriksaan", Position: "Pemeriksa Dokumen", NIP: "199312102016072003", ImageURL: "https://example.com/images/agus_salim.jpg", IsActive: true, IsHeadDivision: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Title: "A.Md.", Name: "Putri Ayu", Division: "Tempat Pemeriksaan", Position: "Pemeriksa Dokumen", NIP: "199602222018012007", ImageURL: "https://example.com/images/putri_ayu.jpg", IsActive: true, IsHeadDivision: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Title: "A.Md.", Name: "Bayu Ramadhan", Division: "Tempat Pemeriksaan", Position: "Pemeriksa Dokumen", NIP: "199511112017082006", ImageURL: "https://example.com/images/bayu_ramadhan.jpg", IsActive: true, IsHeadDivision: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	for _, row := range rows {
		var existing models.OrganizationalStructure
		// Check if same division & name exists to avoid duplication
		err := s.DB.Where("division = ? AND name = ?", row.Division, row.Name).First(&existing).Error
		if err == gorm.ErrRecordNotFound {
			if err := s.DB.Create(&row).Error; err != nil {
				return err
			}
		} else if err == nil {
			// Optional: update fields to ensure consistency
			existing.Title = row.Title
			existing.Position = row.Position
			existing.NIP = row.NIP
			existing.ImageURL = row.ImageURL
			existing.IsActive = row.IsActive
			existing.IsHeadDivision = row.IsHeadDivision
			existing.UpdatedAt = time.Now()
			if err := s.DB.Save(&existing).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	return nil
}

func (s *OrganizationalStructureSeeder) CanRun() bool {
	var count int64
	s.DB.Model(&models.OrganizationalStructure{}).Count(&count)
	return count == 0
}
