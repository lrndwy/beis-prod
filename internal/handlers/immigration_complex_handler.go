package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"encoding/json"
	"net/http"
)

// -------------------------- ImmigrationComplexHandler ---------------------------

// ImmigrationComplexHandler handles immigration complex requests
type ImmigrationComplexHandler struct {
	service services.ImmigrationComplexServiceInterface
}

func NewImmigrationComplexHandler(service services.ImmigrationComplexServiceInterface) *ImmigrationComplexHandler {
	return &ImmigrationComplexHandler{service: service}
}

// GetImmigrationComplex (client) GET /v2/immigration-complex
func (h *ImmigrationComplexHandler) GetImmigrationComplex(w http.ResponseWriter, r *http.Request) {
	row, err := h.service.Get()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get immigration complex")
		return
	}

	// Map to client response
	resp := models.ImmigrationComplexResponse{
		Filled:    row.Filled,
		Empty:     row.Empty,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Immigration complex retrieved successfully",
		Data:    resp,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetAdminImmigrationComplex (admin) GET /v2/admin/immigration-complex
func (h *ImmigrationComplexHandler) GetAdminImmigrationComplex(w http.ResponseWriter, r *http.Request) {
	row, err := h.service.Get()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get immigration complex")
		return
	}

	// Map to admin response
	resp := models.ImmigrationComplexAdminResponse{
		Filled:    row.Filled,
		Empty:     row.Empty,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Immigration complex retrieved successfully",
		Data:    resp,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// UpdateAdminImmigrationComplex (admin) PUT /v2/admin/immigration-complex
func (h *ImmigrationComplexHandler) UpdateAdminImmigrationComplex(w http.ResponseWriter, r *http.Request) {
	var payload models.ImmigrationComplexRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Get existing record
	existing, err := h.service.Get()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get existing immigration complex")
		return
	}

	// Create update payload
	update := &models.ImmigrationComplex{
		Filled:    payload.Filled,
		Empty:     payload.Empty,
		CreatedAt: existing.CreatedAt, // Preserve original created_at
	}

	// Update the record
	row, err := h.service.Update(update)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update immigration complex")
		return
	}

	// Map to admin response
	resp := models.ImmigrationComplexAdminResponse{
		Filled:    row.Filled,
		Empty:     row.Empty,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Immigration complex updated successfully",
		Data:    resp,
	}
	respondWithJSON(w, http.StatusOK, response)
}
