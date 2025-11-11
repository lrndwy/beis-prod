package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// -------------------------- HeadOfficeHandler ---------------------------

// HeadOfficeHandler handles Head Office endpoints
type HeadOfficeHandler struct {
	service services.HeadOfficeServiceInterface
}

func NewHeadOfficeHandler(service services.HeadOfficeServiceInterface) *HeadOfficeHandler {
	return &HeadOfficeHandler{service: service}
}

// GetHeadOffices (client) GET /v2/head-office
func (h *HeadOfficeHandler) GetHeadOffices(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.GetAll()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get head office list")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rows)
}

// GetAdminHeadOffices (admin) GET /v2/admin/head-office
func (h *HeadOfficeHandler) GetAdminHeadOffices(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.GetAll()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get head office list")
		return
	}
	respondWithJSON(w, http.StatusOK, rows)
}

// CreateHeadOffice (admin) POST /v2/admin/head-office
func (h *HeadOfficeHandler) CreateHeadOffice(w http.ResponseWriter, r *http.Request) {
	var req models.HeadOfficeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := validate.Struct(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}
	row, err := h.service.Create(&req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create head office")
		return
	}
	respondWithJSON(w, http.StatusCreated, row)
}

// UpdateHeadOffice (admin) PUT /v2/admin/head-office/{id}
func (h *HeadOfficeHandler) UpdateHeadOffice(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	var req models.HeadOfficeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := validate.Struct(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}
	row, err := h.service.Update(uint(id64), &req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update head office")
		return
	}
	respondWithJSON(w, http.StatusOK, row)
}

// DeleteHeadOffice (admin) DELETE /v2/admin/head-office/{id}
func (h *HeadOfficeHandler) DeleteHeadOffice(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := h.service.Delete(uint(id64)); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete head office")
		return
	}

	// Send success response with message
	response := &models.APIResponse{
		Success: true,
		Message: "Head office deleted successfully",
	}
	respondWithJSON(w, http.StatusOK, response)
}
