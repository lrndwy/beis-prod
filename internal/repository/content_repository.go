package repository

import (
	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// ServiceHoursRepositoryInterface defines service hours repository methods
type ServiceHoursRepositoryInterface interface {
	GetClientList(limit, offset int, title string) ([]*models.ServiceHours, int64, error)
	GetClientByID(id uint) (*models.ServiceHours, error)
	GetAdminList(limit, offset int, title string) ([]*models.ServiceHours, int64, error)
	GetAdminByID(id uint) (*models.ServiceHours, error)
	Update(serviceHours *models.ServiceHours) error
}

// ServiceHoursRepository implements ServiceHoursRepositoryInterface
type ServiceHoursRepository struct {
	db *gorm.DB
}

// NewServiceHoursRepository creates a new service hours repository
func NewServiceHoursRepository(db *gorm.DB) ServiceHoursRepositoryInterface {
	return &ServiceHoursRepository{db: db}
}

// GetClientList gets service hours for client with pagination and title filter
func (r *ServiceHoursRepository) GetClientList(limit, offset int, title string) ([]*models.ServiceHours, int64, error) {
	var serviceHours []*models.ServiceHours
	var total int64

	// Build query with title filter if provided
	query := r.db.Model(&models.ServiceHours{}).Where("is_active = ?", true)

	if title != "" {
		searchPattern := "%" + title + "%"
		query = query.Where("title ILIKE ?", searchPattern)
	}

	// Count active records with title filter
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get active paginated results with title filter
	query = r.db.Where("is_active = ?", true)

	if title != "" {
		searchPattern := "%" + title + "%"
		query = query.Where("title ILIKE ?", searchPattern)
	}

	err := query.Limit(limit).
		Offset(offset).
		Order("created_at ASC").
		Find(&serviceHours).Error

	return serviceHours, total, err
}

// GetClientByID gets service hours by ID for client
func (r *ServiceHoursRepository) GetClientByID(id uint) (*models.ServiceHours, error) {
	var serviceHours models.ServiceHours
	err := r.db.Where("id = ? AND is_active = ?", id, true).First(&serviceHours).Error
	if err != nil {
		return nil, err
	}
	return &serviceHours, nil
}

// GetAdminList gets all service hours for admin with pagination and title filter
func (r *ServiceHoursRepository) GetAdminList(limit, offset int, title string) ([]*models.ServiceHours, int64, error) {
	var serviceHours []*models.ServiceHours
	var total int64

	// Build query with title filter if provided
	query := r.db.Model(&models.ServiceHours{})

	if title != "" {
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
		Order("created_at ASC").
		Find(&serviceHours).Error

	return serviceHours, total, err
}

// GetAdminByID gets service hours by ID for admin
func (r *ServiceHoursRepository) GetAdminByID(id uint) (*models.ServiceHours, error) {
	var serviceHours models.ServiceHours
	err := r.db.Where("id = ?", id).First(&serviceHours).Error
	if err != nil {
		return nil, err
	}
	return &serviceHours, nil
}

// Update updates service hours
func (r *ServiceHoursRepository) Update(serviceHours *models.ServiceHours) error {
	return r.db.Save(serviceHours).Error
}

// ShortProfileRepositoryInterface defines short profile repository methods
type ShortProfileRepositoryInterface interface {
	Get() (*models.ShortProfile, error)
	Update(profile *models.ShortProfile) error
}

// ShortProfileRepository implements ShortProfileRepositoryInterface
type ShortProfileRepository struct {
	db *gorm.DB
}

// NewShortProfileRepository creates a new short profile repository
func NewShortProfileRepository(db *gorm.DB) ShortProfileRepositoryInterface {
	return &ShortProfileRepository{db: db}
}

// Get gets short profile
func (r *ShortProfileRepository) Get() (*models.ShortProfile, error) {
	var profile models.ShortProfile
	err := r.db.First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

// Update updates short profile
func (r *ShortProfileRepository) Update(profile *models.ShortProfile) error {
	return r.db.Save(profile).Error
}

// VisionMissionRepositoryInterface defines vision mission repository methods
type VisionMissionRepositoryInterface interface {
	Get() (*models.VisionMission, error)
	Update(profile *models.VisionMission) error
}

// VisionMissionRepository implements VisionMissionRepositoryInterface
type VisionMissionRepository struct {
	db *gorm.DB
}

// NewVisionMissionRepository creates a new vision mission repository
func NewVisionMissionRepository(db *gorm.DB) VisionMissionRepositoryInterface {
	return &VisionMissionRepository{db: db}
}

// Get gets vision mission
func (r *VisionMissionRepository) Get() (*models.VisionMission, error) {
	var profile models.VisionMission
	err := r.db.First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

// Update updates vision mission
func (r *VisionMissionRepository) Update(profile *models.VisionMission) error {
	return r.db.Save(profile).Error
}

// WorkingAreaRepositoryInterface defines working area repository methods
type WorkingAreaRepositoryInterface interface {
	Get() (*models.WorkingArea, error)
	Update(area *models.WorkingArea) error
}

// WorkingAreaRepository implements WorkingAreaRepositoryInterface
type WorkingAreaRepository struct {
	db *gorm.DB
}

// NewWorkingAreaRepository creates a new working area repository
func NewWorkingAreaRepository(db *gorm.DB) WorkingAreaRepositoryInterface {
	return &WorkingAreaRepository{db: db}
}

// Get gets working area
func (r *WorkingAreaRepository) Get() (*models.WorkingArea, error) {
	var area models.WorkingArea
	err := r.db.First(&area).Error
	if err != nil {
		return nil, err
	}
	return &area, nil
}

// Update updates working area
func (r *WorkingAreaRepository) Update(area *models.WorkingArea) error {
	return r.db.Save(area).Error
}

// PageSectionRepositoryInterface defines page section repository methods
type PageSectionRepositoryInterface interface {
	GetAll() ([]*models.PageSection, error)
	GetByID(id uint) (*models.PageSection, error)
	Update(section *models.PageSection) error
}

// PageSectionRepository implements PageSectionRepositoryInterface
type PageSectionRepository struct {
	db *gorm.DB
}

// NewPageSectionRepository creates a new page section repository
func NewPageSectionRepository(db *gorm.DB) PageSectionRepositoryInterface {
	return &PageSectionRepository{db: db}
}

// GetAll gets all page sections
func (r *PageSectionRepository) GetAll() ([]*models.PageSection, error) {
	var sections []*models.PageSection
	err := r.db.Order("created_at ASC").Find(&sections).Error
	return sections, err
}

// GetByID gets page section by ID
func (r *PageSectionRepository) GetByID(id uint) (*models.PageSection, error) {
	var section models.PageSection
	err := r.db.Where("id = ?", id).First(&section).Error
	if err != nil {
		return nil, err
	}
	return &section, nil
}

// Update updates page section
func (r *PageSectionRepository) Update(section *models.PageSection) error {
	return r.db.Save(section).Error
}
