package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ ServiceApplication ------------------

// ServiceApplicationServiceInterface defines service application service methods
type ServiceApplicationServiceInterface interface {
	CreateService(service *models.ServiceApplication) error
	GetServiceByID(id uint) (*models.ServiceApplication, error)
	GetAllServices(page, limit int, title string) ([]*models.ServiceApplication, int64, error)
	GetActiveServices(page, limit int) ([]*models.ServiceApplication, int64, error)
	UpdateService(service *models.ServiceApplication) error
	DeleteService(id uint) error
}

// ServiceApplicationService implements ServiceApplicationServiceInterface
type ServiceApplicationService struct {
	serviceRepo repository.ServiceApplicationRepositoryInterface
}

// NewServiceApplicationService creates a new service application service
func NewServiceApplicationService(serviceRepo repository.ServiceApplicationRepositoryInterface) ServiceApplicationServiceInterface {
	return &ServiceApplicationService{
		serviceRepo: serviceRepo,
	}
}

// CreateService creates a new service application
func (s *ServiceApplicationService) CreateService(service *models.ServiceApplication) error {
	return s.serviceRepo.Create(service)
}

// GetServiceByID gets service application by ID
func (s *ServiceApplicationService) GetServiceByID(id uint) (*models.ServiceApplication, error) {
	return s.serviceRepo.GetByID(id)
}

// GetAllServices gets all service applications with pagination
func (s *ServiceApplicationService) GetAllServices(page, limit int, title string) ([]*models.ServiceApplication, int64, error) {
	offset := (page - 1) * limit
	return s.serviceRepo.GetAll(limit, offset, title)
}

// GetActiveServices gets active service applications with pagination
func (s *ServiceApplicationService) GetActiveServices(page, limit int) ([]*models.ServiceApplication, int64, error) {
	offset := (page - 1) * limit
	return s.serviceRepo.GetActive(limit, offset)
}

// UpdateService updates service application
func (s *ServiceApplicationService) UpdateService(service *models.ServiceApplication) error {
	return s.serviceRepo.Update(service)
}

// DeleteService deletes service application
func (s *ServiceApplicationService) DeleteService(id uint) error {
	return s.serviceRepo.Delete(id)
}
