package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ ImmigrationLawsPdf ------------------

// ImmigrationLawsPdfServiceInterface defines immigration laws PDF service methods
type ImmigrationLawsPdfServiceInterface interface {
	GetImmigrationLawsPdf() (*models.ImmigrationLawsPdf, error)
	GetOrCreateImmigrationLawsPdf() (*models.ImmigrationLawsPdf, error)
	UpdateImmigrationLawsPdf(pdf *models.ImmigrationLawsPdf) error
	TransformToResponse(pdf *models.ImmigrationLawsPdf) models.ImmigrationLawsPdfResponse
}

// ImmigrationLawsPdfService implements ImmigrationLawsPdfServiceInterface
type ImmigrationLawsPdfService struct {
	repo repository.ImmigrationLawsPdfRepositoryInterface
}

// NewImmigrationLawsPdfService creates a new immigration laws PDF service
func NewImmigrationLawsPdfService(repo repository.ImmigrationLawsPdfRepositoryInterface) ImmigrationLawsPdfServiceInterface {
	return &ImmigrationLawsPdfService{repo: repo}
}

// GetImmigrationLawsPdf gets immigration laws PDF
func (s *ImmigrationLawsPdfService) GetImmigrationLawsPdf() (*models.ImmigrationLawsPdf, error) {
	return s.repo.Get()
}

// GetOrCreateImmigrationLawsPdf gets existing immigration laws PDF or creates one
func (s *ImmigrationLawsPdfService) GetOrCreateImmigrationLawsPdf() (*models.ImmigrationLawsPdf, error) {
	return s.repo.GetOrCreate()
}

// UpdateImmigrationLawsPdf updates immigration laws PDF
func (s *ImmigrationLawsPdfService) UpdateImmigrationLawsPdf(pdf *models.ImmigrationLawsPdf) error {
	return s.repo.Update(pdf)
}

// TransformToResponse transforms immigration laws PDF to response format
func (s *ImmigrationLawsPdfService) TransformToResponse(pdf *models.ImmigrationLawsPdf) models.ImmigrationLawsPdfResponse {
	return models.ImmigrationLawsPdfResponse{
		ID:      pdf.ID,
		PdfFile: pdf.PdfFile,
	}
}
