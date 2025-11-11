package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// -------------------------- PageSectionHandler ---------------------------

// PageSectionHandler handles page section requests
type PageSectionHandler struct {
	pageSectionService services.PageSectionServiceInterface
}

// NewPageSectionHandler creates a new page section handler
func NewPageSectionHandler(pageSectionService services.PageSectionServiceInterface) *PageSectionHandler {
	return &PageSectionHandler{
		pageSectionService: pageSectionService,
	}
}

// GetAllPageSections gets all page sections
func (h *PageSectionHandler) GetAllPageSections(w http.ResponseWriter, r *http.Request) {
	sections, err := h.pageSectionService.GetAllPageSections()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get page sections")
		return
	}

	total := int64(len(sections))
	response := &models.APIResponse{
		Success: true,
		Message: "Page sections retrieved successfully",
		Data:    sections,
		Total:   &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetPageSections gets all page sections (alias for GetAllPageSections)
func (h *PageSectionHandler) GetPageSections(w http.ResponseWriter, r *http.Request) {
	sections, err := h.pageSectionService.GetPageSections()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get page sections")
		return
	}

	total := int64(len(sections))
	response := &models.APIResponse{
		Success: true,
		Message: "Page sections retrieved successfully",
		Data:    sections,
		Total:   &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// UpdatePageSection updates page section
func (h *PageSectionHandler) UpdatePageSection(w http.ResponseWriter, r *http.Request) {
	sectionIDStr := chi.URLParam(r, "id")
	sectionID, err := strconv.ParseUint(sectionIDStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid section ID")
		return
	}

	var section models.PageSection
	if err := json.NewDecoder(r.Body).Decode(&section); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	section.ID = uint(sectionID)

	if err := validate.Struct(&section); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	if err := h.pageSectionService.UpdatePageSection(&section); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update page section")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Page section updated successfully",
		Data:    section,
	}
	respondWithJSON(w, http.StatusOK, response)
}
