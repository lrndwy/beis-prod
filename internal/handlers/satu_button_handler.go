package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
)

// SatuButtonHandler handles SATU BUTTON HTTP requests
type SatuButtonHandler struct {
	service  services.SatuButtonServiceInterface
	validate *validator.Validate
}

// NewSatuButtonHandler creates a new SATU BUTTON handler
func NewSatuButtonHandler(service services.SatuButtonServiceInterface) *SatuButtonHandler {
	return &SatuButtonHandler{
		service:  service,
		validate: validator.New(),
	}
}

// CreateButtonRequest creates a new button request (Client Endpoint)
func (h *SatuButtonHandler) CreateButtonRequest(w http.ResponseWriter, r *http.Request) {
	// Parse form data with max file size 10MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	// Create button request model
	nama := r.FormValue("nama")
	email := r.FormValue("email")
	whatsappNumber := r.FormValue("whatsapp_number")
	applicationDateStr := r.FormValue("application_date")
	intendedRecipient := r.FormValue("intended_recipient")
	needsNotes := r.FormValue("needs_notes")
	origin := r.FormValue("origin")
	address := r.FormValue("address")

	// Check required fields
	if nama == "" {
		http.Error(w, "Nama is required", http.StatusBadRequest)
		return
	}

	if applicationDateStr == "" {
		http.Error(w, "Application date is required", http.StatusBadRequest)
		return
	}

	// Parse application date
	applicationDate, err := time.Parse("2006-01-02", applicationDateStr)
	if err != nil {
		http.Error(w, "Invalid application date format. Use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	button := &models.SatuButton{
		Nama:              nama,
		Email:             email,
		WhatsAppNumber:    whatsappNumber,
		ApplicationDate:   applicationDate,
		IntendedRecipient: intendedRecipient,
		NeedsNotes:        needsNotes,
		Origin:            origin,
		Address:           address,
	}

	// Handle file uploads
	uploadDir := "./static/uploads/button-requests"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		http.Error(w, "Failed to create upload directory", http.StatusInternalServerError)
		return
	}

	// Upload KTP file
	if ktpFile, header, err := r.FormFile("ktp_file_path"); err == nil {
		defer ktpFile.Close()
		ktpPath, err := h.saveFile(ktpFile, header, uploadDir, "ktp")
		if err != nil {
			http.Error(w, "Failed to save KTP file: "+err.Error(), http.StatusInternalServerError)
			return
		}
		button.KtpFilePath = ktpPath
	}

	// Create button request
	if err := h.service.CreateButton(button); err != nil {
		http.Error(w, "Failed to create button request: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Transform to response format
	response := h.service.TransformToClientResponse([]*models.SatuButton{button})

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response[0])
}

// GetAllButtonRequests gets all button requests (Admin Endpoint)
func (h *SatuButtonHandler) GetAllButtonRequests(w http.ResponseWriter, r *http.Request) {
	// Get page and limit from query parameters
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	// Set default values
	page := 1
	limit := 10

	// Parse page
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	// Parse limit
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	// Get button requests from service
	buttons, total, err := h.service.GetAllButtons(page, limit)
	if err != nil {
		http.Error(w, "Failed to get button requests", http.StatusInternalServerError)
		return
	}

	// Transform to response format
	responseData := h.service.TransformToAdminResponse(buttons)

	// Create pagination info
	paginationInfo := map[string]interface{}{
		"page":  page,
		"limit": limit,
		"total": total,
	}

	// Create API response
	apiResponse := models.APIResponse{
		Success: true,
		Message: "Daftar data satu_button berhasil diambil",
		Data:    responseData,
	}

	// Create custom response with pagination
	response := map[string]interface{}{
		"success":    apiResponse.Success,
		"message":    apiResponse.Message,
		"data":       apiResponse.Data,
		"pagination": paginationInfo,
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// GetButtonRequestByID gets a single button request by ID (Admin Endpoint)
func (h *SatuButtonHandler) GetButtonRequestByID(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Get button request from service
	button, err := h.service.GetButtonByID(uint(id))
	if err != nil {
		http.Error(w, "Button request not found", http.StatusNotFound)
		return
	}

	// Transform to response format
	response := h.service.TransformToAdminResponse([]*models.SatuButton{button})

	// Create API response
	apiResponse := models.APIResponse{
		Success: true,
		Message: "Detail data satu_button berhasil diambil",
		Data:    response[0],
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(apiResponse)
}

// DeleteButtonRequest deletes a button request (Admin Endpoint)
func (h *SatuButtonHandler) DeleteButtonRequest(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Delete button request
	if err := h.service.DeleteButton(uint(id)); err != nil {
		http.Error(w, "Failed to delete button request", http.StatusInternalServerError)
		return
	}

	// Create response
	response := models.APIResponse{
		Success: true,
		Message: "SATU BUTTON request deleted successfully",
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// saveFile saves an uploaded file to the specified directory
func (h *SatuButtonHandler) saveFile(file multipart.File, header *multipart.FileHeader, uploadDir, fileType string) (string, error) {
	// Create a unique filename
	ext := filepath.Ext(header.Filename)
	timestamp := time.Now().Format("20060102150405")
	filename := fmt.Sprintf("%s_%s_%s%s", fileType, timestamp, strings.TrimSuffix(header.Filename, ext), ext)

	// Create the full file path
	filePath := filepath.Join(uploadDir, filename)

	// Create the file
	dst, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	// Copy the uploaded file to the destination file
	_, err = io.Copy(dst, file)
	if err != nil {
		return "", err
	}

	// Return the relative path for storage in database
	return "/" + strings.Replace(filePath, "\\", "/", -1), nil
}
