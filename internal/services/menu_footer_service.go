package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ MenuFooter ------------------

// MenuFooterServiceInterface defines footer menu service methods
type MenuFooterServiceInterface interface {
	Create(menu *models.MenuFooter) error
	GetByID(id uint) (*models.MenuFooter, error)
	GetAll() ([]*models.MenuFooter, error)
	GetActive() ([]*models.MenuFooter, error)
	Update(menu *models.MenuFooter) error
	Delete(id uint) error
	Reorder(menus []models.MenuFooterReorderRequest) error
	TransformToClientResponse(menus []*models.MenuFooter) []models.MenuFooterClientResponse
	TransformToAdminResponse(menus []*models.MenuFooter) []models.MenuFooterAdminResponse
}

// MenuFooterService implements MenuFooterServiceInterface
type MenuFooterService struct {
	repo repository.MenuFooterRepositoryInterface
}

// NewMenuFooterService creates a new footer menu service
func NewMenuFooterService(repo repository.MenuFooterRepositoryInterface) MenuFooterServiceInterface {
	return &MenuFooterService{repo: repo}
}

func (s *MenuFooterService) Create(menu *models.MenuFooter) error        { return s.repo.Create(menu) }
func (s *MenuFooterService) GetByID(id uint) (*models.MenuFooter, error) { return s.repo.GetByID(id) }
func (s *MenuFooterService) GetAll() ([]*models.MenuFooter, error)       { return s.repo.GetAll() }
func (s *MenuFooterService) GetActive() ([]*models.MenuFooter, error)    { return s.repo.GetActive() }
func (s *MenuFooterService) Update(menu *models.MenuFooter) error        { return s.repo.Update(menu) }
func (s *MenuFooterService) Delete(id uint) error                        { return s.repo.Delete(id) }
func (s *MenuFooterService) Reorder(menus []models.MenuFooterReorderRequest) error {
	return s.repo.Reorder(menus)
}

func (s *MenuFooterService) TransformToClientResponse(menus []*models.MenuFooter) []models.MenuFooterClientResponse {
	var list []models.MenuFooterClientResponse
	for _, m := range menus {
		list = append(list, models.MenuFooterClientResponse{
			ID:       m.ID,
			Title:    m.Title,
			URL:      m.URL,
			Position: m.Position,
		})
	}
	return list
}

func (s *MenuFooterService) TransformToAdminResponse(menus []*models.MenuFooter) []models.MenuFooterAdminResponse {
	var list []models.MenuFooterAdminResponse
	for _, m := range menus {
		list = append(list, models.MenuFooterAdminResponse{
			ID:       m.ID,
			Title:    m.Title,
			URL:      m.URL,
			Position: m.Position,
			IsActive: m.IsActive,
		})
	}
	return list
}
