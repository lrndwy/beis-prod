package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"time"
)

// ------------------ SatuKain ------------------

// SatuKainServiceInterface defines satu_kain service methods
type SatuKainServiceInterface interface {
	CreateKain(kain *models.SatuKain) error
	GetKainByID(id uint) (*models.SatuKain, error)
	GetKainsByUserEmail(email string) ([]*models.SatuKain, error)
	GetAllKains(page, limit int) ([]*models.SatuKain, int64, error)
	UpdateKain(kain *models.SatuKain) error
	DeleteKain(id uint) error
	TransformToClientResponse(kains []*models.SatuKain) []models.SatuKainResponse
	TransformToAdminResponse(kains []*models.SatuKain) []models.SatuKainAdminResponse
}

// SatuKainService implements SatuKainServiceInterface
type SatuKainService struct {
	repo         repository.SatuKainRepositoryInterface
	emailService EmailServiceInterface
}

// NewSatuKainService creates a new satu_kain service
func NewSatuKainService(repo repository.SatuKainRepositoryInterface, emailService EmailServiceInterface) SatuKainServiceInterface {
	return &SatuKainService{
		repo:         repo,
		emailService: emailService,
	}
}

// CreateKain creates a new satu_kain
func (s *SatuKainService) CreateKain(kain *models.SatuKain) error {
	kain.CreatedAt = time.Now()
	kain.UpdatedAt = time.Now()
	// Set default status to pending
	kain.Status = models.SatuKainStatusPending

	// Create the kain request
	if err := s.repo.Create(kain); err != nil {
		return err
	}

	// Send email notification to admin
	if err := s.emailService.SendKainCreationNotification(kain); err != nil {
		// Log error but don't fail the operation
		// In production, you might want to use a proper logger
		// For now, we'll just continue without failing
		_ = err
	}

	// Send confirmation email to user
	if err := s.emailService.SendKainCreationConfirmation(kain); err != nil {
		// Log error but don't fail the operation
		_ = err
	}

	return nil
}

// GetKainByID gets satu_kain by ID
func (s *SatuKainService) GetKainByID(id uint) (*models.SatuKain, error) {
	return s.repo.GetByID(id)
}

// GetKainsByUserEmail gets satu_kain by user email
func (s *SatuKainService) GetKainsByUserEmail(email string) ([]*models.SatuKain, error) {
	return s.repo.GetByUserEmail(email)
}

// GetAllKains gets all satu_kain with pagination
func (s *SatuKainService) GetAllKains(page, limit int) ([]*models.SatuKain, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAll(limit, offset)
}

// UpdateKain updates satu_kain
func (s *SatuKainService) UpdateKain(kain *models.SatuKain) error {
	kain.UpdatedAt = time.Now()
	// If kain letter is being updated, change status to done
	hasKainLetter := kain.KainLetterFilePath != nil && *kain.KainLetterFilePath != ""
	if hasKainLetter {
		kain.Status = models.SatuKainStatusDone
	}

	// Update the kain request
	if err := s.repo.Update(kain); err != nil {
		return err
	}

	// If kain letter was uploaded, send email to user with the letter
	if hasKainLetter {
		if err := s.emailService.SendKainUpdateWithLetter(kain); err != nil {
			// Log error but don't fail the operation
			_ = err
		}
	}

	return nil
}

// DeleteKain deletes satu_kain
func (s *SatuKainService) DeleteKain(id uint) error {
	return s.repo.Delete(id)
}

// TransformToClientResponse transforms satu_kain to client response format
func (s *SatuKainService) TransformToClientResponse(kains []*models.SatuKain) []models.SatuKainResponse {
	var responses []models.SatuKainResponse
	for _, kain := range kains {
		response := models.SatuKainResponse{
			ID:                    kain.ID,
			FullName:              kain.FullName,
			Company:               kain.Company,
			Position:              kain.Position,
			Email:                 kain.Email,
			WhatsAppNumber:        kain.WhatsAppNumber,
			Reason:                kain.Reason,
			CompanyAddress:        kain.CompanyAddress,
			KtpFilePath:           kain.KtpFilePath,
			RequestLetterFilePath: kain.RequestLetterFilePath,
			KainLetterFilePath:    kain.KainLetterFilePath,
			Status:                kain.Status,
			CreatedAt:             kain.CreatedAt,
			UpdatedAt:             kain.UpdatedAt,
		}
		responses = append(responses, response)
	}
	return responses
}

// TransformToAdminResponse transforms satu_kain to admin response format
func (s *SatuKainService) TransformToAdminResponse(kains []*models.SatuKain) []models.SatuKainAdminResponse {
	var responses []models.SatuKainAdminResponse
	for _, kain := range kains {
		response := models.SatuKainAdminResponse{
			ID:                    kain.ID,
			FullName:              kain.FullName,
			Company:               kain.Company,
			Position:              kain.Position,
			Email:                 kain.Email,
			WhatsAppNumber:        kain.WhatsAppNumber,
			Reason:                kain.Reason,
			CompanyAddress:        kain.CompanyAddress,
			KtpFilePath:           kain.KtpFilePath,
			RequestLetterFilePath: kain.RequestLetterFilePath,
			KainLetterFilePath:    kain.KainLetterFilePath,
			Status:                kain.Status,
			CreatedAt:             kain.CreatedAt,
			UpdatedAt:             kain.UpdatedAt,
		}
		responses = append(responses, response)
	}
	return responses
}
