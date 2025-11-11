package repository

import (
	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// IntegrationSystemRepositoryInterface defines integration system repository methods
type IntegrationSystemRepositoryInterface interface {
	Get() (*models.IntegrationSystem, error)
	Update(system *models.IntegrationSystem) error
}

// IntegrationSystemRepository implements IntegrationSystemRepositoryInterface
type IntegrationSystemRepository struct {
	db *gorm.DB
}

// NewIntegrationSystemRepository creates a new integration system repository
func NewIntegrationSystemRepository(db *gorm.DB) IntegrationSystemRepositoryInterface {
	return &IntegrationSystemRepository{db: db}
}

// Get gets integration system
func (r *IntegrationSystemRepository) Get() (*models.IntegrationSystem, error) {
	var system models.IntegrationSystem
	err := r.db.First(&system).Error
	if err != nil {
		return nil, err
	}
	return &system, nil
}

// Update updates integration system
func (r *IntegrationSystemRepository) Update(system *models.IntegrationSystem) error {
	return r.db.Save(system).Error
}

// HeadOfficeRepositoryInterface defines head office repository methods
type HeadOfficeRepositoryInterface interface {
	GetAll() ([]*models.HeadOffice, error)
	Create(office *models.HeadOffice) error
	Update(id uint, office *models.HeadOffice) (*models.HeadOffice, error)
	Delete(id uint) error
}

// HeadOfficeRepository implements HeadOfficeRepositoryInterface
type HeadOfficeRepository struct {
	db *gorm.DB
}

// NewHeadOfficeRepository creates a new head office repository
func NewHeadOfficeRepository(db *gorm.DB) HeadOfficeRepositoryInterface {
	return &HeadOfficeRepository{db: db}
}

// GetAll gets all head offices
func (r *HeadOfficeRepository) GetAll() ([]*models.HeadOffice, error) {
	var offices []*models.HeadOffice
	err := r.db.Order("year ASC").Find(&offices).Error
	return offices, err
}

// Create creates a new head office
func (r *HeadOfficeRepository) Create(office *models.HeadOffice) error {
	return r.db.Create(office).Error
}

// Update updates head office
func (r *HeadOfficeRepository) Update(id uint, office *models.HeadOffice) (*models.HeadOffice, error) {
	// Get existing record first
	var existingOffice models.HeadOffice
	if err := r.db.Where("id = ?", id).First(&existingOffice).Error; err != nil {
		return nil, err
	}

	// Update fields
	existingOffice.Year = office.Year
	existingOffice.HeadName = office.HeadName

	// Save changes
	if err := r.db.Save(&existingOffice).Error; err != nil {
		return nil, err
	}

	return &existingOffice, nil
}

// Delete deletes head office
func (r *HeadOfficeRepository) Delete(id uint) error {
	return r.db.Delete(&models.HeadOffice{}, id).Error
}
