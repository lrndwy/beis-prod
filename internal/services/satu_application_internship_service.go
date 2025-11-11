package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"fmt"
	"log"
	"time"
)

// ------------------ SatuApplicationInternship ------------------

// SatuApplicationInternshipServiceInterface defines internship application service methods
type SatuApplicationInternshipServiceInterface interface {
	CreateApplication(application *models.SatuApplicationInternship) error
	GetApplicationByID(id uint) (*models.SatuApplicationInternship, error)
	GetApplicationByIDCardNumber(idCardNumber string) (*models.SatuApplicationInternship, error)
	GetApplicationsByUserEmail(email string) ([]*models.SatuApplicationInternship, error)
	GetAllApplications(page, limit int, status string) ([]*models.SatuApplicationInternship, int64, error)
	UpdateApplication(application *models.SatuApplicationInternship) error
	DeleteApplication(id uint) error
	TransformToClientResponse(applications []*models.SatuApplicationInternship) []models.SatuApplicationInternshipResponse
	TransformToAdminResponse(applications []*models.SatuApplicationInternship) []models.SatuApplicationInternshipAdminResponse
	ParseDate(dateString string) (time.Time, error)
	CheckEmailAndIDCardExists(email, idCardNumber string) (bool, error)
}

// SatuApplicationInternshipService implements SatuApplicationInternshipServiceInterface
type SatuApplicationInternshipService struct {
	repo repository.SatuApplicationInternshipRepositoryInterface
}

// NewSatuApplicationInternshipService creates a new internship application service
func NewSatuApplicationInternshipService(repo repository.SatuApplicationInternshipRepositoryInterface) SatuApplicationInternshipServiceInterface {
	return &SatuApplicationInternshipService{
		repo: repo,
	}
}

// CreateApplication creates a new internship application
func (s *SatuApplicationInternshipService) CreateApplication(application *models.SatuApplicationInternship) error {
	log.Printf("DEBUG: Service.CreateApplication called with application: %+v", application)

	// Check if a record with the same email and id_card_number combination already exists
	exists, err := s.repo.CheckEmailAndIDCardExists(application.Email, application.IDCardNumber)
	if err != nil {
		log.Printf("ERROR: Failed to check email and ID card combination: %v", err)
		return fmt.Errorf("failed to validate application: %w", err)
	}

	if exists {
		log.Printf("WARNING: Application with email %s and ID card number %s already exists, but allowing submission", application.Email, application.IDCardNumber)
		// We'll allow the submission but log a warning
	}

	application.CreatedAt = time.Now()
	application.UpdatedAt = time.Now()
	log.Printf("DEBUG: Set timestamps to: CreatedAt=%v, UpdatedAt=%v", application.CreatedAt, application.UpdatedAt)

	log.Printf("DEBUG: Calling repository.Create")
	err = s.repo.Create(application)
	if err != nil {
		log.Printf("ERROR: Repository.Create failed: %v", err)
		return err
	}
	log.Printf("DEBUG: Repository.Create succeeded")
	return nil
}

// GetApplicationByID gets internship application by ID
func (s *SatuApplicationInternshipService) GetApplicationByID(id uint) (*models.SatuApplicationInternship, error) {
	return s.repo.GetByID(id)
}

// GetApplicationByIDCardNumber gets internship application by ID Card Number
func (s *SatuApplicationInternshipService) GetApplicationByIDCardNumber(idCardNumber string) (*models.SatuApplicationInternship, error) {
	return s.repo.GetByIDCardNumber(idCardNumber)
}

// GetApplicationsByUserEmail gets internship applications by user email
func (s *SatuApplicationInternshipService) GetApplicationsByUserEmail(email string) ([]*models.SatuApplicationInternship, error) {
	return s.repo.GetByUserEmail(email)
}

// GetAllApplications gets all internship applications with pagination and status filter
func (s *SatuApplicationInternshipService) GetAllApplications(page, limit int, status string) ([]*models.SatuApplicationInternship, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAll(limit, offset, status)
}

// UpdateApplication updates internship application
func (s *SatuApplicationInternshipService) UpdateApplication(application *models.SatuApplicationInternship) error {
	application.UpdatedAt = time.Now()
	return s.repo.Update(application)
}

