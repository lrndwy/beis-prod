package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ ImmigrationRegulation ------------------

// ImmigrationRegulationServiceInterface defines immigration regulation service methods
type ImmigrationRegulationServiceInterface interface {
	CreateRegulation(regulation *models.ImmigrationRegulation) error
	GetRegulationByID(id uint) (*models.ImmigrationRegulation, error)
	GetAllRegulations(page, limit int, category string) ([]*models.ImmigrationRegulation, int64, error)
	GetActiveRegulations(page, limit int, category string) ([]*models.ImmigrationRegulation, int64, error)
	UpdateRegulation(regulation *models.ImmigrationRegulation) error
	DeleteRegulation(id uint) error
	TransformToClientResponse(regulations []*models.ImmigrationRegulation) []models.ImmigrationRegulationResponse
	TransformToAdminResponse(regulations []*models.ImmigrationRegulation) []models.ImmigrationRegulationAdminResponse
}

// ImmigrationRegulationService implements ImmigrationRegulationServiceInterface
type ImmigrationRegulationService struct {
	repo repository.ImmigrationRegulationRepositoryInterface
}

// NewImmigrationRegulationService creates a new immigration regulation service
func NewImmigrationRegulationService(repo repository.ImmigrationRegulationRepositoryInterface) ImmigrationRegulationServiceInterface {
	return &ImmigrationRegulationService{repo: repo}
}

// CreateRegulation creates a new immigration regulation
func (s *ImmigrationRegulationService) CreateRegulation(regulation *models.ImmigrationRegulation) error {
	return s.repo.Create(regulation)
}

// GetRegulationByID gets immigration regulation by ID
func (s *ImmigrationRegulationService) GetRegulationByID(id uint) (*models.ImmigrationRegulation, error) {
	return s.repo.GetByID(id)
}

// GetAllRegulations gets all immigration regulations with pagination and category filter
func (s *ImmigrationRegulationService) GetAllRegulations(page, limit int, category string) ([]*models.ImmigrationRegulation, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAll(limit, offset, category)
}

// GetActiveRegulations gets active immigration regulations with pagination and category filter
func (s *ImmigrationRegulationService) GetActiveRegulations(page, limit int, category string) ([]*models.ImmigrationRegulation, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetActive(limit, offset, category)
}

// UpdateRegulation updates immigration regulation
func (s *ImmigrationRegulationService) UpdateRegulation(regulation *models.ImmigrationRegulation) error {
	return s.repo.Update(regulation)
}

// DeleteRegulation deletes immigration regulation
func (s *ImmigrationRegulationService) DeleteRegulation(id uint) error {
	return s.repo.Delete(id)
}

// TransformToClientResponse transforms immigration regulations to client response format
func (s *ImmigrationRegulationService) TransformToClientResponse(regulations []*models.ImmigrationRegulation) []models.ImmigrationRegulationResponse {
	var responses []models.ImmigrationRegulationResponse
	for _, regulation := range regulations {
		response := models.ImmigrationRegulationResponse{
			ID:          regulation.ID,
			Title:       regulation.Title,
			Category:    regulation.Category,
			PublishDate: regulation.PublishDate,
			PdfFile:     regulation.PdfFile,
			IsActive:    regulation.IsActive,
		}
		responses = append(responses, response)
	}
	return responses
}

// TransformToAdminResponse transforms immigration regulations to admin response format
func (s *ImmigrationRegulationService) TransformToAdminResponse(regulations []*models.ImmigrationRegulation) []models.ImmigrationRegulationAdminResponse {
	var responses []models.ImmigrationRegulationAdminResponse
	for _, regulation := range regulations {
		response := models.ImmigrationRegulationAdminResponse{
			ID:          regulation.ID,
			Title:       regulation.Title,
			Category:    regulation.Category,
			PublishDate: regulation.PublishDate,
			PdfFile:     regulation.PdfFile,
			IsActive:    regulation.IsActive,
			CreatedAt:   regulation.CreatedAt,
			UpdatedAt:   regulation.UpdatedAt,
		}
		responses = append(responses, response)
	}
	return responses
}
