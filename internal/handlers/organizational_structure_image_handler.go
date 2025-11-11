package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// -------------------------- OrganizationalStructureImageHandler ---------------------------

// OrganizationalStructureImageHandler handles Organizational Structure Image endpoints
type OrganizationalStructureImageHandler struct {
	service services.OrganizationalStructureImageServiceInterface
}

func NewOrganizationalStructureImageHandler(service services.OrganizationalStructureImageServiceInterface) *OrganizationalStructureImageHandler {
	return &OrganizationalStructureImageHandler{service: service}
}

// GetStructureImage (client) GET /v2/structure-image
func (h *OrganizationalStructureImageHandler) GetStructureImage(w http.ResponseWriter, r *http.Request) {
	row, err := h.service.Get()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get structure image")
		return
	}
	response := models.OrganizationalStructureImageResponse{
		ImageStructureFile: row.ImageStructureFile,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetAdminStructureImage (admin) GET /v2/admin/structure-image
func (h *OrganizationalStructureImageHandler) GetAdminStructureImage(w http.ResponseWriter, r *http.Request) {
	row, err := h.service.Get()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get structure image")
		return
	}
	response := models.OrganizationalStructureImageResponse{
		ImageStructureFile: row.ImageStructureFile,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// UpdateStructureImage (admin) POST /v2/admin/structure-image
func (h *OrganizationalStructureImageHandler) UpdateStructureImage(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form (max 10MB)
	err := r.ParseMultipartForm(10 << 20) // 10MB
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Failed to parse form data")
		return
	}

	// Get file from form
	file, header, err := r.FormFile("image_structure_file")
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "No file uploaded")
		return
	}
	defer file.Close()

	// Validate file type (optional - you can add more validation)
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/gif":  true,
	}
	if !allowedTypes[header.Header.Get("Content-Type")] {
		respondWithError(w, http.StatusBadRequest, "Invalid file type. Only images are allowed")
		return
	}

	// Generate unique filename
	timestamp := time.Now().Unix()
	filename := fmt.Sprintf("%s_%d%s",
		strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename)),
		timestamp,
		filepath.Ext(header.Filename))

	// Create directory if not exists
	uploadDir := "static/organizational-structure"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create upload directory")
		return
	}

	// Save file
	filePath := filepath.Join(uploadDir, filename)
	dst, err := os.Create(filePath)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to save file")
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to save file")
		return
	}

	// Update database
	payload := &models.OrganizationalStructureImageUpdateRequest{
		ImageStructureFile: filename,
	}
	row, err := h.service.Update(payload)
	if err != nil {
		// Clean up uploaded file if database update fails
		os.Remove(filePath)
		respondWithError(w, http.StatusInternalServerError, "Failed to update structure image")
		return
	}

	response := models.OrganizationalStructureImageResponse{
		ImageStructureFile: row.ImageStructureFile,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
	respondWithJSON(w, http.StatusOK, response)
}
