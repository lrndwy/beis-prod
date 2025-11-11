package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ Menu ------------------

// MenuServiceInterface defines menu service methods
type MenuServiceInterface interface {
	CreateMenu(menu *models.Menu) error
	GetMenuByID(id uint) (*models.Menu, error)
	GetAllMenus() ([]*models.Menu, error)
	GetActiveMenus() ([]*models.Menu, error)
	UpdateMenu(menu *models.Menu) error
	DeleteMenu(id uint) error
	ReorderMenus(menus []models.MenuReorderRequest) error
	TransformToClientResponse(menus []*models.Menu) []models.MenuResponse
	TransformToAdminResponse(menus []*models.Menu) []models.MenuAdminResponse
}

// MenuService implements MenuServiceInterface
type MenuService struct {
	repo repository.MenuRepositoryInterface
}

// NewMenuService creates a new menu service
func NewMenuService(repo repository.MenuRepositoryInterface) MenuServiceInterface {
	return &MenuService{repo: repo}
}

// CreateMenu creates a new menu
func (s *MenuService) CreateMenu(menu *models.Menu) error {
	return s.repo.Create(menu)
}

// GetMenuByID gets menu by ID
func (s *MenuService) GetMenuByID(id uint) (*models.Menu, error) {
	return s.repo.GetByID(id)
}

// GetAllMenus gets all menus
func (s *MenuService) GetAllMenus() ([]*models.Menu, error) {
	return s.repo.GetAll()
}

// GetActiveMenus gets active menus only
func (s *MenuService) GetActiveMenus() ([]*models.Menu, error) {
	return s.repo.GetActive()
}

// UpdateMenu updates menu
func (s *MenuService) UpdateMenu(menu *models.Menu) error {
	return s.repo.Update(menu)
}

// DeleteMenu deletes menu
func (s *MenuService) DeleteMenu(id uint) error {
	return s.repo.Delete(id)
}

// ReorderMenus reorders menu positions
func (s *MenuService) ReorderMenus(menus []models.MenuReorderRequest) error {
	return s.repo.Reorder(menus)
}

// TransformToClientResponse transforms menus to client response format
func (s *MenuService) TransformToClientResponse(menus []*models.Menu) []models.MenuResponse {
	var responses []models.MenuResponse
	for _, menu := range menus {
		response := models.MenuResponse{
			ID:       menu.ID,
			Title:    menu.Title,
			Position: menu.Position,
			URL:      menu.URL,
			Children: s.transformChildrenToClientResponse(menu.Children),
		}
		responses = append(responses, response)
	}
	return responses
}

// TransformToAdminResponse transforms menus to admin response format
func (s *MenuService) TransformToAdminResponse(menus []*models.Menu) []models.MenuAdminResponse {
	var responses []models.MenuAdminResponse
	for _, menu := range menus {
		response := models.MenuAdminResponse{
			ID:       menu.ID,
			Title:    menu.Title,
			Position: menu.Position,
			URL:      menu.URL,
			IsActive: menu.IsActive,
			Children: s.transformChildrenToAdminResponse(menu.Children),
		}
		responses = append(responses, response)
	}
	return responses
}

// transformChildrenToClientResponse transforms children to client response format
func (s *MenuService) transformChildrenToClientResponse(children []models.Menu) []models.MenuResponse {
	var responses []models.MenuResponse
	for _, child := range children {
		response := models.MenuResponse{
			ID:       child.ID,
			Title:    child.Title,
			Position: child.Position,
			URL:      child.URL,
			Children: s.transformChildrenToClientResponse(child.Children),
		}
		responses = append(responses, response)
	}
	return responses
}

// transformChildrenToAdminResponse transforms children to admin response format
func (s *MenuService) transformChildrenToAdminResponse(children []models.Menu) []models.MenuAdminResponse {
	var responses []models.MenuAdminResponse
	for _, child := range children {
		response := models.MenuAdminResponse{
			ID:       child.ID,
			Title:    child.Title,
			Position: child.Position,
			URL:      child.URL,
			IsActive: child.IsActive,
			Children: s.transformChildrenToAdminResponse(child.Children),
		}
		responses = append(responses, response)
	}
	return responses
}
