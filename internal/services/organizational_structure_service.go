package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"time"
)

// ------------------ OrganizationalStructure ------------------

// OrganizationalStructureServiceInterface for list + update via form-data
type OrganizationalStructureServiceInterface interface {
	GetAll() ([]*models.OrganizationalStructure, error)
	Update(id uint, req *models.OrganizationalStructureUpdateRequest) (*models.OrganizationalStructure, error)
}

type OrganizationalStructureService struct {
	repo repository.OrganizationalStructureRepositoryInterface
}

func NewOrganizationalStructureService(repo repository.OrganizationalStructureRepositoryInterface) OrganizationalStructureServiceInterface {
	return &OrganizationalStructureService{repo: repo}
}

func (s *OrganizationalStructureService) GetAll() ([]*models.OrganizationalStructure, error) {
	return s.repo.GetAll()
}

func (s *OrganizationalStructureService) Update(id uint, req *models.OrganizationalStructureUpdateRequest) (*models.OrganizationalStructure, error) {
	// Get existing record first
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Create payload with only provided fields
	payload := &models.OrganizationalStructure{
		ID: existing.ID, // Keep the same ID
	}

	// Only update fields that are provided (non-empty)
	if req.Title != "" {
		payload.Title = req.Title
	} else {
		payload.Title = existing.Title
	}
	if req.Name != "" {
		payload.Name = req.Name
	} else {
		payload.Name = existing.Name
	}
	if req.Division != "" {
		payload.Division = req.Division
	} else {
		payload.Division = existing.Division
	}
	if req.Position != "" {
		payload.Position = req.Position
	} else {
		payload.Position = existing.Position
	}
	if req.NIP != "" {
		payload.NIP = req.NIP
	} else {
		payload.NIP = existing.NIP
	}
	if req.ImageURL != "" {
		payload.ImageURL = req.ImageURL
	} else {
		payload.ImageURL = existing.ImageURL
	}
	if req.Description != "" {
		payload.Description = &req.Description
	} else {
		payload.Description = existing.Description
	}

	// Handle boolean fields
	if req.IsActive != nil {
		payload.IsActive = *req.IsActive
	} else {
		payload.IsActive = existing.IsActive
	}
	if req.IsHeadDivision != nil {
		payload.IsHeadDivision = *req.IsHeadDivision
	} else {
		payload.IsHeadDivision = existing.IsHeadDivision
	}

	// Keep timestamps
	payload.CreatedAt = existing.CreatedAt
	payload.UpdatedAt = time.Now()

	return s.repo.Update(id, payload)
}
