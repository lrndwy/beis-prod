package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ MenuLink ------------------

// MenuLinkServiceInterface defines footer links service methods
type MenuLinkServiceInterface interface {
	Create(link *models.MenuLink) error
	GetByID(id uint) (*models.MenuLink, error)
	GetAll() ([]*models.MenuLink, error)
	GetActive() ([]*models.MenuLink, error)
	Update(link *models.MenuLink) error
	Delete(id uint) error
	Reorder(links []models.MenuLinkReorderRequest) error
	TransformToClientResponse(links []*models.MenuLink) []models.MenuLinkClientResponse
	TransformToAdminResponse(links []*models.MenuLink) []models.MenuLinkAdminResponse
}

// MenuLinkService implements MenuLinkServiceInterface
type MenuLinkService struct {
	repo repository.MenuLinkRepositoryInterface
}

// NewMenuLinkService creates a new footer links service
func NewMenuLinkService(repo repository.MenuLinkRepositoryInterface) MenuLinkServiceInterface {
	return &MenuLinkService{repo: repo}
}

func (s *MenuLinkService) Create(link *models.MenuLink) error        { return s.repo.Create(link) }
func (s *MenuLinkService) GetByID(id uint) (*models.MenuLink, error) { return s.repo.GetByID(id) }
func (s *MenuLinkService) GetAll() ([]*models.MenuLink, error)       { return s.repo.GetAll() }
func (s *MenuLinkService) GetActive() ([]*models.MenuLink, error)    { return s.repo.GetActive() }
func (s *MenuLinkService) Update(link *models.MenuLink) error        { return s.repo.Update(link) }
func (s *MenuLinkService) Delete(id uint) error                      { return s.repo.Delete(id) }
func (s *MenuLinkService) Reorder(links []models.MenuLinkReorderRequest) error {
	return s.repo.Reorder(links)
}

func (s *MenuLinkService) TransformToClientResponse(links []*models.MenuLink) []models.MenuLinkClientResponse {
	var list []models.MenuLinkClientResponse
	for _, l := range links {
		list = append(list, models.MenuLinkClientResponse{
			ID:       l.ID,
			Title:    l.Title,
			URL:      l.URL,
			Position: l.Position,
		})
	}
	return list
}

func (s *MenuLinkService) TransformToAdminResponse(links []*models.MenuLink) []models.MenuLinkAdminResponse {
	var list []models.MenuLinkAdminResponse
	for _, l := range links {
		list = append(list, models.MenuLinkAdminResponse{
			ID:       l.ID,
			Title:    l.Title,
			URL:      l.URL,
			Position: l.Position,
			IsActive: l.IsActive,
		})
	}
	return list
}
