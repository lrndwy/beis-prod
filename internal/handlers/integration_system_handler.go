package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"encoding/json"
	"net/http"
)

// -------------------------- IntegrationSystemHandler ---------------------------

// IntegrationSystemHandler handles Integration System endpoints
type IntegrationSystemHandler struct {
	service services.IntegrationSystemServiceInterface
}

func NewIntegrationSystemHandler(service services.IntegrationSystemServiceInterface) *IntegrationSystemHandler {
	return &IntegrationSystemHandler{service: service}
}

// GetIntegrationSystem (client) GET /v2/integration-system
func (h *IntegrationSystemHandler) GetIntegrationSystem(w http.ResponseWriter, r *http.Request) {
	row, err := h.service.Get()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get integration system")
		return
	}
	resp := models.IntegrationSystemResponse{
		Title:     row.Title,
		Content:   row.Content,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// GetAdminIntegrationSystem (admin) GET /v2/admin/integration-system
func (h *IntegrationSystemHandler) GetAdminIntegrationSystem(w http.ResponseWriter, r *http.Request) {
	row, err := h.service.Get()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get integration system")
		return
	}
	resp := models.IntegrationSystemResponse{
		Title:     row.Title,
		Content:   row.Content,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
	respondWithJSON(w, http.StatusOK, resp)
}

// UpdateAdminIntegrationSystem (admin) PUT /v2/admin/integration-system
func (h *IntegrationSystemHandler) UpdateAdminIntegrationSystem(w http.ResponseWriter, r *http.Request) {
	var req models.IntegrationSystemUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := validate.Struct(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}
	row, err := h.service.Update(&req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update integration system")
		return
	}
	// Admin PUT response: title and content only
	respondWithJSON(w, http.StatusOK, map[string]string{
		"title":   row.Title,
		"content": row.Content,
	})
}