// DeleteApplication deletes internship application
func (s *SatuApplicationInternshipService) DeleteApplication(id uint) error {
	return s.repo.Delete(id)
}

// TransformToClientResponse transforms internship applications to client response format
func (s *SatuApplicationInternshipService) TransformToClientResponse(applications []*models.SatuApplicationInternship) []models.SatuApplicationInternshipResponse {
	var responses []models.SatuApplicationInternshipResponse
	for _, application := range applications {
		response := models.SatuApplicationInternshipResponse{
			ID:                             application.ID,
			FullName:                       application.FullName,
			IDCardNumber:                   application.IDCardNumber,
			UniversityName:                 application.UniversityName,
			Major:                          application.Major,
			Email:                          application.Email,
			WhatsAppNumber:                 application.WhatsAppNumber,
			InternshipStartDate:            application.InternshipStartDate,
			InternshipEndDate:              application.InternshipEndDate,
			AppliedPosition:                application.AppliedPosition,
			ApplicationDate:                application.ApplicationDate,
			Status:                         application.Status,
			Notes:                          application.Notes,
			KtpFilePath:                    application.KtpFilePath,
			StudentCardFilePath:            application.StudentCardFilePath,
			RecommendationLetterFilePath:   application.RecommendationLetterFilePath,
			InternshipAcceptanceLetterPath: application.InternshipAcceptanceLetterPath,
			CreatedAt:                      application.CreatedAt,
			UpdatedAt:                      application.UpdatedAt,
		}
		responses = append(responses, response)
	}
	return responses
}

// TransformToAdminResponse transforms internship applications to admin response format
func (s *SatuApplicationInternshipService) TransformToAdminResponse(applications []*models.SatuApplicationInternship) []models.SatuApplicationInternshipAdminResponse {
	var responses []models.SatuApplicationInternshipAdminResponse
	for _, application := range applications {
		response := models.SatuApplicationInternshipAdminResponse{
			ID:                             application.ID,
			FullName:                       application.FullName,
			IDCardNumber:                   application.IDCardNumber,
			UniversityName:                 application.UniversityName,
			Major:                          application.Major,
			Email:                          application.Email,
			WhatsAppNumber:                 application.WhatsAppNumber,
			InternshipStartDate:            application.InternshipStartDate,
			InternshipEndDate:              application.InternshipEndDate,
			AppliedPosition:                application.AppliedPosition,
			ApplicationDate:                application.ApplicationDate,
			Status:                         application.Status,
			Notes:                          application.Notes,
			KtpFilePath:                    application.KtpFilePath,
			StudentCardFilePath:            application.StudentCardFilePath,
			RecommendationLetterFilePath:   application.RecommendationLetterFilePath,
			InternshipAcceptanceLetterPath: application.InternshipAcceptanceLetterPath,
			CreatedAt:                      application.CreatedAt,
			UpdatedAt:                      application.UpdatedAt,
		}
		responses = append(responses, response)
	}
	return responses
}

// ParseDate parses date string in ISO8601 format
func (s *SatuApplicationInternshipService) ParseDate(dateString string) (time.Time, error) {
	// Try to parse with ISO8601 format first
	date, err := time.Parse("2006-01-02T15:04:05Z07:00", dateString)
	if err == nil {
		return date, nil
	}

	// Try to parse with date only format
	date, err = time.Parse("2006-01-02", dateString)
	if err == nil {
		return date, nil
	}

	// Try to parse with RFC3339 format
	date, err = time.Parse(time.RFC3339, dateString)
	if err == nil {
		return date, nil
	}

	// Return error if all parsing attempts fail
	return time.Time{}, fmt.Errorf("invalid date format: %s", dateString)
}

// CheckEmailAndIDCardExists checks if a record with the same email and id_card_number combination already exists
func (s *SatuApplicationInternshipService) CheckEmailAndIDCardExists(email, idCardNumber string) (bool, error) {
	return s.repo.CheckEmailAndIDCardExists(email, idCardNumber)
}

// TransformToAdminResponse transforms satu_internal_service to admin response format
func (s *SatuInternalServiceService) TransformToAdminResponse(services []*models.SatuInternalService) []models.SatuInternalServiceAdminResponse {
	var responses []models.SatuInternalServiceAdminResponse
	for _, service := range services {
		response := models.SatuInternalServiceAdminResponse{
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
