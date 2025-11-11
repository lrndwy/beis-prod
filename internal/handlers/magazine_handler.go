package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// -------------------------- MagazineHandler ---------------------------

// MagazineHandler handles magazine requests
type MagazineHandler struct {
	magazineService services.MagazineServiceInterface
}

// NewMagazineHandler creates a new magazine handler
func NewMagazineHandler(magazineService services.MagazineServiceInterface) *MagazineHandler {
	return &MagazineHandler{
		magazineService: magazineService,
	}
}

// GetMagazines gets all magazines with pagination and filters
func (h *MagazineHandler) GetMagazines(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	year, _ := strconv.Atoi(r.URL.Query().Get("year"))
	edition := r.URL.Query().Get("edition")

	// Set defaults
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	// Get magazines from service
	magazines, total, err := h.magazineService.GetAllMagazines(page, limit, year, edition)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get magazines")
		return
	}

	// Transform to client response
	clientResponses := h.magazineService.TransformToClientResponse(magazines)

	// Generate pagination URLs
	baseURL := "/v2/magazines"
	params := []string{}
	if year > 0 {
		params = append(params, "year="+strconv.Itoa(year))
	}
	if edition != "" {
		params = append(params, "edition="+edition)
	}

	if len(params) > 0 {
		baseURL += "?" + strings.Join(params, "&") + "&"
	} else {
		baseURL += "?"
	}

	var pagination *models.Pagination
	totalPages := int((total + int64(limit) - 1) / int64(limit))
	if page > 1 || page < totalPages {
		pagination = &models.Pagination{}

		if page > 1 {
			pagination.Prev = fmt.Sprintf("%spage=%d&limit=%d", baseURL, page-1, limit)
		}

		if page < totalPages {
			pagination.Next = fmt.Sprintf("%spage=%d&limit=%d", baseURL, page+1, limit)
		}
	}

	// Send response
	response := &models.APIResponse{
		Success:    true,
		Message:    "Magazines retrieved successfully",
		Data:       clientResponses,
		Pagination: pagination,
		Total:      &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetMagazineByID gets magazine by ID
func (h *MagazineHandler) GetMagazineByID(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		respondWithError(w, http.StatusBadRequest, "ID parameter is required")
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	// Get magazine by ID
	magazine, err := h.magazineService.GetMagazineByID(uint(id))
	if err != nil {
		if err.Error() == "record not found" {
			respondWithError(w, http.StatusNotFound, "Magazine not found")
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to get magazine: "+err.Error())
		return
	}

	// Transform to detail response
	detailResponse := h.magazineService.TransformToDetailResponse(magazine)

	// Send response
	response := &models.APIResponse{
		Success: true,
		Message: "Magazine retrieved successfully",
		Data:    detailResponse,
	}
	respondWithJSON(w, http.StatusOK, response)
}
