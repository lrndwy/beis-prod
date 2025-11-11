package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// -------------------------- BrandingSettingsHandler ---------------------------

// BrandingSettingsHandler handles branding settings requests
type BrandingSettingsHandler struct {
	brandingService services.BrandingSettingsServiceInterface
}

// NewBrandingSettingsHandler creates a new branding settings handler
func NewBrandingSettingsHandler(brandingService services.BrandingSettingsServiceInterface) *BrandingSettingsHandler {
	return &BrandingSettingsHandler{
		brandingService: brandingService,
	}
}

// GetBrandingSettings gets branding settings
func (h *BrandingSettingsHandler) GetBrandingSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.brandingService.GetBrandingSettings()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get branding settings")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Branding settings retrieved successfully",
		Data:    settings,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// UpdateBrandingSettings updates branding settings
func (h *BrandingSettingsHandler) UpdateBrandingSettings(w http.ResponseWriter, r *http.Request) {
	// Parse form data
	if err := r.ParseMultipartForm(32 << 20); err != nil { // 32 MB max
		respondWithError(w, http.StatusBadRequest, "Failed to parse form data")
		return
	}

	// Get existing settings or create one with ID 1
	existingSettings, err := h.brandingService.GetOrCreateBrandingSettings()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get branding settings")
		return
	}

	// Update existing settings
	settings := *existingSettings
	settings.HeaderColor = r.FormValue("header_color")
	settings.FooterColor1 = r.FormValue("footer_color1")
	settings.FooterColor2 = r.FormValue("footer_color2")

	// Handle logo_file1 upload
	if logoFile1, logoHeader1, err := r.FormFile("logo_file1"); err == nil {
		defer logoFile1.Close()

		// Generate unique filename
		ext := filepath.Ext(logoHeader1.Filename)
		filename := fmt.Sprintf("logo1_%d%s", time.Now().Unix(), ext)
		filePath := filepath.Join("static", "branding", filename)

		// Create directory if not exists
		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to create directory")
			return
		}

		// Create file
		dst, err := os.Create(filePath)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to create file")
			return
		}
		defer dst.Close()

		// Copy file content
		if _, err := io.Copy(dst, logoFile1); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to save file")
			return
		}

		// Set URL for database
		settings.LogoFile1 = fmt.Sprintf("/static/branding/%s", filename)
	}

	// Handle logo_file2 upload
	if logoFile2, logoHeader2, err := r.FormFile("logo_file2"); err == nil {
		defer logoFile2.Close()

		// Generate unique filename
		ext := filepath.Ext(logoHeader2.Filename)
		filename := fmt.Sprintf("logo2_%d%s", time.Now().Unix(), ext)
		filePath := filepath.Join("static", "branding", filename)

		// Create directory if not exists
		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to create directory")
			return
		}

		// Create file
		dst, err := os.Create(filePath)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to create file")
			return
		}
		defer dst.Close()

		// Copy file content
		if _, err := io.Copy(dst, logoFile2); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to save file")
			return
		}

		// Set URL for database
		settings.LogoFile2 = fmt.Sprintf("/static/branding/%s", filename)
	}

	// If no files uploaded, keep existing values from database
	// (logo files will only be updated if new files are uploaded)

	// Validate the settings
	if err := validate.Struct(&settings); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	if err := h.brandingService.UpdateBrandingSettings(&settings); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update branding settings")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Branding settings updated successfully",
		Data:    settings,
	}
	respondWithJSON(w, http.StatusOK, response)
}
