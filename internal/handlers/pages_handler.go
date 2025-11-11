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

// PagesHandler handles pages requests
type PagesHandler struct {
	service services.PageServiceInterface
}

// NewPagesHandler creates a new pages handler
func NewPagesHandler(service services.PageServiceInterface) *PagesHandler {
	return &PagesHandler{service: service}
}

// GetPages (client) GET /v2/pages
func (h *PagesHandler) GetPages(w http.ResponseWriter, r *http.Request) {
	pages, err := h.service.GetAll()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get pages")
		return
	}

	// Transform to response format
	responsePages := h.service.TransformToResponse(pages)

	response := &models.APIResponse{
		Success: true,
		Message: "Pages retrieved successfully",
		Data:    responsePages,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetPageByID (client) GET /v2/pages/:id
func (h *PagesHandler) GetPageByID(w http.ResponseWriter, r *http.Request) {
	pageIDStr := chi.URLParam(r, "id")
	pageID, err := strconv.ParseUint(pageIDStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid page ID")
		return
	}

	page, err := h.service.GetByID(uint(pageID))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Page not found")
		return
	}

	// Transform to response format
	responsePage := models.PageResponse{
		ID:        page.ID,
		PageTitle: page.PageTitle,
		PageType:  page.PageType,
		Content:   page.Content,
		CreatedAt: page.CreatedAt,
		UpdatedAt: page.UpdatedAt,
	}

	respondWithJSON(w, http.StatusOK, responsePage)
}

// GetAdminPages (admin) GET /v2/admin/pages
func (h *PagesHandler) GetAdminPages(w http.ResponseWriter, r *http.Request) {
	pages, err := h.service.GetAll()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get pages")
		return
	}

	// Transform to response format
	responsePages := h.service.TransformToResponse(pages)

	response := &models.APIResponse{
		Success: true,
		Message: "Pages retrieved successfully",
		Data:    responsePages,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetAdminPageByID (admin) GET /v2/admin/pages/:id
func (h *PagesHandler) GetAdminPageByID(w http.ResponseWriter, r *http.Request) {
	pageIDStr := chi.URLParam(r, "id")
	pageID, err := strconv.ParseUint(pageIDStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid page ID")
		return
	}

	page, err := h.service.GetByID(uint(pageID))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Page not found")
		return
	}

	// Transform to response format
	responsePage := models.PageResponse{
		ID:        page.ID,
		PageTitle: page.PageTitle,
		PageType:  page.PageType,
		Content:   page.Content,
		CreatedAt: page.CreatedAt,
		UpdatedAt: page.UpdatedAt,
	}

	respondWithJSON(w, http.StatusOK, responsePage)
}

// UpdatePage (admin) PUT /v2/admin/pages/:id
func (h *PagesHandler) UpdatePage(w http.ResponseWriter, r *http.Request) {
	pageIDStr := chi.URLParam(r, "id")
	pageID, err := strconv.ParseUint(pageIDStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid page ID")
		return
	}

	// Get existing page
	existingPage, err := h.service.GetByID(uint(pageID))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Page not found")
		return
	}

	var request models.PageUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	validate := validator.New()
	if err := validate.Struct(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Update page fields
	existingPage.PageTitle = request.PageTitle
	existingPage.PageType = request.PageType
	if request.Content != "" {
		existingPage.Content = &request.Content
	} else {
		existingPage.Content = nil
	}

	// Update page
	if err := h.service.Update(existingPage); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update page")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Page updated successfully",
		Data:    existingPage,
	}
	respondWithJSON(w, http.StatusOK, response)
}
