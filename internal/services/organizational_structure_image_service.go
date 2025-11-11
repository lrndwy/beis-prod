package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ OrganizationalStructureImage ------------------

// OrganizationalStructureImageServiceInterface defines methods for single data Organizational Structure Image
type OrganizationalStructureImageServiceInterface interface {
	Get() (*models.OrganizationalStructureImage, error)
	Update(payload *models.OrganizationalStructureImageUpdateRequest) (*models.OrganizationalStructureImage, error)
}

type OrganizationalStructureImageService struct {
	repo repository.OrganizationalStructureImageRepositoryInterface
}

func NewOrganizationalStructureImageService(repo repository.OrganizationalStructureImageRepositoryInterface) OrganizationalStructureImageServiceInterface {
	return &OrganizationalStructureImageService{repo: repo}
}

func (s *OrganizationalStructureImageService) Get() (*models.OrganizationalStructureImage, error) {
	return s.repo.Get()
}

func (s *OrganizationalStructureImageService) Update(payload *models.OrganizationalStructureImageUpdateRequest) (*models.OrganizationalStructureImage, error) {
	// Get existing record
	existing, err := s.repo.Get()
	if err != nil {
		return nil, err
	}

	// Update fields
	existing.ImageStructureFile = payload.ImageStructureFile

	// Save changes
	err = s.repo.Update(existing)
	if err != nil {
		return nil, err
	}

	return existing, nil
}
