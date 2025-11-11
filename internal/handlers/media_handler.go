package handlers

import (
	"net/http"
	"strconv"

	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
)

// MediaHandler handles media-related requests
type MediaHandler struct {
	mediaService *services.MediaService
}

// NewMediaHandler creates a new media handler
func NewMediaHandler(mediaService *services.MediaService) *MediaHandler {
	return &MediaHandler{
		mediaService: mediaService,
	}
}

// GetMediaInfo returns information about stored media files
func (h *MediaHandler) GetMediaInfo(w http.ResponseWriter, r *http.Request) {
	info, err := h.mediaService.GetMediaInfo()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get media info")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Media info retrieved successfully",
		Data:    info,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// CleanupOldMedia removes old media files
func (h *MediaHandler) CleanupOldMedia(w http.ResponseWriter, r *http.Request) {
	// Get days parameter, default to 30 days
	daysStr := r.URL.Query().Get("days")
	days := 30
	if daysStr != "" {
		if d, err := strconv.Atoi(daysStr); err == nil && d > 0 {
			days = d
		}
	}

	err := h.mediaService.CleanupOldMedia(days)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to cleanup old media")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Old media files cleaned up successfully",
		Data: map[string]interface{}{
			"days_cleaned": days,
		},
	}
	respondWithJSON(w, http.StatusOK, response)
}
