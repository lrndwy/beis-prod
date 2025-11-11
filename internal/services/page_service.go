package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ Page ------------------

// PageServiceInterface defines pages service methods
type PageServiceInterface interface {
	GetAll() ([]*models.Page, error)
	GetByID(id uint) (*models.Page, error)
	Update(page *models.Page) error
	TransformToResponse(pages []*models.Page) []models.PageResponse
}

// PageService implements PageServiceInterface
type PageService struct {
	repo repository.PageRepositoryInterface
}

// NewPageService creates a new pages service
func NewPageService(repo repository.PageRepositoryInterface) PageServiceInterface {
	return &PageService{repo: repo}
}

func (s *PageService) GetAll() ([]*models.Page, error)       { return s.repo.GetAll() }
func (s *PageService) GetByID(id uint) (*models.Page, error) { return s.repo.GetByID(id) }
func (s *PageService) Update(page *models.Page) error        { return s.repo.Update(page) }

func (s *PageService) TransformToResponse(pages []*models.Page) []models.PageResponse {
	var list []models.PageResponse
	for _, p := range pages {
		list = append(list, models.PageResponse{
			ID:        p.ID,
			PageTitle: p.PageTitle,
			PageType:  p.PageType,
			Content:   p.Content,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		})
	}
	return list
}
