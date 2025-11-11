package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
)

// MenusLinksHandler handles footer links requests
type MenusLinksHandler struct {
	service services.MenuLinkServiceInterface
}

// NewMenusLinksHandler creates a new handler
func NewMenusLinksHandler(service services.MenuLinkServiceInterface) *MenusLinksHandler {
	return &MenusLinksHandler{service: service}
}

// GetLinksFooter (client) GET /v2/links-footer
func (h *MenusLinksHandler) GetLinksFooter(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.GetActive()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get footer links")
		return
	}
	resp := h.service.TransformToClientResponse(rows)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// GetAdminLinksFooter (admin) GET /v2/admin/links-footer
func (h *MenusLinksHandler) GetAdminLinksFooter(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.GetAll()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get footer links")
		return
	}
	resp := h.service.TransformToAdminResponse(rows)
	response := &models.APIResponse{Success: true, Message: "Links footer retrieved successfully", Data: resp}
	respondWithJSON(w, http.StatusOK, response)
}

// CreateLinkFooter (admin) POST /v2/admin/links-footer
func (h *MenusLinksHandler) CreateLinkFooter(w http.ResponseWriter, r *http.Request) {
	var req models.MenuLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := validate.Struct(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	row := &models.MenuLink{
		Title:    req.Title,
		URL:      req.URL,
		Position: req.Position,
		IsActive: req.IsActive,
	}
	if err := h.service.Create(row); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create footer link")
		return
	}
	response := &models.APIResponse{Success: true, Message: "Link footer created successfully", Data: row}
	respondWithJSON(w, http.StatusCreated, response)
}

// UpdateLinkFooter (admin) PUT /v2/admin/links-footer/{id}
func (h *MenusLinksHandler) UpdateLinkFooter(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	existing, err := h.service.GetByID(uint(id64))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Link footer not found")
		return
	}

	var req models.MenuLinkUpdateRequest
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
		respondWithError(w, http.StatusInternalServerError, "Failed to update footer link")
		return
	}
	response := &models.APIResponse{Success: true, Message: "Link footer updated successfully", Data: existing}
	respondWithJSON(w, http.StatusOK, response)
}

// DeleteLinkFooter (admin) DELETE /v2/admin/links-footer/{id}
func (h *MenusLinksHandler) DeleteLinkFooter(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	existing, err := h.service.GetByID(uint(id64))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Link footer not found")
		return
	}

	if err := h.service.Delete(uint(id64)); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete footer link")
		return
	}
	response := &models.APIResponse{Success: true, Message: "Link footer deleted successfully", Data: map[string]interface{}{"id": existing.ID, "title": existing.Title}}
	respondWithJSON(w, http.StatusOK, response)
}

// ReorderLinksFooter (admin) PATCH /v2/admin/links-footer/reorder
func (h *MenusLinksHandler) ReorderLinksFooter(w http.ResponseWriter, r *http.Request) {
	var req []models.MenuLinkReorderRequest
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
		respondWithError(w, http.StatusInternalServerError, "Failed to reorder footer links")
		return
	}
	response := &models.APIResponse{Success: true, Message: "Links footer reordered successfully"}
	respondWithJSON(w, http.StatusOK, response)
}
