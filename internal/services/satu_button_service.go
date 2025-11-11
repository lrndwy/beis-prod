package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"time"
)

// ------------------ SatuButton ------------------

// SatuButtonServiceInterface defines satu_button service methods
type SatuButtonServiceInterface interface {
	CreateButton(button *models.SatuButton) error
	GetButtonByID(id uint) (*models.SatuButton, error)
	GetAllButtons(page, limit int) ([]*models.SatuButton, int64, error)
	DeleteButton(id uint) error
	TransformToClientResponse(buttons []*models.SatuButton) []models.SatuButtonResponse
	TransformToAdminResponse(buttons []*models.SatuButton) []models.SatuButtonAdminResponse
}

// SatuButtonService implements SatuButtonServiceInterface
type SatuButtonService struct {
	repo         repository.SatuButtonRepositoryInterface
	emailService EmailServiceInterface
}

// NewSatuButtonService creates a new satu_button service
func NewSatuButtonService(repo repository.SatuButtonRepositoryInterface, emailService EmailServiceInterface) SatuButtonServiceInterface {
	return &SatuButtonService{
		repo:         repo,
		emailService: emailService,
	}
}

// CreateButton creates a new satu_button
func (s *SatuButtonService) CreateButton(button *models.SatuButton) error {
	button.CreatedAt = time.Now()

	// Create the button request
	if err := s.repo.Create(button); err != nil {
		return err
	}

	// Send email notification to admin
	if err := s.emailService.SendButtonCreationNotification(button); err != nil {
		// Log error but don't fail the operation
		// In production, you might want to use a proper logger
		// For now, we'll just continue without failing
		_ = err
	}

	// Send confirmation email to user
	if err := s.emailService.SendButtonCreationConfirmation(button); err != nil {
		// Log error but don't fail the operation
		_ = err
	}

	return nil
}

// GetButtonByID gets satu_button by ID
func (s *SatuButtonService) GetButtonByID(id uint) (*models.SatuButton, error) {
	return s.repo.GetByID(id)
}

// GetAllButtons gets all satu_button with pagination
func (s *SatuButtonService) GetAllButtons(page, limit int) ([]*models.SatuButton, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAll(limit, offset)
}

// DeleteButton deletes satu_button
func (s *SatuButtonService) DeleteButton(id uint) error {
	return s.repo.Delete(id)
}

// TransformToClientResponse transforms satu_button to client response format
func (s *SatuButtonService) TransformToClientResponse(buttons []*models.SatuButton) []models.SatuButtonResponse {
	var responses []models.SatuButtonResponse
	for _, button := range buttons {
		response := models.SatuButtonResponse{
			ID:                button.ID,
			Nama:              button.Nama,
			Email:             button.Email,
			WhatsAppNumber:    button.WhatsAppNumber,
			ApplicationDate:   button.ApplicationDate,
			IntendedRecipient: button.IntendedRecipient,
			KtpFilePath:       button.KtpFilePath,
			NeedsNotes:        button.NeedsNotes,
			Origin:            button.Origin,
			Address:           button.Address,
			CreatedAt:         button.CreatedAt,
		}
		responses = append(responses, response)
	}
	return responses
}

// TransformToAdminResponse transforms satu_button to admin response format
func (s *SatuButtonService) TransformToAdminResponse(buttons []*models.SatuButton) []models.SatuButtonAdminResponse {
	var responses []models.SatuButtonAdminResponse
	for _, button := range buttons {
		response := models.SatuButtonAdminResponse{
			ID:                button.ID,
			Nama:              button.Nama,
			Email:             button.Email,
			WhatsAppNumber:    button.WhatsAppNumber,
			ApplicationDate:   button.ApplicationDate,
			IntendedRecipient: button.IntendedRecipient,
			KtpFilePath:       button.KtpFilePath,
			NeedsNotes:        button.NeedsNotes,
			Origin:            button.Origin,
			Address:           button.Address,
			CreatedAt:         button.CreatedAt,
		}
		responses = append(responses, response)
	}
	return responses
}
