package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"time"
)

// ------------------ IntegrationSystem ------------------

// IntegrationSystemServiceInterface defines methods for single data Integration System
type IntegrationSystemServiceInterface interface {
	Get() (*models.IntegrationSystem, error)
	Update(payload *models.IntegrationSystemUpdateRequest) (*models.IntegrationSystem, error)
}

type IntegrationSystemService struct {
	repo repository.IntegrationSystemRepositoryInterface
}

func NewIntegrationSystemService(repo repository.IntegrationSystemRepositoryInterface) IntegrationSystemServiceInterface {
	return &IntegrationSystemService{repo: repo}
}

func (s *IntegrationSystemService) Get() (*models.IntegrationSystem, error) {
	return s.repo.Get()
}

func (s *IntegrationSystemService) Update(payload *models.IntegrationSystemUpdateRequest) (*models.IntegrationSystem, error) {
	row, err := s.repo.Get()
	if err != nil {
		return nil, err
	}
	if payload.Title != "" {
		row.Title = payload.Title
	}
	if payload.Content != "" {
		row.Content = payload.Content
	}
	row.UpdatedAt = time.Now()
	if err := s.repo.Update(row); err != nil {
		return nil, err
	}
	return row, nil
}
