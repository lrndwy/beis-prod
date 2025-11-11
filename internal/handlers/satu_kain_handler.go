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

// SatuKainHandler handles SATU KAIN HTTP requests
type SatuKainHandler struct {
	service  services.SatuKainServiceInterface
	validate *validator.Validate
}

// NewSatuKainHandler creates a new SATU KAIN handler
func NewSatuKainHandler(service services.SatuKainServiceInterface) *SatuKainHandler {
	return &SatuKainHandler{
		service:  service,
		validate: validator.New(),
	}
}

// GetKainRequestByID gets a single kain request by ID (Client Endpoint)
func (h *SatuKainHandler) GetKainRequestByID(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Get kain request from service
	kain, err := h.service.GetKainByID(uint(id))
	if err != nil {
		http.Error(w, "Kain request not found", http.StatusNotFound)
		return
	}

	// Transform to response format
	response := h.service.TransformToClientResponse([]*models.SatuKain{kain})

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response[0])
}

// CreateKainRequest creates a new kain request (Client Endpoint)
func (h *SatuKainHandler) CreateKainRequest(w http.ResponseWriter, r *http.Request) {
	// Parse form data with max file size 10MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	// Create kain request model
	fullName := r.FormValue("full_name")
	company := r.FormValue("company")
	position := r.FormValue("position")
	email := r.FormValue("email")
	whatsappNumber := r.FormValue("whatsapp_number")
	reason := r.FormValue("reason")
	companyAddress := r.FormValue("company_address")

	// Check required fields
	if fullName == "" {
		http.Error(w, "Full name is required", http.StatusBadRequest)
		return
	}

	kain := &models.SatuKain{
		FullName:       fullName,
		Company:        company,
		Position:       position,
		Email:          email,
		WhatsAppNumber: whatsappNumber,
		Reason:         reason,
		CompanyAddress: companyAddress,
	}

	// Handle file uploads
	uploadDir := "./static/uploads/kain-requests"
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
		kain.KtpFilePath = ktpPath
	}

	// Upload Request Letter file
	if requestFile, header, err := r.FormFile("request_letter_file_path"); err == nil {
		defer requestFile.Close()
		requestPath, err := h.saveFile(requestFile, header, uploadDir, "request_letter")
		if err != nil {
			http.Error(w, "Failed to save request letter file: "+err.Error(), http.StatusInternalServerError)
			return
		}
		kain.RequestLetterFilePath = requestPath
	}

	// Create kain request
	if err := h.service.CreateKain(kain); err != nil {
		http.Error(w, "Failed to create kain request: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Transform to response format
	response := h.service.TransformToClientResponse([]*models.SatuKain{kain})

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response[0])
}

// GetAllKainRequests gets all kain requests (Admin Endpoint)
func (h *SatuKainHandler) GetAllKainRequests(w http.ResponseWriter, r *http.Request) {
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

	// Get kain requests from service
	kains, total, err := h.service.GetAllKains(page, limit)
	if err != nil {
		http.Error(w, "Failed to get kain requests", http.StatusInternalServerError)
		return
	}

	// Transform to response format
	responseData := h.service.TransformToAdminResponse(kains)

	// Create pagination - always include pagination object
	pagination := &models.Pagination{}

	// Calculate previous page URL
	if page > 1 {
		prevURL := "/v2/admin/kain-requests?page=" + strconv.Itoa(page-1)
		if limit != 10 {
			prevURL += "&limit=" + strconv.Itoa(limit)
		}
		pagination.Prev = prevURL
	}

	// Calculate next page URL
	if page*limit < int(total) {
		nextURL := "/v2/admin/kain-requests?page=" + strconv.Itoa(page+1)
		if limit != 10 {
			nextURL += "&limit=" + strconv.Itoa(limit)
		}
		pagination.Next = nextURL
	}

	// Create API response
	apiResponse := models.APIResponse{
		Success:    true,
		Message:    "Kain requests retrieved successfully",
		Data:       responseData,
		Pagination: pagination,
		Total:      &total,
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(apiResponse)
}

// GetKainRequestByIDAdmin gets a single kain request by ID (Admin Endpoint)
func (h *SatuKainHandler) GetKainRequestByIDAdmin(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Get kain request from service
	kain, err := h.service.GetKainByID(uint(id))
	if err != nil {
		http.Error(w, "Kain request not found", http.StatusNotFound)
		return
	}

	// Transform to response format
	response := h.service.TransformToAdminResponse([]*models.SatuKain{kain})

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response[0])
}

// UpdateKainRequestAdmin updates an existing kain request (Admin Endpoint)
func (h *SatuKainHandler) UpdateKainRequestAdmin(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Get existing kain request
	kain, err := h.service.GetKainByID(uint(id))
	if err != nil {
		http.Error(w, "Kain request not found", http.StatusNotFound)
		return
	}

	// Parse form data with max file size 10MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	// Handle file upload for kain letter
	uploadDir := "./static/uploads/kain-requests"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		http.Error(w, "Failed to create upload directory", http.StatusInternalServerError)
		return
	}

	// Upload Kain Letter file
	if kainFile, header, err := r.FormFile("kain_letter_file_path"); err == nil {
		defer kainFile.Close()
		kainPath, err := h.saveFile(kainFile, header, uploadDir, "kain_letter")
		if err != nil {
			http.Error(w, "Failed to save kain letter file: "+err.Error(), http.StatusInternalServerError)
			return
		}
		kain.KainLetterFilePath = &kainPath
	}

	// Update kain request
	if err := h.service.UpdateKain(kain); err != nil {
		http.Error(w, "Failed to update kain request", http.StatusInternalServerError)
		return
	}

	// Transform to response format
	response := h.service.TransformToAdminResponse([]*models.SatuKain{kain})

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response[0])
}

// DeleteKainRequest deletes a kain request (Admin Endpoint)
func (h *SatuKainHandler) DeleteKainRequest(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Delete kain request
	if err := h.service.DeleteKain(uint(id)); err != nil {
		http.Error(w, "Failed to delete kain request", http.StatusInternalServerError)
		return
	}

	// Create response
	response := models.APIResponse{
		Success: true,
		Message: "Kain request deleted successfully",
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// saveFile saves an uploaded file to the specified directory
func (h *SatuKainHandler) saveFile(file multipart.File, header *multipart.FileHeader, uploadDir, fileType string) (string, error) {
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
