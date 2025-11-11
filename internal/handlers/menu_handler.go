package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
)

// MenuHandler handles menu requests
type MenuHandler struct {
	menuService services.MenuServiceInterface
}

// NewMenuHandler creates a new menu handler
func NewMenuHandler(menuService services.MenuServiceInterface) *MenuHandler {
	return &MenuHandler{
		menuService: menuService,
	}
}

// GetMenus (client) GET /v2/menus
func (h *MenuHandler) GetMenus(w http.ResponseWriter, r *http.Request) {
	menus, err := h.menuService.GetActiveMenus()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get menus")
		return
	}

	// Transform to client response format
	clientMenus := h.menuService.TransformToClientResponse(menus)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clientMenus)
}

// GetAdminMenus (admin) GET /v2/admin/menus
func (h *MenuHandler) GetAdminMenus(w http.ResponseWriter, r *http.Request) {
	menus, err := h.menuService.GetAllMenus()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get menus")
		return
	}

	// Transform to admin response format
	adminMenus := h.menuService.TransformToAdminResponse(menus)

	response := &models.APIResponse{
		Success: true,
		Message: "Menus retrieved successfully",
		Data:    adminMenus,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// CreateMenu (admin) POST /v2/admin/menus
func (h *MenuHandler) CreateMenu(w http.ResponseWriter, r *http.Request) {
	var request models.MenuRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if err := validate.Struct(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Create menu model
	menu := models.Menu{
		Title:    request.Title,
		Position: request.Position,
		IsActive: true, // Default to active
	}

	// Set parent_id if provided
	if request.ParentID != nil {
		menu.ParentID = request.ParentID
	}

	// Set URL if provided
	if request.URL != "" {
		menu.URL = &request.URL
	}

	// Set IsActive if provided
	if request.IsActive != nil {
		menu.IsActive = *request.IsActive
	}

	// Create menu
	if err := h.menuService.CreateMenu(&menu); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create menu")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Menu created successfully",
		Data:    menu,
	}
	respondWithJSON(w, http.StatusCreated, response)
}

// UpdateMenu (admin) PUT /v2/admin/menus/:id
func (h *MenuHandler) UpdateMenu(w http.ResponseWriter, r *http.Request) {
	menuIDStr := chi.URLParam(r, "id")
	menuID, err := strconv.ParseUint(menuIDStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid menu ID")
		return
	}

	// Get existing menu
	existingMenu, err := h.menuService.GetMenuByID(uint(menuID))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Menu not found")
		return
	}

	var request models.MenuUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if err := validate.Struct(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Update only provided fields
	if request.Title != "" {
		existingMenu.Title = request.Title
	}
	// Always update parent_id (bisa null untuk menu utama)
	existingMenu.ParentID = request.ParentID
	if request.Position != nil {
		existingMenu.Position = *request.Position
	}
	if request.URL != "" {
		existingMenu.URL = &request.URL
	} else if request.URL == "" {
		existingMenu.URL = nil
	}
	if request.IsActive != nil {
		existingMenu.IsActive = *request.IsActive
	}

	// Update menu
	if err := h.menuService.UpdateMenu(existingMenu); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update menu")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Menu updated successfully",
		Data:    existingMenu,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// DeleteMenu (admin) DELETE /v2/admin/menus/:id
func (h *MenuHandler) DeleteMenu(w http.ResponseWriter, r *http.Request) {
	menuIDStr := chi.URLParam(r, "id")
	menuID, err := strconv.ParseUint(menuIDStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid menu ID")
		return
	}

	// Check if menu exists
	existingMenu, err := h.menuService.GetMenuByID(uint(menuID))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Menu not found")
		return
	}

	// Delete menu (soft delete)
	if err := h.menuService.DeleteMenu(uint(menuID)); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete menu")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Menu deleted successfully",
		Data: map[string]interface{}{
			"id":    existingMenu.ID,
			"title": existingMenu.Title,
		},
	}
	respondWithJSON(w, http.StatusOK, response)
}

// ReorderMenus (admin) PATCH /v2/admin/menus/reorder
func (h *MenuHandler) ReorderMenus(w http.ResponseWriter, r *http.Request) {
	var request []models.MenuReorderRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	validate := validator.New()
	for _, menu := range request {
		if err := validate.Struct(&menu); err != nil {
			respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
			return
		}
	}

	// Reorder menus
	if err := h.menuService.ReorderMenus(request); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to reorder menus")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Menus reordered successfully",
	}
	respondWithJSON(w, http.StatusOK, response)
}
