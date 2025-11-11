package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ BrandingSettings ------------------

// BrandingSettingsServiceInterface defines branding settings service methods
type BrandingSettingsServiceInterface interface {
	GetBrandingSettings() (*models.BrandingSettings, error)
	GetOrCreateBrandingSettings() (*models.BrandingSettings, error)
	UpdateBrandingSettings(settings *models.BrandingSettings) error
}

// BrandingSettingsService implements BrandingSettingsServiceInterface
type BrandingSettingsService struct {
	brandingRepo repository.BrandingSettingsRepositoryInterface
}

// NewBrandingSettingsService creates a new branding settings service
func NewBrandingSettingsService(brandingRepo repository.BrandingSettingsRepositoryInterface) BrandingSettingsServiceInterface {
	return &BrandingSettingsService{
		brandingRepo: brandingRepo,
	}
}

// GetBrandingSettings gets branding settings
func (s *BrandingSettingsService) GetBrandingSettings() (*models.BrandingSettings, error) {
	return s.brandingRepo.Get()
}

// GetOrCreateBrandingSettings gets existing branding settings or creates one
func (s *BrandingSettingsService) GetOrCreateBrandingSettings() (*models.BrandingSettings, error) {
	return s.brandingRepo.GetOrCreate()
}

// UpdateBrandingSettings updates branding settings
func (s *BrandingSettingsService) UpdateBrandingSettings(settings *models.BrandingSettings) error {
	return s.brandingRepo.Update(settings)
}
