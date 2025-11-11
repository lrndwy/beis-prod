package repository

import (
	"fmt"

	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// PressReleaseRepositoryInterface defines press release repository methods
type PressReleaseRepositoryInterface interface {
	Create(pressRelease *models.PressRelease) error
	GetByID(id uint) (*models.PressRelease, error)
	GetAll(limit, offset int, title string) ([]*models.PressRelease, int64, error)
	GetActive(limit, offset int, title string) ([]*models.PressRelease, int64, error)
	GetActiveByCategory(categorySlug string, limit, offset int, title string) ([]*models.PressRelease, int64, error)
	Update(pressRelease *models.PressRelease) error
	Delete(id uint) error
}

// PressReleaseRepository implements PressReleaseRepositoryInterface
type PressReleaseRepository struct {
	db *gorm.DB
}

// NewPressReleaseRepository creates a new press release repository
func NewPressReleaseRepository(db *gorm.DB) PressReleaseRepositoryInterface {
	return &PressReleaseRepository{db: db}
}

// Create creates a new press release
func (r *PressReleaseRepository) Create(pressRelease *models.PressRelease) error {
	return r.db.Create(pressRelease).Error
}

// GetByID gets press release by ID
func (r *PressReleaseRepository) GetByID(id uint) (*models.PressRelease, error) {
	var pressRelease models.PressRelease
	err := r.db.Preload("NewsCategory").Where("id = ?", id).First(&pressRelease).Error
	if err != nil {
		return nil, err
	}
	return &pressRelease, nil
}

// GetAll gets all press releases with pagination and title filter
func (r *PressReleaseRepository) GetAll(limit, offset int, title string) ([]*models.PressRelease, int64, error) {
	var pressReleases []*models.PressRelease
	var total int64

	// Build query with title filter if provided
	query := r.db.Model(&models.PressRelease{})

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

	err := query.Preload("NewsCategory").
		Limit(limit).
		Offset(offset).
		Order("created_date DESC").
		Find(&pressReleases).Error

	return pressReleases, total, err
}

// GetActive gets active press releases with pagination and title filter
func (r *PressReleaseRepository) GetActive(limit, offset int, title string) ([]*models.PressRelease, int64, error) {
	var pressReleases []*models.PressRelease
	var total int64

	// Build query with title filter if provided
	query := r.db.Model(&models.PressRelease{}).Where("is_publish = ?", true)

	if title != "" {
		searchPattern := "%" + title + "%"
		query = query.Where("title ILIKE ?", searchPattern)
	}

	// Count active records with title filter
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get active paginated results with title filter
	query = r.db.Where("is_publish = ?", true)

	if title != "" {
		searchPattern := "%" + title + "%"
		query = query.Where("title ILIKE ?", searchPattern)
	}

	err := query.Preload("NewsCategory").
		Limit(limit).
		Offset(offset).
		Order("publish_date DESC").
		Find(&pressReleases).Error

	return pressReleases, total, err
}

// GetActiveByCategory gets active press releases by category with pagination and title filter
func (r *PressReleaseRepository) GetActiveByCategory(categorySlug string, limit, offset int, title string) ([]*models.PressRelease, int64, error) {
	var pressReleases []*models.PressRelease
	var total int64

	// Debug: Check press releases with their category info
	var debugPressReleases []models.PressRelease
	r.db.Preload("NewsCategory").Where("is_publish = ?", true).Find(&debugPressReleases)

	// Try to find by slug first, then by name (case insensitive)
	whereClause := "press_conferences.is_publish = ? AND (LOWER(news_categories.slug) = LOWER(?) OR LOWER(news_categories.name) = LOWER(?))"

	// Add title search to where clause if provided
	if title != "" {
		whereClause += " AND press_conferences.title ILIKE ?"
	}

	// Count active records by category
	countQuery := r.db.Model(&models.PressRelease{}).
		Joins("JOIN news_categories ON press_conferences.news_category_id = news_categories.id").
		Where(whereClause, true, categorySlug, categorySlug)

	if title != "" {
		searchPattern := "%" + title + "%"
		countQuery = countQuery.Where("press_conferences.title ILIKE ?", searchPattern)
	}

	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get active paginated results by category with news category joined
	query := r.db.Preload("NewsCategory").
		Joins("JOIN news_categories ON press_conferences.news_category_id = news_categories.id").
		Where(whereClause, true, categorySlug, categorySlug)

	if title != "" {
		searchPattern := "%" + title + "%"
		query = query.Where("press_conferences.title ILIKE ?", searchPattern)
	}

	err := query.Limit(limit).
		Offset(offset).
		Order("press_conferences.publish_date DESC").
		Find(&pressReleases).Error

	return pressReleases, total, err
}

// Update updates press release
func (r *PressReleaseRepository) Update(pressRelease *models.PressRelease) error {
	fmt.Printf("DEBUG: Repository Update - Before save NewsCategoryID: %d\n", pressRelease.NewsCategoryID)

	// Check if the category exists
	var categoryCheck models.NewsCategory
	if err := r.db.Where("id = ?", pressRelease.NewsCategoryID).First(&categoryCheck).Error; err != nil {
		fmt.Printf("DEBUG: Repository Update - Category ID %d NOT FOUND: %v\n", pressRelease.NewsCategoryID, err)
		return fmt.Errorf("news category with ID %d not found: %v", pressRelease.NewsCategoryID, err)
	}
	fmt.Printf("DEBUG: Repository Update - Category ID %d EXISTS: %s\n", pressRelease.NewsCategoryID, categoryCheck.Name)

	// Try direct SQL update to bypass any GORM issues
	rawSQL := `UPDATE press_conferences SET
		news_category_id = ?,
		title = ?,
		slug = ?,
		content = ?,
		file_name = ?,
		file_url = ?,
		file_path = ?,
		is_publish = ?,
		publish_date = ?,
		updated_date = ?,
		updated_by = ?,
		image_url = ?,
		updated_at = ?
		WHERE id = ?`

	result := r.db.Exec(rawSQL,
		pressRelease.NewsCategoryID,
		pressRelease.Title,
		pressRelease.Slug,
		pressRelease.Content,
		pressRelease.FileName,
		pressRelease.FileURL,
		pressRelease.FilePath,
		pressRelease.IsPublish,
		pressRelease.PublishDate,
		pressRelease.UpdatedDate,
		pressRelease.UpdatedBy,
		pressRelease.ImageURL,
		pressRelease.UpdatedAt,
		pressRelease.ID,
	)

	fmt.Printf("DEBUG: Repository Update - Raw SQL RowsAffected: %d, Error: %v\n", result.RowsAffected, result.Error)

	// Verify the update by reading back from database
	var checkRelease models.PressRelease
	if err := r.db.Where("id = ?", pressRelease.ID).First(&checkRelease).Error; err == nil {
		fmt.Printf("DEBUG: Repository Update - After save, DB NewsCategoryID: %d\n", checkRelease.NewsCategoryID)
	}

	return result.Error
}

// Delete soft deletes press release
func (r *PressReleaseRepository) Delete(id uint) error {
	return r.db.Delete(&models.PressRelease{}, id).Error
}
