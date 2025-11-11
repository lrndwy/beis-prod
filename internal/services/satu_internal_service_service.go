package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"time"
)

// ------------------ SatuInternalService ------------------

// SatuInternalServiceServiceInterface defines satu_internal_service service methods
type SatuInternalServiceServiceInterface interface {
	CreateService(service *models.SatuInternalService) error
	GetServiceByID(id uint) (*models.SatuInternalService, error)
	GetAllServices(page, limit int, category string) ([]*models.SatuInternalService, int64, error)
	GetAllServicesWithFilter(page, limit int, category, title string) ([]*models.SatuInternalService, int64, error)
	GetAllServicesWithoutPagination(category string) ([]*models.SatuInternalService, error)
	GetServicesForHomePage(page, limit int) ([]*models.SatuInternalService, int64, error)
	UpdateService(service *models.SatuInternalService) error
	DeleteService(id uint) error
	TransformToClientResponse(services []*models.SatuInternalService) []models.SatuInternalServiceResponse
	TransformToAdminResponse(services []*models.SatuInternalService) []models.SatuInternalServiceAdminResponse
}

// SatuInternalServiceService implements SatuInternalServiceServiceInterface
type SatuInternalServiceService struct {
	repo repository.SatuInternalServiceRepositoryInterface
}

// NewSatuInternalServiceService creates a new satu_internal_service service
func NewSatuInternalServiceService(repo repository.SatuInternalServiceRepositoryInterface) SatuInternalServiceServiceInterface {
	return &SatuInternalServiceService{
		repo: repo,
	}
}

// CreateService creates a new satu_internal_service
func (s *SatuInternalServiceService) CreateService(service *models.SatuInternalService) error {
	service.CreatedAt = time.Now()
	service.UpdatedAt = time.Now()
	return s.repo.Create(service)
}

// GetServiceByID gets satu_internal_service by ID
func (s *SatuInternalServiceService) GetServiceByID(id uint) (*models.SatuInternalService, error) {
	return s.repo.GetByID(id)
}

// GetAllServices gets all satu_internal_service with pagination and category filter
func (s *SatuInternalServiceService) GetAllServices(page, limit int, category string) ([]*models.SatuInternalService, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAll(limit, offset, category)
}

// GetAllServicesWithoutPagination gets all satu_internal_service without pagination
func (s *SatuInternalServiceService) GetAllServicesWithoutPagination(category string) ([]*models.SatuInternalService, error) {
	return s.repo.GetAllWithoutPagination(category)
}

// GetAllServicesWithFilter gets all satu_internal_service with pagination and filters
func (s *SatuInternalServiceService) GetAllServicesWithFilter(page, limit int, category, title string) ([]*models.SatuInternalService, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAllWithFilter(limit, offset, category, title)
}

// GetServicesForHomePage gets services marked for home page with pagination
func (s *SatuInternalServiceService) GetServicesForHomePage(page, limit int) ([]*models.SatuInternalService, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetServicesForHomePage(limit, offset)
}

// UpdateService updates satu_internal_service
func (s *SatuInternalServiceService) UpdateService(service *models.SatuInternalService) error {
	service.UpdatedAt = time.Now()
	return s.repo.Update(service)
}

// DeleteService deletes satu_internal_service
func (s *SatuInternalServiceService) DeleteService(id uint) error {
	return s.repo.Delete(id)
}

// TransformToClientResponse transforms satu_internal_service to client response format
func (s *SatuInternalServiceService) TransformToClientResponse(services []*models.SatuInternalService) []models.SatuInternalServiceResponse {
	var responses []models.SatuInternalServiceResponse
	for _, service := range services {
		response := models.SatuInternalServiceResponse{
			ID:             service.ID,
			Title:          service.Title,
			Category:       service.Category,
			Image:          service.Image,
			Description:    service.Description,
			PublishedDate:  service.PublishedDate,
			ServiceType:    service.ServiceType,
			URL:            service.URL,
			PdfFilePath:    service.PdfFilePath,
			ShowInHomePage: service.ShowInHomePage,
			CreatedAt:      service.CreatedAt,
			UpdatedAt:      service.UpdatedAt,
		}
		responses = append(responses, response)
	}
	return responses
}
