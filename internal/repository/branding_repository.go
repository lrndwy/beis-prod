package repository

import (
	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// BrandingSettingsRepositoryInterface defines branding settings repository methods
type BrandingSettingsRepositoryInterface interface {
	Get() (*models.BrandingSettings, error)
	GetOrCreate() (*models.BrandingSettings, error)
	Update(settings *models.BrandingSettings) error
}

// BrandingSettingsRepository implements BrandingSettingsRepositoryInterface
type BrandingSettingsRepository struct {
	db *gorm.DB
}

// NewBrandingSettingsRepository creates a new branding settings repository
func NewBrandingSettingsRepository(db *gorm.DB) BrandingSettingsRepositoryInterface {
	return &BrandingSettingsRepository{db: db}
}

// Get gets branding settings
func (r *BrandingSettingsRepository) Get() (*models.BrandingSettings, error) {
	var settings models.BrandingSettings
	err := r.db.First(&settings).Error
	if err != nil {
		return nil, err
	}
	return &settings, nil
}

// GetOrCreate gets existing branding settings or creates one with ID 1
func (r *BrandingSettingsRepository) GetOrCreate() (*models.BrandingSettings, error) {
	var settings models.BrandingSettings
	err := r.db.First(&settings).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Create default settings with ID 1
			settings = models.BrandingSettings{
				ID:           1,
				LogoFile1:    "",
				LogoFile2:    "",
				HeaderColor:  "#000000",
				FooterColor1: "#000000",
				FooterColor2: "#000000",
			}
			if createErr := r.db.Create(&settings).Error; createErr != nil {
				return nil, createErr
			}
		} else {
			return nil, err
		}
	}
	return &settings, nil
}

// Update updates branding settings
func (r *BrandingSettingsRepository) Update(settings *models.BrandingSettings) error {
	return r.db.Save(settings).Error
}

// PassportAPISettingsRepositoryInterface defines passport API settings repository methods
type PassportAPISettingsRepositoryInterface interface {
	Get() (*models.PassportAPISettings, error)
	Update(settings *models.PassportAPISettings) error
}

// PassportAPISettingsRepository implements PassportAPISettingsRepositoryInterface
type PassportAPISettingsRepository struct {
	db *gorm.DB
}

// NewPassportAPISettingsRepository creates a new passport API settings repository
func NewPassportAPISettingsRepository(db *gorm.DB) PassportAPISettingsRepositoryInterface {
	return &PassportAPISettingsRepository{db: db}
}

// Get gets passport API settings
func (r *PassportAPISettingsRepository) Get() (*models.PassportAPISettings, error) {
	var settings models.PassportAPISettings
	err := r.db.First(&settings).Error
	if err != nil {
		return nil, err
	}
	return &settings, nil
}

// Update updates passport API settings
func (r *PassportAPISettingsRepository) Update(settings *models.PassportAPISettings) error {
	return r.db.Save(settings).Error
}
