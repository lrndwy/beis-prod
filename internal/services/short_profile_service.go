package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"time"
)

// ------------------ ShortProfile ------------------

// ShortProfileServiceInterface defines short profile service methods
type ShortProfileServiceInterface interface {
	GetShortProfile() (*models.ShortProfile, error)
	UpdateShortProfile(title, content string) (*models.ShortProfile, error)
}

// ShortProfileService implements ShortProfileServiceInterface
type ShortProfileService struct {
	repo repository.ShortProfileRepositoryInterface
}

// NewShortProfileService creates a new short profile service
func NewShortProfileService(repo repository.ShortProfileRepositoryInterface) ShortProfileServiceInterface {
	return &ShortProfileService{repo: repo}
}

// GetShortProfile gets short profile
func (s *ShortProfileService) GetShortProfile() (*models.ShortProfile, error) {
	return s.repo.Get()
}

// UpdateShortProfile updates short profile title and content
func (s *ShortProfileService) UpdateShortProfile(title, content string) (*models.ShortProfile, error) {
	// Get existing profile
	profile, err := s.repo.Get()
	if err != nil {
		return nil, err
	}

	// Update title and content
	profile.Title = title
	profile.Content = content
	profile.UpdatedAt = time.Now()

	// Save changes
	if err := s.repo.Update(profile); err != nil {
		return nil, err
	}

	return profile, nil
}
