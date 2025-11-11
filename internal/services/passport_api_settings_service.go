package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ PassportAPISettings ------------------

// PassportAPISettingsServiceInterface defines passport API settings service methods
type PassportAPISettingsServiceInterface interface {
	GetPassportAPISettings() (*models.PassportAPISettings, error)
	UpdatePassportAPISettings(settings *models.PassportAPISettings) error
}

// PassportAPISettingsService implements PassportAPISettingsServiceInterface
type PassportAPISettingsService struct {
	passportAPIRepo repository.PassportAPISettingsRepositoryInterface
}

// NewPassportAPISettingsService creates a new passport API settings service
func NewPassportAPISettingsService(passportAPIRepo repository.PassportAPISettingsRepositoryInterface) PassportAPISettingsServiceInterface {
	return &PassportAPISettingsService{
		passportAPIRepo: passportAPIRepo,
	}
}

// GetPassportAPISettings gets passport API settings
func (s *PassportAPISettingsService) GetPassportAPISettings() (*models.PassportAPISettings, error) {
	return s.passportAPIRepo.Get()
}

// UpdatePassportAPISettings updates passport API settings
func (s *PassportAPISettingsService) UpdatePassportAPISettings(settings *models.PassportAPISettings) error {
	return s.passportAPIRepo.Update(settings)
}
