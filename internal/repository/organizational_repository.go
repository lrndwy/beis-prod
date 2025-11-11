package repository

import (
	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// OrganizationalStructureImageRepositoryInterface defines organizational structure image repository methods
type OrganizationalStructureImageRepositoryInterface interface {
	Get() (*models.OrganizationalStructureImage, error)
	Update(image *models.OrganizationalStructureImage) error
}

// OrganizationalStructureImageRepository implements OrganizationalStructureImageRepositoryInterface
type OrganizationalStructureImageRepository struct {
	db *gorm.DB
}

// NewOrganizationalStructureImageRepository creates a new organizational structure image repository
func NewOrganizationalStructureImageRepository(db *gorm.DB) OrganizationalStructureImageRepositoryInterface {
	return &OrganizationalStructureImageRepository{db: db}
}

// Get gets organizational structure image
func (r *OrganizationalStructureImageRepository) Get() (*models.OrganizationalStructureImage, error) {
	var image models.OrganizationalStructureImage
	err := r.db.First(&image).Error
	if err != nil {
		return nil, err
	}
	return &image, nil
}

// Update updates organizational structure image
func (r *OrganizationalStructureImageRepository) Update(image *models.OrganizationalStructureImage) error {
	return r.db.Save(image).Error
}

// OrganizationalStructureRepositoryInterface defines organizational structure repository methods
type OrganizationalStructureRepositoryInterface interface {
	GetAll() ([]*models.OrganizationalStructure, error)
	GetByID(id uint) (*models.OrganizationalStructure, error)
	Update(id uint, structure *models.OrganizationalStructure) (*models.OrganizationalStructure, error)
}

// OrganizationalStructureRepository implements OrganizationalStructureRepositoryInterface
type OrganizationalStructureRepository struct {
	db *gorm.DB
}

// NewOrganizationalStructureRepository creates a new organizational structure repository
func NewOrganizationalStructureRepository(db *gorm.DB) OrganizationalStructureRepositoryInterface {
	return &OrganizationalStructureRepository{db: db}
}

// GetAll gets all organizational structures
func (r *OrganizationalStructureRepository) GetAll() ([]*models.OrganizationalStructure, error) {
	var structures []*models.OrganizationalStructure
	err := r.db.Order("is_head_division DESC, division ASC, position ASC").Find(&structures).Error
	return structures, err
}

// GetByID gets organizational structure by ID
func (r *OrganizationalStructureRepository) GetByID(id uint) (*models.OrganizationalStructure, error) {
	var structure models.OrganizationalStructure
	err := r.db.Where("id = ?", id).First(&structure).Error
	if err != nil {
		return nil, err
	}
	return &structure, nil
}

// Update updates organizational structure
func (r *OrganizationalStructureRepository) Update(id uint, structure *models.OrganizationalStructure) (*models.OrganizationalStructure, error) {
	// Get existing record first
	var existingStructure models.OrganizationalStructure
	if err := r.db.Where("id = ?", id).First(&existingStructure).Error; err != nil {
		return nil, err
	}

	// Update fields
	existingStructure.Title = structure.Title
	existingStructure.Name = structure.Name
	existingStructure.Division = structure.Division
	existingStructure.Position = structure.Position
	existingStructure.NIP = structure.NIP
	existingStructure.ImageURL = structure.ImageURL
	existingStructure.Description = structure.Description
	existingStructure.IsActive = structure.IsActive
	existingStructure.IsHeadDivision = structure.IsHeadDivision

	// Save changes
	if err := r.db.Save(&existingStructure).Error; err != nil {
		return nil, err
	}

	return &existingStructure, nil
}
