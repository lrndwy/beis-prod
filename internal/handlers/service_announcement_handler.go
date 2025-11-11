package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"net/http"
	"os"
	"strings"
)

// -------------------------- ServiceAnnouncementHandler ---------------------------

// ServiceAnnouncementHandler handles service announcement requests
type ServiceAnnouncementHandler struct {
	service services.ServiceAnnouncementServiceInterface
}

func NewServiceAnnouncementHandler(service services.ServiceAnnouncementServiceInterface) *ServiceAnnouncementHandler {
	return &ServiceAnnouncementHandler{service: service}
}

// GetServiceAnnouncement (client) GET /v2/service-announcement
func (h *ServiceAnnouncementHandler) GetServiceAnnouncement(w http.ResponseWriter, r *http.Request) {
	row, err := h.service.Get()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get service announcement")
		return
	}

	// Map to client response
	resp := models.ServiceAnnouncementResponse{
		Content:   row.Content,
		PdfFile:   row.PdfFile,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Service announcement retrieved successfully",
		Data:    resp,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetAdminServiceAnnouncement (admin) GET /v2/admin/service-announcement
func (h *ServiceAnnouncementHandler) GetAdminServiceAnnouncement(w http.ResponseWriter, r *http.Request) {
	row, err := h.service.Get()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get service announcement")
		return
	}

	// Map to admin response
	resp := models.ServiceAnnouncementAdminResponse{
		Content:   row.Content,
		PdfFile:   row.PdfFile,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Service announcement retrieved successfully",
		Data:    resp,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// UpdateAdminServiceAnnouncement (admin) PUT /v2/admin/service-announcement
func (h *ServiceAnnouncementHandler) UpdateAdminServiceAnnouncement(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form
	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10MB
		respondWithError(w, http.StatusBadRequest, "Failed to parse form data")
		return
	}

	// Read fields from form
	content := r.FormValue("content")
	pdfFile := r.FormValue("pdf_file") // fallback if no file uploaded

	// Handle file upload for pdf_file
	file, header, err := r.FormFile("pdf_file")
	if err == nil {
		// File uploaded, process it
		defer file.Close()

		// Validate file type (PDF)
		contentType := header.Header.Get("Content-Type")
		if contentType != "application/pdf" && !strings.HasSuffix(strings.ToLower(header.Filename), ".pdf") {
			respondWithError(w, http.StatusBadRequest, "Invalid file type. Only PDF files are allowed")
			return
		}

		// Use saveUploadedFile function to get full path
		uploadDir := "static/service-announcement"
		savedPdfFile, err := saveUploadedFile(header, uploadDir)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to save file: "+err.Error())
			return
		}

		// Update pdfFile with the full path
		pdfFile = savedPdfFile
	}

	// Get existing record
	existing, err := h.service.Get()
	if err != nil {
		// Clean up uploaded file if getting existing record fails
		if pdfFile != "" && !strings.HasPrefix(pdfFile, "http") {
			// Remove leading slash if present
			filePath := strings.TrimPrefix(pdfFile, "/")
			os.Remove(filePath)
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to get existing service announcement")
		return
	}

	// Create update payload
	update := &models.ServiceAnnouncement{
		Content:   content,
		PdfFile:   pdfFile,
		CreatedAt: existing.CreatedAt, // Preserve original created_at
	}

	// Update the record
	row, err := h.service.Update(update)
	if err != nil {
		// Clean up uploaded file if database update fails
		if pdfFile != "" && !strings.HasPrefix(pdfFile, "http") {
			// Remove leading slash if present
			filePath := strings.TrimPrefix(pdfFile, "/")
			os.Remove(filePath)
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to update service announcement")
		return
	}

	// Map to admin response
	resp := models.ServiceAnnouncementAdminResponse{
		Content:   row.Content,
		PdfFile:   row.PdfFile,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Service announcement updated successfully",
		Data:    resp,
	}
	respondWithJSON(w, http.StatusOK, response)
}
