package repository

import (
	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// PageRepositoryInterface defines page repository methods
type PageRepositoryInterface interface {
	GetAll() ([]*models.Page, error)
	GetByID(id uint) (*models.Page, error)
	Update(page *models.Page) error
}

// PageRepository implements PageRepositoryInterface
type PageRepository struct {
	db *gorm.DB
}

// NewPageRepository creates a new page repository
func NewPageRepository(db *gorm.DB) PageRepositoryInterface {
	return &PageRepository{db: db}
}

// GetAll gets all pages
func (r *PageRepository) GetAll() ([]*models.Page, error) {
	var pages []*models.Page
	err := r.db.Order("page_title ASC").Find(&pages).Error
	return pages, err
}

// GetByID gets page by ID
func (r *PageRepository) GetByID(id uint) (*models.Page, error) {
	var page models.Page
	err := r.db.Where("id = ?", id).First(&page).Error
	if err != nil {
		return nil, err
	}
	return &page, nil
}

// Update updates page
func (r *PageRepository) Update(page *models.Page) error {
	return r.db.Save(page).Error
}
