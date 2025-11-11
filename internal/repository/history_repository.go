package repository

import (
	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// HistoryRepositoryInterface defines history repository methods
type HistoryRepositoryInterface interface {
	Create(item *models.History) error
	GetByID(id uint) (*models.History, error)
	GetAllWithPagination(page int, limit int) ([]*models.History, int64, error)
	Update(item *models.History) error
	Delete(id uint) error
}

// HistoryRepository implements HistoryRepositoryInterface
type HistoryRepository struct {
	db *gorm.DB
}

// NewHistoryRepository creates a new history repository
func NewHistoryRepository(db *gorm.DB) HistoryRepositoryInterface {
	return &HistoryRepository{db: db}
}

// Create creates a new history item
func (r *HistoryRepository) Create(item *models.History) error {
	return r.db.Create(item).Error
}

// GetByID gets history item by ID
func (r *HistoryRepository) GetByID(id uint) (*models.History, error) {
	var item models.History
	err := r.db.Where("id = ?", id).First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// GetAllWithPagination gets all history items with pagination
func (r *HistoryRepository) GetAllWithPagination(page int, limit int) ([]*models.History, int64, error) {
	var items []*models.History
	var total int64

	// Calculate offset
	offset := (page - 1) * limit

	// Count total records
	if err := r.db.Model(&models.History{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	err := r.db.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error

	return items, total, err
}

// Update updates history item
func (r *HistoryRepository) Update(item *models.History) error {
	return r.db.Save(item).Error
}

// Delete deletes history item (soft delete)
func (r *HistoryRepository) Delete(id uint) error {
	return r.db.Delete(&models.History{}, id).Error
}
