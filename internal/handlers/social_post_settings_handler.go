package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"encoding/json"
	"log"
	"net/http"
)

// -------------------------- SocialPostsSettingsHandler ---------------------------

// SocialPostsSettingsHandler handles social posts settings requests
type SocialPostsSettingsHandler struct {
	socialPostsSettingsService services.SocialPostsSettingsServiceInterface
	cronManager                interface {
		UpdateInterval() error
	}
}

// NewSocialPostsSettingsHandler creates a new social posts settings handler
func NewSocialPostsSettingsHandler(socialPostsSettingsService services.SocialPostsSettingsServiceInterface, cronManager interface {
	UpdateInterval() error
}) *SocialPostsSettingsHandler {
	return &SocialPostsSettingsHandler{
		socialPostsSettingsService: socialPostsSettingsService,
		cronManager:                cronManager,
	}
}

// GetSocialPostsSettings gets social posts settings
func (h *SocialPostsSettingsHandler) GetSocialPostsSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.socialPostsSettingsService.GetSocialPostsSettings()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get social posts settings")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Social posts settings retrieved successfully",
		Data:    settings,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// UpdateSocialPostsSettings updates social posts settings
func (h *SocialPostsSettingsHandler) UpdateSocialPostsSettings(w http.ResponseWriter, r *http.Request) {
	var settings models.SocialPostsSettings
	if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validate.Struct(&settings); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	if err := h.socialPostsSettingsService.UpdateSocialPostsSettings(&settings); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update social posts settings")
		return
	}

	// Update cron interval if cronManager is available
	if h.cronManager != nil {
		if err := h.cronManager.UpdateInterval(); err != nil {
			log.Printf("⚠️  Failed to update cron interval: %v", err)
			// Don't return error here, just log it as the settings update was successful
		}
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Social posts settings updated successfully",
		Data:    settings,
	}
	respondWithJSON(w, http.StatusOK, response)
}
