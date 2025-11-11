package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ History ------------------

// HistoryServiceInterface defines history service methods
type HistoryServiceInterface interface {
	Create(item *models.History) error
	GetByID(id uint) (*models.History, error)
	GetAllWithPagination(page int, limit int) ([]*models.History, int64, error)
	Update(item *models.History) error
	Delete(id uint) error
	TransformToResponse(items []*models.History) []models.HistoryResponse
}

// HistoryService implements HistoryServiceInterface
type HistoryService struct {
	repo repository.HistoryRepositoryInterface
}

// NewHistoryService creates a new history service
func NewHistoryService(repo repository.HistoryRepositoryInterface) HistoryServiceInterface {
	return &HistoryService{repo: repo}
}

func (s *HistoryService) Create(item *models.History) error        { return s.repo.Create(item) }
func (s *HistoryService) GetByID(id uint) (*models.History, error) { return s.repo.GetByID(id) }
func (s *HistoryService) GetAllWithPagination(page int, limit int) ([]*models.History, int64, error) {
	return s.repo.GetAllWithPagination(page, limit)
}
func (s *HistoryService) Update(item *models.History) error { return s.repo.Update(item) }
func (s *HistoryService) Delete(id uint) error              { return s.repo.Delete(id) }

func (s *HistoryService) TransformToResponse(items []*models.History) []models.HistoryResponse {
	var list []models.HistoryResponse
	for _, it := range items {
		list = append(list, models.HistoryResponse{
			ID:            it.ID,
			Title:         it.Title,
			TimelineTitle: it.TimelineTitle,
			Content:       it.Content,
			CreatedAt:     it.CreatedAt,
			UpdatedAt:     it.UpdatedAt,
		})
	}
	return list
}
