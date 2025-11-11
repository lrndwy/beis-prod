package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ SocialPostSettings ------------------

// SocialPostsSettingsServiceInterface defines social posts settings service methods
type SocialPostsSettingsServiceInterface interface {
	GetSocialPostsSettings() (*models.SocialPostsSettings, error)
	UpdateSocialPostsSettings(settings *models.SocialPostsSettings) error
}

// SocialPostsSettingsService implements SocialPostsSettingsServiceInterface
type SocialPostsSettingsService struct {
	socialPostsSettingsRepo repository.SocialPostsSettingsRepositoryInterface
}

// NewSocialPostsSettingsService creates a new social posts settings service
func NewSocialPostsSettingsService(socialPostsSettingsRepo repository.SocialPostsSettingsRepositoryInterface) SocialPostsSettingsServiceInterface {
	return &SocialPostsSettingsService{
		socialPostsSettingsRepo: socialPostsSettingsRepo,
	}
}

// GetSocialPostsSettings gets social posts settings
func (s *SocialPostsSettingsService) GetSocialPostsSettings() (*models.SocialPostsSettings, error) {
	return s.socialPostsSettingsRepo.Get()
}

// UpdateSocialPostsSettings updates social posts settings
func (s *SocialPostsSettingsService) UpdateSocialPostsSettings(settings *models.SocialPostsSettings) error {
	// Get existing settings first to ensure proper update
	existingSettings, err := s.socialPostsSettingsRepo.Get()
	if err != nil {
		// If no settings exist, create new one
		return s.socialPostsSettingsRepo.Update(settings)
	}

	// Copy values to existing settings to maintain ID
	existingSettings.IntervalTime = settings.IntervalTime

	return s.socialPostsSettingsRepo.Update(existingSettings)
}
