package repository

import (
	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// MagazineRepositoryInterface defines magazine repository methods
type MagazineRepositoryInterface interface {
	GetByID(id uint) (*models.Magazine, error)
	GetAll(limit, offset int, year int, edition string) ([]*models.Magazine, int64, error)
}

// MagazineRepository implements MagazineRepositoryInterface
type MagazineRepository struct {
	db *gorm.DB
}

// NewMagazineRepository creates a new magazine repository
func NewMagazineRepository(db *gorm.DB) MagazineRepositoryInterface {
	return &MagazineRepository{db: db}
}

// GetByID gets magazine by ID
func (r *MagazineRepository) GetByID(id uint) (*models.Magazine, error) {
	var magazine models.Magazine
	err := r.db.Where("id = ?", id).First(&magazine).Error
	if err != nil {
		return nil, err
	}
	return &magazine, nil
}

// GetAll gets all magazines with pagination and filters
func (r *MagazineRepository) GetAll(limit, offset int, year int, edition string) ([]*models.Magazine, int64, error) {
	var magazines []*models.Magazine
	var total int64

	// Build query with filters
	query := r.db.Model(&models.Magazine{})

	// Apply year filter if provided
	if year > 0 {
		query = query.Where("year = ?", year)
	}

	// Apply edition filter if provided
	if edition != "" {
		query = query.Where("edition ILIKE ?", "%"+edition+"%")
	}

	// Count total records with filters
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results with filters
	query = r.db

	// Apply year filter if provided
	if year > 0 {
		query = query.Where("year = ?", year)
	}

	// Apply edition filter if provided
	if edition != "" {
		query = query.Where("edition ILIKE ?", "%"+edition+"%")
	}

	err := query.Limit(limit).
		Offset(offset).
		Order("year DESC, edition DESC").
		Find(&magazines).Error

	return magazines, total, err
}
