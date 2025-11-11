package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"encoding/json"
	"net/http"
)

// -------------------------- PassportAPISettingsHandler ---------------------------

// PassportAPISettingsHandler handles passport API settings requests
type PassportAPISettingsHandler struct {
	passportAPIService services.PassportAPISettingsServiceInterface
}

// NewPassportAPISettingsHandler creates a new passport API settings handler
func NewPassportAPISettingsHandler(passportAPIService services.PassportAPISettingsServiceInterface) *PassportAPISettingsHandler {
	return &PassportAPISettingsHandler{
		passportAPIService: passportAPIService,
	}
}

// GetPassportAPISettings gets passport API settings
func (h *PassportAPISettingsHandler) GetPassportAPISettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.passportAPIService.GetPassportAPISettings()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get passport API settings")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Passport API settings retrieved successfully",
		Data:    settings,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// UpdatePassportAPISettings updates passport API settings
func (h *PassportAPISettingsHandler) UpdatePassportAPISettings(w http.ResponseWriter, r *http.Request) {
	var settings models.PassportAPISettings
	if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validate.Struct(&settings); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	if err := h.passportAPIService.UpdatePassportAPISettings(&settings); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update passport API settings")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Passport API settings updated successfully",
		Data:    settings,
	}
	respondWithJSON(w, http.StatusOK, response)
}
