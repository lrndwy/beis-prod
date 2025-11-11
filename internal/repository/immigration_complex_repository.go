package repository

import (
	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// ImmigrationComplexRepositoryInterface defines immigration complex repository methods
type ImmigrationComplexRepositoryInterface interface {
	Get() (*models.ImmigrationComplex, error)
	Update(complex *models.ImmigrationComplex) error
	Create(complex *models.ImmigrationComplex) error
}

// ImmigrationComplexRepository implements ImmigrationComplexRepositoryInterface
type ImmigrationComplexRepository struct {
	db *gorm.DB
}

// NewImmigrationComplexRepository creates a new immigration complex repository
func NewImmigrationComplexRepository(db *gorm.DB) ImmigrationComplexRepositoryInterface {
	return &ImmigrationComplexRepository{db: db}
}

// Get gets the first immigration complex record
func (r *ImmigrationComplexRepository) Get() (*models.ImmigrationComplex, error) {
	var complex models.ImmigrationComplex
	err := r.db.First(&complex).Error
	if err != nil {
		return nil, err
	}
	return &complex, nil
}

// Update updates immigration complex
func (r *ImmigrationComplexRepository) Update(complex *models.ImmigrationComplex) error {
	return r.db.Save(complex).Error
}

// Create creates initial immigration complex record (for seeder)
func (r *ImmigrationComplexRepository) Create(complex *models.ImmigrationComplex) error {
	return r.db.Create(complex).Error
}
