package repository

import (
	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// ----------------------------------------- SatuButton --------------------------------

// SatuButtonRepositoryInterface defines satu button repository methods
type SatuButtonRepositoryInterface interface {
	Create(button *models.SatuButton) error
	GetByID(id uint) (*models.SatuButton, error)
	GetAll(limit, offset int) ([]*models.SatuButton, int64, error)
	Delete(id uint) error
}

// SatuButtonRepository implements SatuButtonRepositoryInterface
type SatuButtonRepository struct {
	db *gorm.DB
}

// NewSatuButtonRepository creates a new satu button repository
func NewSatuButtonRepository(db *gorm.DB) SatuButtonRepositoryInterface {
	return &SatuButtonRepository{db: db}
}

// Create creates a new satu button
func (r *SatuButtonRepository) Create(button *models.SatuButton) error {
	return r.db.Create(button).Error
}

// GetByID gets satu button by ID
func (r *SatuButtonRepository) GetByID(id uint) (*models.SatuButton, error) {
	var button models.SatuButton
	err := r.db.Where("id = ?", id).First(&button).Error
	if err != nil {
		return nil, err
	}
	return &button, nil
}

// GetAll gets all satu button with pagination
func (r *SatuButtonRepository) GetAll(limit, offset int) ([]*models.SatuButton, int64, error) {
	var buttons []*models.SatuButton
	var total int64

	// Count total records
	if err := r.db.Model(&models.SatuButton{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	err := r.db.Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&buttons).Error

	return buttons, total, err
}

// Delete deletes satu button (soft delete)
func (r *SatuButtonRepository) Delete(id uint) error {
	return r.db.Delete(&models.SatuButton{}, id).Error
}
