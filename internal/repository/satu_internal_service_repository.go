package repository

import (
	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// ------------------------------ SatuInternalServiceRepository ------------------------------

// SatuInternalServiceRepositoryInterface defines satu internal service repository methods
type SatuInternalServiceRepositoryInterface interface {
	Create(service *models.SatuInternalService) error
	GetByID(id uint) (*models.SatuInternalService, error)
	GetAll(limit, offset int, category string) ([]*models.SatuInternalService, int64, error)
	GetAllWithoutPagination(category string) ([]*models.SatuInternalService, error)
	GetAllWithFilter(limit, offset int, category, title string) ([]*models.SatuInternalService, int64, error)
	GetServicesForHomePage(limit, offset int) ([]*models.SatuInternalService, int64, error)
	Update(service *models.SatuInternalService) error
	Delete(id uint) error
}

// SatuInternalServiceRepository implements SatuInternalServiceRepositoryInterface
type SatuInternalServiceRepository struct {
	db *gorm.DB
}

// NewSatuInternalServiceRepository creates a new satu internal service repository
func NewSatuInternalServiceRepository(db *gorm.DB) SatuInternalServiceRepositoryInterface {
	return &SatuInternalServiceRepository{db: db}
}

// Create creates a new satu internal service
func (r *SatuInternalServiceRepository) Create(service *models.SatuInternalService) error {
	return r.db.Create(service).Error
}

// GetByID gets satu internal service by ID
func (r *SatuInternalServiceRepository) GetByID(id uint) (*models.SatuInternalService, error) {
	var service models.SatuInternalService
	err := r.db.Where("id = ?", id).First(&service).Error
	if err != nil {
		return nil, err
	}
	return &service, nil
}

// GetAll gets all satu internal services with pagination and category filter
func (r *SatuInternalServiceRepository) GetAll(limit, offset int, category string) ([]*models.SatuInternalService, int64, error) {
	var services []*models.SatuInternalService
	var total int64

	// Build query with category filter if provided
	query := r.db.Model(&models.SatuInternalService{})

	if category != "" {
		query = query.Where("category = ?", category)
	}

	// Count total records with category filter
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results with category filter
	query = r.db

	if category != "" {
		query = query.Where("category = ?", category)
	}

	err := query.Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&services).Error

	return services, total, err
}

// GetAllWithoutPagination gets all satu internal services without pagination with category filter
func (r *SatuInternalServiceRepository) GetAllWithoutPagination(category string) ([]*models.SatuInternalService, error) {
	var services []*models.SatuInternalService
	query := r.db

	if category != "" {
		query = query.Where("category = ?", category)
	}

	err := query.Order("created_at DESC").Find(&services).Error
	return services, err
}

// GetAllWithFilter gets all satu internal services with pagination and filters
func (r *SatuInternalServiceRepository) GetAllWithFilter(limit, offset int, category, title string) ([]*models.SatuInternalService, int64, error) {
	var services []*models.SatuInternalService
	var total int64

	// Build query with filters
	query := r.db.Model(&models.SatuInternalService{})

	// Apply category filter if provided
	if category != "" {
		query = query.Where("category = ?", category)
	}

	// Apply title filter if provided
	if title != "" {
		query = query.Where("title ILIKE ?", "%"+title+"%")
	}

	// Count total records with filters
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results with filters
	query = r.db

	// Apply category filter if provided
	if category != "" {
		query = query.Where("category = ?", category)
	}

	// Apply title filter if provided
	if title != "" {
		query = query.Where("title ILIKE ?", "%"+title+"%")
	}

	err := query.Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&services).Error

	return services, total, err
}

// GetServicesForHomePage gets services marked for home page with pagination
func (r *SatuInternalServiceRepository) GetServicesForHomePage(limit, offset int) ([]*models.SatuInternalService, int64, error) {
	var services []*models.SatuInternalService
	var total int64

	// Count records marked for home page
	if err := r.db.Model(&models.SatuInternalService{}).Where("show_in_home_page = ?", true).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results marked for home page
	err := r.db.Where("show_in_home_page = ?", true).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&services).Error

	return services, total, err
}

// Update updates satu internal service
func (r *SatuInternalServiceRepository) Update(service *models.SatuInternalService) error {
	return r.db.Save(service).Error
}

// Delete deletes satu internal service (soft delete)
func (r *SatuInternalServiceRepository) Delete(id uint) error {
	return r.db.Delete(&models.SatuInternalService{}, id).Error
}
