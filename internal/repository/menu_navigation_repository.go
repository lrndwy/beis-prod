package repository

import (
	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// MenuRepositoryInterface defines menu repository methods
type MenuRepositoryInterface interface {
	Create(menu *models.Menu) error
	GetByID(id uint) (*models.Menu, error)
	GetAll() ([]*models.Menu, error)
	GetActive() ([]*models.Menu, error)
	Update(menu *models.Menu) error
	Delete(id uint) error
	Reorder(menus []models.MenuReorderRequest) error
	GetChildren(parentID uint) ([]*models.Menu, error)
}

// MenuRepository implements MenuRepositoryInterface
type MenuRepository struct {
	db *gorm.DB
}

// NewMenuRepository creates a new menu repository
func NewMenuRepository(db *gorm.DB) MenuRepositoryInterface {
	return &MenuRepository{db: db}
}

// Create creates a new menu
func (r *MenuRepository) Create(menu *models.Menu) error {
	return r.db.Create(menu).Error
}

// GetByID gets menu by ID
func (r *MenuRepository) GetByID(id uint) (*models.Menu, error) {
	var menu models.Menu
	err := r.db.Where("id = ?", id).First(&menu).Error
	if err != nil {
		return nil, err
	}
	return &menu, nil
}

// GetAll gets all menus
func (r *MenuRepository) GetAll() ([]*models.Menu, error) {
	var menus []*models.Menu
	err := r.db.Preload("Children").Where("parent_id IS NULL").Order("position ASC").Find(&menus).Error
	if err != nil {
		return nil, err
	}

	// Load children recursively
	for _, menu := range menus {
		r.loadChildrenRecursively(menu)
	}

	return menus, nil
}

// GetActive gets active menus only
func (r *MenuRepository) GetActive() ([]*models.Menu, error) {
	var menus []*models.Menu
	err := r.db.Preload("Children").Where("parent_id IS NULL AND is_active = ?", true).Order("position ASC").Find(&menus).Error
	if err != nil {
		return nil, err
	}

	// Load children recursively
	for _, menu := range menus {
		r.loadActiveChildrenRecursively(menu)
	}

	return menus, nil
}

// Update updates menu
func (r *MenuRepository) Update(menu *models.Menu) error {
	return r.db.Save(menu).Error
}

// Delete deletes menu (soft delete)
func (r *MenuRepository) Delete(id uint) error {
	return r.db.Delete(&models.Menu{}, id).Error
}

// Reorder updates menu positions and parent_id
func (r *MenuRepository) Reorder(menus []models.MenuReorderRequest) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, menu := range menus {
			updates := map[string]interface{}{
				"position":  menu.Position,
				"parent_id": menu.ParentID, // Always update parent_id (bisa null)
			}

			if err := tx.Model(&models.Menu{}).Where("id = ?", menu.ID).Updates(updates).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// GetChildren gets children of a menu
func (r *MenuRepository) GetChildren(parentID uint) ([]*models.Menu, error) {
	var children []*models.Menu
	err := r.db.Where("parent_id = ?", parentID).Order("position ASC").Find(&children).Error
	return children, err
}

// loadChildrenRecursively loads all children recursively
func (r *MenuRepository) loadChildrenRecursively(menu *models.Menu) {
	children, err := r.GetChildren(menu.ID)
	if err != nil {
		return
	}

	menu.Children = make([]models.Menu, len(children))
	for i, child := range children {
		menu.Children[i] = *child
		r.loadChildrenRecursively(&menu.Children[i])
	}
}

// loadActiveChildrenRecursively loads only active children recursively
func (r *MenuRepository) loadActiveChildrenRecursively(menu *models.Menu) {
	var children []*models.Menu
	err := r.db.Where("parent_id = ? AND is_active = ?", menu.ID, true).Order("position ASC").Find(&children).Error
	if err != nil {
		return
	}

	menu.Children = make([]models.Menu, len(children))
	for i, child := range children {
		menu.Children[i] = *child
		r.loadActiveChildrenRecursively(&menu.Children[i])
	}
}

// MenuFooterRepositoryInterface defines menu footer repository methods
type MenuFooterRepositoryInterface interface {
	Create(menu *models.MenuFooter) error
	GetByID(id uint) (*models.MenuFooter, error)
	GetAll() ([]*models.MenuFooter, error)
	GetActive() ([]*models.MenuFooter, error)
	Update(menu *models.MenuFooter) error
	Delete(id uint) error
	Reorder(menus []models.MenuFooterReorderRequest) error
}

// MenuFooterRepository implements MenuFooterRepositoryInterface
type MenuFooterRepository struct {
	db *gorm.DB
}

// NewMenuFooterRepository creates a new menu footer repository
func NewMenuFooterRepository(db *gorm.DB) MenuFooterRepositoryInterface {
	return &MenuFooterRepository{db: db}
}

// Create creates a new menu footer
func (r *MenuFooterRepository) Create(menu *models.MenuFooter) error {
	return r.db.Create(menu).Error
}

// GetByID gets menu footer by ID
func (r *MenuFooterRepository) GetByID(id uint) (*models.MenuFooter, error) {
	var menu models.MenuFooter
	err := r.db.Where("id = ?", id).First(&menu).Error
	if err != nil {
		return nil, err
	}
	return &menu, nil
}

// GetAll gets all menu footers
func (r *MenuFooterRepository) GetAll() ([]*models.MenuFooter, error) {
	var menus []*models.MenuFooter
	err := r.db.Order("position ASC").Find(&menus).Error
	return menus, err
}

// GetActive gets active menu footers only
func (r *MenuFooterRepository) GetActive() ([]*models.MenuFooter, error) {
	var menus []*models.MenuFooter
	err := r.db.Where("is_active = ?", true).Order("position ASC").Find(&menus).Error
	return menus, err
}

// Update updates menu footer
func (r *MenuFooterRepository) Update(menu *models.MenuFooter) error {
	return r.db.Save(menu).Error
}

// Delete deletes menu footer
func (r *MenuFooterRepository) Delete(id uint) error {
	return r.db.Delete(&models.MenuFooter{}, id).Error
}

// Reorder updates menu footer positions
func (r *MenuFooterRepository) Reorder(menus []models.MenuFooterReorderRequest) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, menu := range menus {
			updates := map[string]interface{}{
				"position": menu.Position,
			}

			if err := tx.Model(&models.MenuFooter{}).Where("id = ?", menu.ID).Updates(updates).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// MenuLinkRepositoryInterface defines menu link repository methods
type MenuLinkRepositoryInterface interface {
	Create(link *models.MenuLink) error
	GetByID(id uint) (*models.MenuLink, error)
	GetAll() ([]*models.MenuLink, error)
	GetActive() ([]*models.MenuLink, error)
	Update(link *models.MenuLink) error
	Delete(id uint) error
	Reorder(links []models.MenuLinkReorderRequest) error
}

// MenuLinkRepository implements MenuLinkRepositoryInterface
type MenuLinkRepository struct {
	db *gorm.DB
}

// NewMenuLinkRepository creates a new menu link repository
func NewMenuLinkRepository(db *gorm.DB) MenuLinkRepositoryInterface {
	return &MenuLinkRepository{db: db}
}

// Create creates a new menu link
func (r *MenuLinkRepository) Create(link *models.MenuLink) error {
	return r.db.Create(link).Error
}

// GetByID gets menu link by ID
func (r *MenuLinkRepository) GetByID(id uint) (*models.MenuLink, error) {
	var link models.MenuLink
	err := r.db.Where("id = ?", id).First(&link).Error
	if err != nil {
		return nil, err
	}
	return &link, nil
}

// GetAll gets all menu links
func (r *MenuLinkRepository) GetAll() ([]*models.MenuLink, error) {
	var links []*models.MenuLink
	err := r.db.Order("position ASC").Find(&links).Error
	return links, err
}

// GetActive gets active menu links only
func (r *MenuLinkRepository) GetActive() ([]*models.MenuLink, error) {
	var links []*models.MenuLink
	err := r.db.Where("is_active = ?", true).Order("position ASC").Find(&links).Error
	return links, err
}

// Update updates menu link
func (r *MenuLinkRepository) Update(link *models.MenuLink) error {
	return r.db.Save(link).Error
}

// Delete deletes menu link
func (r *MenuLinkRepository) Delete(id uint) error {
	return r.db.Delete(&models.MenuLink{}, id).Error
}

// Reorder updates menu link positions
func (r *MenuLinkRepository) Reorder(links []models.MenuLinkReorderRequest) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, link := range links {
			updates := map[string]interface{}{
				"position": link.Position,
			}

			if err := tx.Model(&models.MenuLink{}).Where("id = ?", link.ID).Updates(updates).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
