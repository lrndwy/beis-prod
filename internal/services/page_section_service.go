package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ PageSection ------------------

// PageSectionService implements PageSectionServiceInterface
type PageSectionService struct {
	pageSectionRepo repository.PageSectionRepositoryInterface
}

// NewPageSectionService creates a new page section service
func NewPageSectionService(pageSectionRepo repository.PageSectionRepositoryInterface) PageSectionServiceInterface {
	return &PageSectionService{
		pageSectionRepo: pageSectionRepo,
	}
}

// GetAllPageSections gets all page sections
func (s *PageSectionService) GetAllPageSections() ([]*models.PageSection, error) {
	return s.pageSectionRepo.GetAll()
}

// GetPageSections gets all page sections (alias for GetAllPageSections)
func (s *PageSectionService) GetPageSections() ([]*models.PageSection, error) {
	return s.pageSectionRepo.GetAll()
}

// GetPageSectionByID gets page section by ID
func (s *PageSectionService) GetPageSectionByID(id uint) (*models.PageSection, error) {
	return s.pageSectionRepo.GetByID(id)
}

// UpdatePageSection updates page section
func (s *PageSectionService) UpdatePageSection(section *models.PageSection) error {
	return s.pageSectionRepo.Update(section)
}
