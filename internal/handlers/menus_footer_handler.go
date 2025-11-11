package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
)

// MenusFooterHandler handles footer menu requests
type MenusFooterHandler struct {
	service services.MenuFooterServiceInterface
}

// NewMenusFooterHandler creates a new handler
func NewMenusFooterHandler(service services.MenuFooterServiceInterface) *MenusFooterHandler {
	return &MenusFooterHandler{service: service}
}

// GetMenusFooter (client) GET /v2/menus-footer
func (h *MenusFooterHandler) GetMenusFooter(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.GetActive()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get footer menus")
		return
	}
	resp := h.service.TransformToClientResponse(rows)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// GetAdminMenusFooter (admin) GET /v2/admin/menus-footer
func (h *MenusFooterHandler) GetAdminMenusFooter(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.GetAll()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get footer menus")
		return
	}
	resp := h.service.TransformToAdminResponse(rows)
	response := &models.APIResponse{Success: true, Message: "Menus footer retrieved successfully", Data: resp}
	respondWithJSON(w, http.StatusOK, response)
}

// CreateMenuFooter (admin) POST /v2/admin/menus-footer
func (h *MenusFooterHandler) CreateMenuFooter(w http.ResponseWriter, r *http.Request) {
	var req models.MenuFooterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := validate.Struct(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	row := &models.MenuFooter{
		Title:    req.Title,
		URL:      req.URL,
		Position: req.Position,
		IsActive: req.IsActive,
	}
	if err := h.service.Create(row); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create footer menu")
		return
	}
	response := &models.APIResponse{Success: true, Message: "Menu footer created successfully", Data: row}
	respondWithJSON(w, http.StatusCreated, response)
}

// UpdateMenuFooter (admin) PUT /v2/admin/menus-footer/{id}
func (h *MenusFooterHandler) UpdateMenuFooter(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	existing, err := h.service.GetByID(uint(id64))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Menu footer not found")
		return
	}

	var req models.MenuFooterUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := validate.Struct(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	if req.Title != "" {
		existing.Title = req.Title
	}
	if req.URL != "" {
		existing.URL = req.URL
	}
	if req.Position != nil {
		existing.Position = *req.Position
	}
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}

	if err := h.service.Update(existing); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update footer menu")
		return
	}
	response := &models.APIResponse{Success: true, Message: "Menu footer updated successfully", Data: existing}
	respondWithJSON(w, http.StatusOK, response)
}

// DeleteMenuFooter (admin) DELETE /v2/admin/menus-footer/{id}
func (h *MenusFooterHandler) DeleteMenuFooter(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	existing, err := h.service.GetByID(uint(id64))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Menu footer not found")
		return
	}

	if err := h.service.Delete(uint(id64)); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete footer menu")
		return
	}
	response := &models.APIResponse{Success: true, Message: "Menu footer deleted successfully", Data: map[string]interface{}{"id": existing.ID, "title": existing.Title}}
	respondWithJSON(w, http.StatusOK, response)
}

// ReorderMenusFooter (admin) PATCH /v2/admin/menus-footer/reorder
func (h *MenusFooterHandler) ReorderMenusFooter(w http.ResponseWriter, r *http.Request) {
	var req []models.MenuFooterReorderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	for _, item := range req {
		if err := validate.Struct(&item); err != nil {
			respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
			return
		}
	}
	if err := h.service.Reorder(req); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to reorder footer menus")
		return
	}
	response := &models.APIResponse{Success: true, Message: "Menus footer reordered successfully"}
	respondWithJSON(w, http.StatusOK, response)
}
