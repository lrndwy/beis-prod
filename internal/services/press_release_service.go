package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ PressRelease ------------------

// PressReleaseServiceInterface defines press release service methods
type PressReleaseServiceInterface interface {
	CreatePressRelease(pressRelease *models.PressRelease) error
	GetPressReleaseByID(id uint) (*models.PressRelease, error)
	GetAllPressReleases(page, limit int, title string) ([]*models.PressRelease, int64, error)
	GetPressReleases(page, limit int, title string) ([]*models.PressRelease, int64, error)
	GetPressReleasesByCategory(categorySlug string, page, limit int, title string) ([]*models.PressRelease, int64, error)
	UpdatePressRelease(pressRelease *models.PressRelease) error
	DeletePressRelease(id uint) error
}

// PressReleaseService implements PressReleaseServiceInterface
type PressReleaseService struct {
	pressReleaseRepo repository.PressReleaseRepositoryInterface
}

// NewPressReleaseService creates a new press release service
func NewPressReleaseService(pressReleaseRepo repository.PressReleaseRepositoryInterface) PressReleaseServiceInterface {
	return &PressReleaseService{
		pressReleaseRepo: pressReleaseRepo,
	}
}

// CreatePressRelease creates a new press release
func (s *PressReleaseService) CreatePressRelease(pressRelease *models.PressRelease) error {
	return s.pressReleaseRepo.Create(pressRelease)
}

// GetPressReleaseByID gets press release by ID
func (s *PressReleaseService) GetPressReleaseByID(id uint) (*models.PressRelease, error) {
	return s.pressReleaseRepo.GetByID(id)
}

// GetAllPressReleases gets all press releases with pagination
func (s *PressReleaseService) GetAllPressReleases(page, limit int, title string) ([]*models.PressRelease, int64, error) {
	offset := (page - 1) * limit
	return s.pressReleaseRepo.GetAll(limit, offset, title)
}

// GetPressReleases gets active press releases with pagination
func (s *PressReleaseService) GetPressReleases(page, limit int, title string) ([]*models.PressRelease, int64, error) {
	offset := (page - 1) * limit
	return s.pressReleaseRepo.GetActive(limit, offset, title)
}

// GetPressReleasesByCategory gets active press releases by category with pagination
func (s *PressReleaseService) GetPressReleasesByCategory(categorySlug string, page, limit int, title string) ([]*models.PressRelease, int64, error) {
	offset := (page - 1) * limit
	return s.pressReleaseRepo.GetActiveByCategory(categorySlug, limit, offset, title)
}

// UpdatePressRelease updates press release
func (s *PressReleaseService) UpdatePressRelease(pressRelease *models.PressRelease) error {
	return s.pressReleaseRepo.Update(pressRelease)
}

// DeletePressRelease deletes press release
func (s *PressReleaseService) DeletePressRelease(id uint) error {
	return s.pressReleaseRepo.Delete(id)
}

// PageSectionServiceInterface defines page section service methods
type PageSectionServiceInterface interface {
	GetAllPageSections() ([]*models.PageSection, error)
	GetPageSections() ([]*models.PageSection, error)
	GetPageSectionByID(id uint) (*models.PageSection, error)
	UpdatePageSection(section *models.PageSection) error
}
