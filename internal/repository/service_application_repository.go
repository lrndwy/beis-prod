package repository

import (
	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// ServiceApplicationRepositoryInterface defines service application repository methods
type ServiceApplicationRepositoryInterface interface {
	Create(service *models.ServiceApplication) error
	GetByID(id uint) (*models.ServiceApplication, error)
	GetAll(limit, offset int, title string) ([]*models.ServiceApplication, int64, error)
	GetActive(limit, offset int) ([]*models.ServiceApplication, int64, error)
	Update(service *models.ServiceApplication) error
	Delete(id uint) error
}

// ServiceApplicationRepository implements ServiceApplicationRepositoryInterface
type ServiceApplicationRepository struct {
	db *gorm.DB
}

// NewServiceApplicationRepository creates a new service application repository
func NewServiceApplicationRepository(db *gorm.DB) ServiceApplicationRepositoryInterface {
	return &ServiceApplicationRepository{db: db}
}

// Create creates a new service application
func (r *ServiceApplicationRepository) Create(service *models.ServiceApplication) error {
	return r.db.Create(service).Error
}

// GetByID gets service application by ID
func (r *ServiceApplicationRepository) GetByID(id uint) (*models.ServiceApplication, error) {
	var service models.ServiceApplication
	err := r.db.Preload("Images").Preload("Links").Where("id = ?", id).First(&service).Error
	if err != nil {
		return nil, err
	}
	return &service, nil
}

// GetAll gets all service applications with pagination and title filter
func (r *ServiceApplicationRepository) GetAll(limit, offset int, title string) ([]*models.ServiceApplication, int64, error) {
	var services []*models.ServiceApplication
	var total int64

	// Build query with title filter if provided
	query := r.db.Model(&models.ServiceApplication{})

	if title != "" {
		// Use ILIKE for case-insensitive search (PostgreSQL) or LIKE for other databases
		searchPattern := "%" + title + "%"
		query = query.Where("title ILIKE ?", searchPattern)
	}

	// Count total records with title filter
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results with title filter
	query = r.db

	if title != "" {
		searchPattern := "%" + title + "%"
		query = query.Where("title ILIKE ?", searchPattern)
	}

	err := query.Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&services).Error

	return services, total, err
}

// GetActive gets active service applications with pagination
func (r *ServiceApplicationRepository) GetActive(limit, offset int) ([]*models.ServiceApplication, int64, error) {
	var services []*models.ServiceApplication
	var total int64

	// Count active records
	if err := r.db.Model(&models.ServiceApplication{}).Where("is_active = ?", true).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get active paginated results
	err := r.db.Preload("Images").Preload("Links").
		Where("is_active = ?", true).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&services).Error

	return services, total, err
}

// Update updates service application
func (r *ServiceApplicationRepository) Update(service *models.ServiceApplication) error {
	// Use transaction to ensure data consistency
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Delete existing images and links first
		if err := tx.Where("service_application_id = ?", service.ID).Delete(&models.ServiceApplicationImage{}).Error; err != nil {
			return err
		}

		if err := tx.Where("service_application_id = ?", service.ID).Delete(&models.ServiceApplicationLink{}).Error; err != nil {
			return err
		}

		// Set ServiceApplicationID for all new images and links
		for i := range service.Images {
			service.Images[i].ServiceApplicationID = service.ID
		}
		for i := range service.Links {
			service.Links[i].ServiceApplicationID = service.ID
		}

		// Now save the service with new images and links
		return tx.Save(service).Error
	})
}

// Delete soft deletes service application
func (r *ServiceApplicationRepository) Delete(id uint) error {
	return r.db.Delete(&models.ServiceApplication{}, id).Error
}
