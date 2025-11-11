package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ ImmigrationLawsChapter ------------------

// ImmigrationLawsChapterServiceInterface defines immigration laws chapter service methods
type ImmigrationLawsChapterServiceInterface interface {
	CreateChapter(chapter *models.ImmigrationLawsChapter) error
	GetChapterByID(id uint) (*models.ImmigrationLawsChapter, error)
	GetAllChapters(page, limit int) ([]*models.ImmigrationLawsChapter, int64, error)
	UpdateChapter(chapter *models.ImmigrationLawsChapter) error
	DeleteChapter(id uint) error
	TransformToChapterResponse(chapters []*models.ImmigrationLawsChapter) []models.ImmigrationLawsChapterResponse
}

// ImmigrationLawsChapterService implements ImmigrationLawsChapterServiceInterface
type ImmigrationLawsChapterService struct {
	repo repository.ImmigrationLawsChapterRepositoryInterface
}

// NewImmigrationLawsChapterService creates a new immigration laws chapter service
func NewImmigrationLawsChapterService(repo repository.ImmigrationLawsChapterRepositoryInterface) ImmigrationLawsChapterServiceInterface {
	return &ImmigrationLawsChapterService{repo: repo}
}

// CreateChapter creates a new immigration laws chapter
func (s *ImmigrationLawsChapterService) CreateChapter(chapter *models.ImmigrationLawsChapter) error {
	return s.repo.Create(chapter)
}

// GetChapterByID gets immigration laws chapter by ID
func (s *ImmigrationLawsChapterService) GetChapterByID(id uint) (*models.ImmigrationLawsChapter, error) {
	return s.repo.GetByID(id)
}

// GetAllChapters gets all immigration laws chapters with pagination
func (s *ImmigrationLawsChapterService) GetAllChapters(page, limit int) ([]*models.ImmigrationLawsChapter, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAll(limit, offset)
}

// UpdateChapter updates immigration laws chapter
func (s *ImmigrationLawsChapterService) UpdateChapter(chapter *models.ImmigrationLawsChapter) error {
	return s.repo.Update(chapter)
}

// DeleteChapter deletes immigration laws chapter
func (s *ImmigrationLawsChapterService) DeleteChapter(id uint) error {
	return s.repo.Delete(id)
}

// TransformToChapterResponse transforms immigration laws chapters to response format
func (s *ImmigrationLawsChapterService) TransformToChapterResponse(chapters []*models.ImmigrationLawsChapter) []models.ImmigrationLawsChapterResponse {
	var responses []models.ImmigrationLawsChapterResponse
	for _, chapter := range chapters {
		response := models.ImmigrationLawsChapterResponse{
			ID:        chapter.ID,
			Title:     chapter.Title,
			CreatedAt: chapter.CreatedAt,
			UpdatedAt: chapter.UpdatedAt,
		}
		responses = append(responses, response)
	}
	return responses
}
