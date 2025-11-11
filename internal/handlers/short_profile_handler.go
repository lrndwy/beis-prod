package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"encoding/json"
	"net/http"
)

// -------------------------- ShortProfileHandler ---------------------------

// ShortProfileHandler handles short profile requests
type ShortProfileHandler struct {
	service services.ShortProfileServiceInterface
}

// NewShortProfileHandler creates a new short profile handler
func NewShortProfileHandler(service services.ShortProfileServiceInterface) *ShortProfileHandler {
	return &ShortProfileHandler{service: service}
}

// GetShortProfile (client) GET /v2/short-profile
func (h *ShortProfileHandler) GetShortProfile(w http.ResponseWriter, r *http.Request) {
	profile, err := h.service.GetShortProfile()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get short profile")
		return
	}

	response := models.ShortProfileResponse{
		Title:     profile.Title,
		Content:   profile.Content,
		CreatedAt: profile.CreatedAt,
		UpdatedAt: profile.UpdatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetAdminShortProfile (admin) GET /v2/admin/short-profile
func (h *ShortProfileHandler) GetAdminShortProfile(w http.ResponseWriter, r *http.Request) {
	profile, err := h.service.GetShortProfile()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get short profile")
		return
	}

	response := models.ShortProfileAdminResponse{
		Title:     profile.Title,
		Content:   profile.Content,
		CreatedAt: profile.CreatedAt,
		UpdatedAt: profile.UpdatedAt,
	}

	respondWithJSON(w, http.StatusOK, response)
}

// UpdateAdminShortProfile (admin) PUT /v2/admin/short-profile
func (h *ShortProfileHandler) UpdateAdminShortProfile(w http.ResponseWriter, r *http.Request) {
	var request models.ShortProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if err := validate.Struct(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Update profile
	profile, err := h.service.UpdateShortProfile(request.Title, request.Content)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update short profile")
		return
	}

	response := models.ShortProfileAdminResponse{
		Title:     profile.Title,
		Content:   profile.Content,
		CreatedAt: profile.CreatedAt,
		UpdatedAt: profile.UpdatedAt,
	}

	respondWithJSON(w, http.StatusOK, response)
}
