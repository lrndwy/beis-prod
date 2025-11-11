package repository

import (
	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// ImmigrationRegulationRepositoryInterface defines immigration regulation repository methods
type ImmigrationRegulationRepositoryInterface interface {
	Create(regulation *models.ImmigrationRegulation) error
	GetByID(id uint) (*models.ImmigrationRegulation, error)
	GetAll(limit, offset int, category string) ([]*models.ImmigrationRegulation, int64, error)
	GetActive(limit, offset int, category string) ([]*models.ImmigrationRegulation, int64, error)
	Update(regulation *models.ImmigrationRegulation) error
	Delete(id uint) error
}

// ImmigrationRegulationRepository implements ImmigrationRegulationRepositoryInterface
type ImmigrationRegulationRepository struct {
	db *gorm.DB
}

// NewImmigrationRegulationRepository creates a new immigration regulation repository
func NewImmigrationRegulationRepository(db *gorm.DB) ImmigrationRegulationRepositoryInterface {
	return &ImmigrationRegulationRepository{db: db}
}

// Create creates a new immigration regulation
func (r *ImmigrationRegulationRepository) Create(regulation *models.ImmigrationRegulation) error {
	return r.db.Create(regulation).Error
}

// GetByID gets immigration regulation by ID
func (r *ImmigrationRegulationRepository) GetByID(id uint) (*models.ImmigrationRegulation, error) {
	var regulation models.ImmigrationRegulation
	err := r.db.Where("id = ?", id).First(&regulation).Error
	if err != nil {
		return nil, err
	}
	return &regulation, nil
}

// GetAll gets all immigration regulations with pagination and category filter
func (r *ImmigrationRegulationRepository) GetAll(limit, offset int, category string) ([]*models.ImmigrationRegulation, int64, error) {
	var regulations []*models.ImmigrationRegulation
	var total int64

	// Build query with category filter if provided
	query := r.db.Model(&models.ImmigrationRegulation{})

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
		Order("publish_date DESC").
		Find(&regulations).Error

	return regulations, total, err
}

// GetActive gets active immigration regulations with pagination and category filter
func (r *ImmigrationRegulationRepository) GetActive(limit, offset int, category string) ([]*models.ImmigrationRegulation, int64, error) {
	var regulations []*models.ImmigrationRegulation
	var total int64

	// Build query with category filter if provided
	query := r.db.Model(&models.ImmigrationRegulation{}).Where("is_active = ?", true)

	if category != "" {
		query = query.Where("category = ?", category)
	}

	// Count active records with category filter
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get active paginated results with category filter
	query = r.db.Where("is_active = ?", true)

	if category != "" {
		query = query.Where("category = ?", category)
	}

	err := query.Limit(limit).
		Offset(offset).
		Order("publish_date DESC").
		Find(&regulations).Error

	return regulations, total, err
}

// Update updates immigration regulation
func (r *ImmigrationRegulationRepository) Update(regulation *models.ImmigrationRegulation) error {
	return r.db.Save(regulation).Error
}

// Delete deletes immigration regulation (soft delete)
func (r *ImmigrationRegulationRepository) Delete(id uint) error {
	return r.db.Delete(&models.ImmigrationRegulation{}, id).Error
}

// ImmigrationLawsChapterRepositoryInterface defines immigration laws chapter repository methods
type ImmigrationLawsChapterRepositoryInterface interface {
	Create(chapter *models.ImmigrationLawsChapter) error
	GetByID(id uint) (*models.ImmigrationLawsChapter, error)
	GetAll(limit, offset int) ([]*models.ImmigrationLawsChapter, int64, error)
	Update(chapter *models.ImmigrationLawsChapter) error
	Delete(id uint) error
}

// ImmigrationLawsChapterRepository implements ImmigrationLawsChapterRepositoryInterface
type ImmigrationLawsChapterRepository struct {
	db *gorm.DB
}

// NewImmigrationLawsChapterRepository creates a new immigration laws chapter repository
func NewImmigrationLawsChapterRepository(db *gorm.DB) ImmigrationLawsChapterRepositoryInterface {
	return &ImmigrationLawsChapterRepository{db: db}
}

// Create creates a new immigration laws chapter
func (r *ImmigrationLawsChapterRepository) Create(chapter *models.ImmigrationLawsChapter) error {
	return r.db.Create(chapter).Error
}

// GetByID gets immigration laws chapter by ID
func (r *ImmigrationLawsChapterRepository) GetByID(id uint) (*models.ImmigrationLawsChapter, error) {
	var chapter models.ImmigrationLawsChapter
	err := r.db.Where("id = ?", id).First(&chapter).Error
	if err != nil {
		return nil, err
	}
	return &chapter, nil
}

// GetAll gets all immigration laws chapters with pagination
func (r *ImmigrationLawsChapterRepository) GetAll(limit, offset int) ([]*models.ImmigrationLawsChapter, int64, error) {
	var chapters []*models.ImmigrationLawsChapter
	var total int64

	// Count total records
	if err := r.db.Model(&models.ImmigrationLawsChapter{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	err := r.db.Limit(limit).
		Offset(offset).
		Order("created_at ASC").
		Find(&chapters).Error

	return chapters, total, err
}

// Update updates immigration laws chapter
func (r *ImmigrationLawsChapterRepository) Update(chapter *models.ImmigrationLawsChapter) error {
	return r.db.Save(chapter).Error
}

// Delete deletes immigration laws chapter (soft delete)
func (r *ImmigrationLawsChapterRepository) Delete(id uint) error {
	return r.db.Delete(&models.ImmigrationLawsChapter{}, id).Error
}

// ImmigrationLawsRepositoryInterface defines immigration laws repository methods
type ImmigrationLawsRepositoryInterface interface {
	Create(law *models.ImmigrationLaws) error
	GetByID(id uint) (*models.ImmigrationLaws, error)
	GetAll(limit, offset int, chapterID uint) ([]*models.ImmigrationLaws, int64, error)
	GetByChapterID(chapterID uint) ([]*models.ImmigrationLaws, error)
	Update(law *models.ImmigrationLaws) error
	Delete(id uint) error
}

// ImmigrationLawsRepository implements ImmigrationLawsRepositoryInterface
type ImmigrationLawsRepository struct {
	db *gorm.DB
}

// NewImmigrationLawsRepository creates a new immigration laws repository
func NewImmigrationLawsRepository(db *gorm.DB) ImmigrationLawsRepositoryInterface {
	return &ImmigrationLawsRepository{db: db}
}

// Create creates a new immigration law
func (r *ImmigrationLawsRepository) Create(law *models.ImmigrationLaws) error {
	return r.db.Create(law).Error
}

// GetByID gets immigration law by ID
func (r *ImmigrationLawsRepository) GetByID(id uint) (*models.ImmigrationLaws, error) {
	var law models.ImmigrationLaws
	err := r.db.Where("id = ?", id).First(&law).Error
	if err != nil {
		return nil, err
	}
	return &law, nil
}

// GetAll gets all immigration laws with pagination and chapter filter
func (r *ImmigrationLawsRepository) GetAll(limit, offset int, chapterID uint) ([]*models.ImmigrationLaws, int64, error) {
	var laws []*models.ImmigrationLaws
	var total int64

	// Build query with chapter filter if provided
	query := r.db.Model(&models.ImmigrationLaws{})

	if chapterID > 0 {
		query = query.Where("immigration_laws_chapter_id = ?", chapterID)
	}

	// Count total records with chapter filter
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results with chapter filter
	query = r.db

	if chapterID > 0 {
		query = query.Where("immigration_laws_chapter_id = ?", chapterID)
	}

	err := query.
		Limit(limit).
		Offset(offset).
		Order("created_at ASC").
		Find(&laws).Error

	return laws, total, err
}

// GetByChapterID gets immigration laws by chapter ID
func (r *ImmigrationLawsRepository) GetByChapterID(chapterID uint) ([]*models.ImmigrationLaws, error) {
	var laws []*models.ImmigrationLaws
	err := r.db.
		Where("immigration_laws_chapter_id = ?", chapterID).
		Order("created_at ASC").
		Find(&laws).Error
	return laws, err
}

// Update updates immigration law
func (r *ImmigrationLawsRepository) Update(law *models.ImmigrationLaws) error {
	return r.db.Save(law).Error
}

// Delete deletes immigration law (soft delete)
func (r *ImmigrationLawsRepository) Delete(id uint) error {
	return r.db.Delete(&models.ImmigrationLaws{}, id).Error
}

// ImmigrationLawsPdfRepositoryInterface defines immigration laws PDF repository methods
type ImmigrationLawsPdfRepositoryInterface interface {
	Get() (*models.ImmigrationLawsPdf, error)
	GetOrCreate() (*models.ImmigrationLawsPdf, error)
	Update(pdf *models.ImmigrationLawsPdf) error
}

// ImmigrationLawsPdfRepository implements ImmigrationLawsPdfRepositoryInterface
type ImmigrationLawsPdfRepository struct {
	db *gorm.DB
}

// NewImmigrationLawsPdfRepository creates a new immigration laws PDF repository
func NewImmigrationLawsPdfRepository(db *gorm.DB) ImmigrationLawsPdfRepositoryInterface {
	return &ImmigrationLawsPdfRepository{db: db}
}

// Get gets immigration laws PDF
func (r *ImmigrationLawsPdfRepository) Get() (*models.ImmigrationLawsPdf, error) {
	var pdf models.ImmigrationLawsPdf
	err := r.db.First(&pdf).Error
	if err != nil {
		return nil, err
	}
	return &pdf, nil
}

// GetOrCreate gets existing immigration laws PDF or creates one with ID 1
func (r *ImmigrationLawsPdfRepository) GetOrCreate() (*models.ImmigrationLawsPdf, error) {
	var pdf models.ImmigrationLawsPdf
	err := r.db.First(&pdf).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Create default PDF with ID 1
			pdf = models.ImmigrationLawsPdf{
				ID:      1,
				PdfFile: "",
			}
			if createErr := r.db.Create(&pdf).Error; createErr != nil {
				return nil, createErr
			}
		} else {
			return nil, err
		}
	}
	return &pdf, nil
}

// Update updates immigration laws PDF
func (r *ImmigrationLawsPdfRepository) Update(pdf *models.ImmigrationLawsPdf) error {
	return r.db.Save(pdf).Error
}
