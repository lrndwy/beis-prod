package repository

import (
	"backend-go-chi/internal/models"
	"log"

	"gorm.io/gorm"
)

// -------------------------------- SatuApplicationInternship --------------------------------------

// SatuApplicationInternshipRepositoryInterface defines internship application repository methods
type SatuApplicationInternshipRepositoryInterface interface {
	Create(application *models.SatuApplicationInternship) error
	GetByID(id uint) (*models.SatuApplicationInternship, error)
	GetByIDCardNumber(idCardNumber string) (*models.SatuApplicationInternship, error)
	GetByUserEmail(email string) ([]*models.SatuApplicationInternship, error)
	GetAll(limit, offset int, status string) ([]*models.SatuApplicationInternship, int64, error)
	Update(application *models.SatuApplicationInternship) error
	Delete(id uint) error
	CheckEmailAndIDCardExists(email, idCardNumber string) (bool, error)
}

// SatuApplicationInternshipRepository implements SatuApplicationInternshipRepositoryInterface
type SatuApplicationInternshipRepository struct {
	db *gorm.DB
}

// NewSatuApplicationInternshipRepository creates a new internship application repository
func NewSatuApplicationInternshipRepository(db *gorm.DB) SatuApplicationInternshipRepositoryInterface {
	return &SatuApplicationInternshipRepository{db: db}
}

// Create creates a new internship application
func (r *SatuApplicationInternshipRepository) Create(application *models.SatuApplicationInternship) error {
	log.Printf("DEBUG: Repository.Create called with application: %+v", application)

	err := r.db.Create(application).Error
	if err != nil {
		log.Printf("ERROR: Repository.Create failed: %v", err)
		return err
	}
	log.Printf("DEBUG: Repository.Create succeeded")
	return nil
}

// GetByID gets internship application by ID
func (r *SatuApplicationInternshipRepository) GetByID(id uint) (*models.SatuApplicationInternship, error) {
	var application models.SatuApplicationInternship
	err := r.db.Where("id = ?", id).First(&application).Error
	if err != nil {
		return nil, err
	}
	return &application, nil
}

// GetByIDCardNumber gets internship application by ID Card Number
func (r *SatuApplicationInternshipRepository) GetByIDCardNumber(idCardNumber string) (*models.SatuApplicationInternship, error) {
	var application models.SatuApplicationInternship
	err := r.db.Where("id_card_number = ?", idCardNumber).First(&application).Error
	if err != nil {
		return nil, err
	}
	return &application, nil
}

// GetByUserEmail gets internship applications by user email
func (r *SatuApplicationInternshipRepository) GetByUserEmail(email string) ([]*models.SatuApplicationInternship, error) {
	var applications []*models.SatuApplicationInternship
	err := r.db.Where("email = ?", email).Order("created_at DESC").Find(&applications).Error
	return applications, err
}

// GetAll gets all internship applications with pagination and status filter
func (r *SatuApplicationInternshipRepository) GetAll(limit, offset int, status string) ([]*models.SatuApplicationInternship, int64, error) {
	var applications []*models.SatuApplicationInternship
	var total int64

	// Build query with status filter if provided
	query := r.db.Model(&models.SatuApplicationInternship{})

	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Count total records with status filter
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results with status filter
	query = r.db

	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&applications).Error

	return applications, total, err
}

// Update updates internship application
func (r *SatuApplicationInternshipRepository) Update(application *models.SatuApplicationInternship) error {
	return r.db.Save(application).Error
}

// Delete deletes internship application (soft delete)
func (r *SatuApplicationInternshipRepository) Delete(id uint) error {
	return r.db.Delete(&models.SatuApplicationInternship{}, id).Error
}

// CheckEmailAndIDCardExists checks if a record with the same email and id_card_number combination already exists
func (r *SatuApplicationInternshipRepository) CheckEmailAndIDCardExists(email, idCardNumber string) (bool, error) {
	var count int64
	err := r.db.Model(&models.SatuApplicationInternship{}).
		Where("email = ? AND id_card_number = ?", email, idCardNumber).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}
