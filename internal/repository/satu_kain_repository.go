package repository

import (
	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// ----------------------------------------- SatuKain --------------------------------

// SatuKainRepositoryInterface defines satu kain repository methods
type SatuKainRepositoryInterface interface {
	Create(kain *models.SatuKain) error
	GetByID(id uint) (*models.SatuKain, error)
	GetByUserEmail(email string) ([]*models.SatuKain, error)
	GetAll(limit, offset int) ([]*models.SatuKain, int64, error)
	Update(kain *models.SatuKain) error
	Delete(id uint) error
}

// SatuKainRepository implements SatuKainRepositoryInterface
type SatuKainRepository struct {
	db *gorm.DB
}

// NewSatuKainRepository creates a new satu kain repository
func NewSatuKainRepository(db *gorm.DB) SatuKainRepositoryInterface {
	return &SatuKainRepository{db: db}
}

// Create creates a new satu kain
func (r *SatuKainRepository) Create(kain *models.SatuKain) error {
	return r.db.Create(kain).Error
}

// GetByID gets satu kain by ID
func (r *SatuKainRepository) GetByID(id uint) (*models.SatuKain, error) {
	var kain models.SatuKain
	err := r.db.Where("id = ?", id).First(&kain).Error
	if err != nil {
		return nil, err
	}
	return &kain, nil
}

// GetByUserEmail gets satu kain by user email
func (r *SatuKainRepository) GetByUserEmail(email string) ([]*models.SatuKain, error) {
	var kains []*models.SatuKain
	err := r.db.Where("email = ?", email).Order("created_at DESC").Find(&kains).Error
	return kains, err
}

// GetAll gets all satu kain with pagination
func (r *SatuKainRepository) GetAll(limit, offset int) ([]*models.SatuKain, int64, error) {
	var kains []*models.SatuKain
	var total int64

	// Count total records
	if err := r.db.Model(&models.SatuKain{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	err := r.db.Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&kains).Error

	return kains, total, err
}

// Update updates satu kain
func (r *SatuKainRepository) Update(kain *models.SatuKain) error {
	return r.db.Save(kain).Error
}

// Delete deletes satu kain (soft delete)
func (r *SatuKainRepository) Delete(id uint) error {
	return r.db.Delete(&models.SatuKain{}, id).Error
}
