package repository

import (
	"backend-go-chi/internal/models"
	"log"

	"gorm.io/gorm"
)

// ----------------------------------------- PublicService --------------------------------

// PublicServiceRepositoryInterface defines public service repository methods
type PublicServiceRepositoryInterface interface {
	Create(service *models.PublicService) error
	GetByID(id uint) (*models.PublicService, error)
	GetAll(limit, offset int, category, search string) ([]*models.PublicService, int64, error)
	Update(service *models.PublicService) error
	Delete(id uint) error
	GetPublished(limit, offset int, category string) ([]*models.PublicService, int64, error)
	GetAllPublished(category string) ([]*models.PublicService, error)
}

// PublicServiceRepository implements PublicServiceRepositoryInterface
type PublicServiceRepository struct {
	db *gorm.DB
}

// NewPublicServiceRepository creates a new public service repository
func NewPublicServiceRepository(db *gorm.DB) PublicServiceRepositoryInterface {
	return &PublicServiceRepository{db: db}
}

// Create creates a new public service
func (r *PublicServiceRepository) Create(service *models.PublicService) error {
	log.Printf("[PublicServiceRepository.Create] About to insert into database: Title='%s', Category='%s', SubCategory='%s', IsPublished=%t, Slug='%s'",
		service.Title, service.Category, service.SubCategory, service.IsPublished, service.Slug)

	err := r.db.Create(service).Error
	if err != nil {
		log.Printf("[PublicServiceRepository.Create] ERROR: Database operation failed: %v", err)
		return err
	}

	log.Printf("[PublicServiceRepository.Create] Successfully inserted record with ID: %d", service.ID)
	return nil
}

// GetByID gets public service by ID
func (r *PublicServiceRepository) GetByID(id uint) (*models.PublicService, error) {
	var service models.PublicService
	err := r.db.Where("id = ?", id).First(&service).Error
	if err != nil {
		return nil, err
	}
	return &service, nil
}

// GetAll gets all public services with filters and pagination
func (r *PublicServiceRepository) GetAll(limit, offset int, category, search string) ([]*models.PublicService, int64, error) {
	var services []*models.PublicService
	var total int64

	// Build query
	query := r.db.Model(&models.PublicService{})

	// Apply category filter if provided
	if category != "" {
		query = query.Where("category = ?", category)
	}

	// Apply search filter if provided
	if search != "" {
		query = query.Where("title ILIKE ?", "%"+search+"%")
	}

	// Count total records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	err := query.Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&services).Error

	return services, total, err
}

// Update updates public service
func (r *PublicServiceRepository) Update(service *models.PublicService) error {
	return r.db.Save(service).Error
}

// Delete deletes public service (soft delete with cascade)
func (r *PublicServiceRepository) Delete(id uint) error {
	return r.db.Delete(&models.PublicService{}, id).Error
}

// GetPublished gets only published services for client
func (r *PublicServiceRepository) GetPublished(limit, offset int, category string) ([]*models.PublicService, int64, error) {
	var services []*models.PublicService
	var total int64

	// Build query
	query := r.db.Model(&models.PublicService{}).Where("is_published = ?", true)

	// Apply category filter if provided
	if category != "" {
		query = query.Where("category = ?", category)
	}

	// Count total records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	err := query.Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&services).Error

	return services, total, err
}

// GetAllPublished gets all published services without pagination
func (r *PublicServiceRepository) GetAllPublished(category string) ([]*models.PublicService, error) {
	var services []*models.PublicService

	// Build query
	query := r.db.Where("is_published = ?", true)

	// Apply category filter if provided
	if category != "" {
		query = query.Where("category = ?", category)
	}

	// Get all results without pagination
	err := query.Order("created_at DESC").Find(&services).Error

	return services, err
}

// ----------------------------------------- PublicServiceSection --------------------------------

// PublicServiceSectionRepositoryInterface defines public service section repository methods
type PublicServiceSectionRepositoryInterface interface {
	Create(section *models.PublicServiceSection) error
	GetByID(id uint) (*models.PublicServiceSection, error)
	GetByParentID(parentID uint) ([]*models.PublicServiceSection, error)
	Update(section *models.PublicServiceSection) error
	Delete(id uint) error
}

// PublicServiceSectionRepository implements PublicServiceSectionRepositoryInterface
type PublicServiceSectionRepository struct {
	db *gorm.DB
}

// NewPublicServiceSectionRepository creates a new public service section repository
func NewPublicServiceSectionRepository(db *gorm.DB) PublicServiceSectionRepositoryInterface {
	return &PublicServiceSectionRepository{db: db}
}

// Create creates a new public service section
func (r *PublicServiceSectionRepository) Create(section *models.PublicServiceSection) error {
	return r.db.Create(section).Error
}

// GetByID gets public service section by ID
func (r *PublicServiceSectionRepository) GetByID(id uint) (*models.PublicServiceSection, error) {
	var section models.PublicServiceSection
	err := r.db.Where("id = ?", id).First(&section).Error
	if err != nil {
		return nil, err
	}
	return &section, nil
}

// GetByParentID gets all sections for a service ordered by order_index
func (r *PublicServiceSectionRepository) GetByParentID(parentID uint) ([]*models.PublicServiceSection, error) {
	var sections []*models.PublicServiceSection
	err := r.db.Where("parent_id = ?", parentID).
		Order("order_index ASC").
		Find(&sections).Error
	return sections, err
}

// Update updates public service section
func (r *PublicServiceSectionRepository) Update(section *models.PublicServiceSection) error {
	return r.db.Save(section).Error
}

// Delete deletes public service section (soft delete)
func (r *PublicServiceSectionRepository) Delete(id uint) error {
	return r.db.Delete(&models.PublicServiceSection{}, id).Error
}
