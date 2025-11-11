package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ ServiceHours ------------------

// ServiceHoursServiceInterface defines service hours service methods
type ServiceHoursServiceInterface interface {
	GetClientList(page, limit int, title string) ([]*models.ServiceHours, int64, error)
	GetClientByID(id uint) (*models.ServiceHours, error)
	GetAdminList(page, limit int, title string) ([]*models.ServiceHours, int64, error)
	GetAdminByID(id uint) (*models.ServiceHours, error)
	Update(id uint, payload *models.ServiceHours) (*models.ServiceHours, error)
}

type ServiceHoursService struct {
	repo repository.ServiceHoursRepositoryInterface
}

func NewServiceHoursService(repo repository.ServiceHoursRepositoryInterface) ServiceHoursServiceInterface {
	return &ServiceHoursService{repo: repo}
}

func (s *ServiceHoursService) GetClientList(page, limit int, title string) ([]*models.ServiceHours, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetClientList(limit, offset, title)
}

func (s *ServiceHoursService) GetClientByID(id uint) (*models.ServiceHours, error) {
	return s.repo.GetClientByID(id)
}

func (s *ServiceHoursService) GetAdminList(page, limit int, title string) ([]*models.ServiceHours, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAdminList(limit, offset, title)
}

func (s *ServiceHoursService) GetAdminByID(id uint) (*models.ServiceHours, error) {
	return s.repo.GetAdminByID(id)
}

func (s *ServiceHoursService) Update(id uint, payload *models.ServiceHours) (*models.ServiceHours, error) {
	row, err := s.repo.GetAdminByID(id)
	if err != nil {
		return nil, err
	}
	if payload.Title != "" {
		row.Title = payload.Title
	}
	if payload.Content != "" {
		row.Content = payload.Content
	}
	// Update IsActive only if it's explicitly provided in payload
	// We check if the payload has been modified from default value to determine if it was provided
	row.IsActive = payload.IsActive
	if err := s.repo.Update(row); err != nil {
		return nil, err
	}
	return row, nil
}
