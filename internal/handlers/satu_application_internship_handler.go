package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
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

// SatuApplicationInternshipHandler handles internship application HTTP requests
type SatuApplicationInternshipHandler struct {
	service  services.SatuApplicationInternshipServiceInterface
	emailService services.EmailServiceInterface
	validate *validator.Validate
}

// NewSatuApplicationInternshipHandler creates a new internship application handler
func NewSatuApplicationInternshipHandler(service services.SatuApplicationInternshipServiceInterface, emailService services.EmailServiceInterface) *SatuApplicationInternshipHandler {
	return &SatuApplicationInternshipHandler{
		service:  service,
		emailService: emailService,
		validate: validator.New(),
	}
}

// GetApplicationByID gets a single internship application by ID Card Number (Client Endpoint)
func (h *SatuApplicationInternshipHandler) GetApplicationByID(w http.ResponseWriter, r *http.Request) {
	// Get ID Card Number from URL parameter
	idCardNumber := chi.URLParam(r, "id_card_number")
	if idCardNumber == "" {
		http.Error(w, "ID Card Number is required", http.StatusBadRequest)
		return
	}

	// Get application from service by ID Card Number
	application, err := h.service.GetApplicationByIDCardNumber(idCardNumber)
	if err != nil {
		http.Error(w, "Application not found", http.StatusNotFound)
		return
	}

	// Transform to response format
	response := h.service.TransformToClientResponse([]*models.SatuApplicationInternship{application})

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response[0])
}

// CreateApplication creates a new internship application (Client Endpoint)
func (h *SatuApplicationInternshipHandler) CreateApplication(w http.ResponseWriter, r *http.Request) {
	// Parse form data with max file size 10MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	// Create application model
	fullName := r.FormValue("full_name")
	idCardNumber := r.FormValue("id_card_number")
	universityName := r.FormValue("university_name")
	major := r.FormValue("major")
	email := r.FormValue("email")
	whatsappNumber := r.FormValue("whatsapp_number")
	appliedPosition := r.FormValue("applied_position")

	// Log form values for debugging
	log.Printf("DEBUG: Form values - fullName: %s, idCardNumber: %s, universityName: %s, major: %s, email: %s, whatsappNumber: %s, appliedPosition: %s",
		fullName, idCardNumber, universityName, major, email, whatsappNumber, appliedPosition)

	// Check required fields
	if fullName == "" || idCardNumber == "" || universityName == "" || major == "" || email == "" || whatsappNumber == "" || appliedPosition == "" {
		log.Printf("ERROR: Missing required field(s)")
		http.Error(w, "All required fields must be filled", http.StatusBadRequest)
		return
	}

	application := &models.SatuApplicationInternship{
		FullName:       fullName,
		IDCardNumber:   idCardNumber,
		UniversityName: universityName,
		Major:          major,
		Email:          email,
		WhatsAppNumber: whatsappNumber,
		AppliedPosition: appliedPosition,
	}

	// Log application data for debugging
	log.Printf("DEBUG: Creating application with data: %+v", application)

	// Parse dates
	startDateStr := r.FormValue("internship_start_date")
	endDateStr := r.FormValue("internship_end_date")

	log.Printf("DEBUG: Date strings - startDate: %s, endDate: %s", startDateStr, endDateStr)

	if startDateStr == "" || endDateStr == "" {
		log.Printf("ERROR: Missing required date(s)")
		http.Error(w, "Internship start date and end date are required", http.StatusBadRequest)
		return
	}

	startDate, err := h.service.ParseDate(startDateStr)
	if err != nil {
		log.Printf("ERROR: Invalid internship start date format: %v", err)
		http.Error(w, "Invalid internship start date format", http.StatusBadRequest)
		return
	}
	application.InternshipStartDate = startDate

	endDate, err := h.service.ParseDate(endDateStr)
	if err != nil {
		log.Printf("ERROR: Invalid internship end date format: %v", err)
		http.Error(w, "Invalid internship end date format", http.StatusBadRequest)
		return
	}
	application.InternshipEndDate = endDate

	// Validate that end date is after start date
	if endDate.Before(startDate) {
		log.Printf("ERROR: End date is before start date")
		http.Error(w, "Internship end date must be after start date", http.StatusBadRequest)
		return
	}

	log.Printf("DEBUG: Parsed dates - startDate: %v, endDate: %v", startDate, endDate)

	// Handle file uploads
	uploadDir := "./static/uploads/internship-applications"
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
		application.KtpFilePath = &ktpPath
	}

	// Upload Student Card file
	if studentCardFile, header, err := r.FormFile("student_card_file_path"); err == nil {
		defer studentCardFile.Close()
		studentCardPath, err := h.saveFile(studentCardFile, header, uploadDir, "student_card")
		if err != nil {
			http.Error(w, "Failed to save student card file: "+err.Error(), http.StatusInternalServerError)
			return
		}
		application.StudentCardFilePath = &studentCardPath
	}

	// Upload Recommendation Letter file
	if recommendationFile, header, err := r.FormFile("recommendation_letter_file_path"); err == nil {
		defer recommendationFile.Close()
		recommendationPath, err := h.saveFile(recommendationFile, header, uploadDir, "recommendation_letter")
		if err != nil {
			http.Error(w, "Failed to save recommendation letter file: "+err.Error(), http.StatusInternalServerError)
			return
		}
		application.RecommendationLetterFilePath = &recommendationPath
	}

	// Create application
	log.Printf("DEBUG: Calling service.CreateApplication")
	if err := h.service.CreateApplication(application); err != nil {
		log.Printf("ERROR: Failed to create application: %v", err)
		http.Error(w, "Failed to create application: "+err.Error(), http.StatusInternalServerError)
		return
	}
	log.Printf("DEBUG: Application created successfully")

	// Send email notification to admin about new application
	if err := h.emailService.SendNewApplicationNotification(application); err != nil {
		// Log error but don't fail the request
		log.Printf("ERROR: Failed to send new application email notification: %v", err)
	}

	// Send confirmation email to user
	if err := h.emailService.SendApplicationConfirmationEmail(application); err != nil {
		// Log error but don't fail the request
		log.Printf("ERROR: Failed to send application confirmation email: %v", err)
	}

	// Transform to response format
	response := h.service.TransformToClientResponse([]*models.SatuApplicationInternship{application})

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response[0])
}

// UpdateApplication updates an existing internship application by ID Card Number (Client Endpoint)
func (h *SatuApplicationInternshipHandler) UpdateApplication(w http.ResponseWriter, r *http.Request) {
	// Get ID Card Number from URL parameter
	idCardNumber := chi.URLParam(r, "id_card_number")
	if idCardNumber == "" {
		http.Error(w, "ID Card Number is required", http.StatusBadRequest)
		return
	}

	// Get existing application by ID Card Number
	application, err := h.service.GetApplicationByIDCardNumber(idCardNumber)
	if err != nil {
		http.Error(w, "Application not found", http.StatusNotFound)
		return
	}

	// Parse form data with max file size 10MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	// Update application fields from form data
	if fullName := r.FormValue("full_name"); fullName != "" {
		application.FullName = fullName
	}
	if idCardNumber := r.FormValue("id_card_number"); idCardNumber != "" {
		application.IDCardNumber = idCardNumber
	}
	if universityName := r.FormValue("university_name"); universityName != "" {
		application.UniversityName = universityName
	}
	if major := r.FormValue("major"); major != "" {
		application.Major = major
	}
	if email := r.FormValue("email"); email != "" {
		application.Email = email
	}
	if whatsappNumber := r.FormValue("whatsapp_number"); whatsappNumber != "" {
		application.WhatsAppNumber = whatsappNumber
	}
	if appliedPosition := r.FormValue("applied_position"); appliedPosition != "" {
		application.AppliedPosition = appliedPosition
	}

	// Parse dates
	if startDateStr := r.FormValue("internship_start_date"); startDateStr != "" {
		startDate, err := h.service.ParseDate(startDateStr)
		if err != nil {
			http.Error(w, "Invalid internship start date format", http.StatusBadRequest)
			return
		}
		application.InternshipStartDate = startDate
	}

	if endDateStr := r.FormValue("internship_end_date"); endDateStr != "" {
		endDate, err := h.service.ParseDate(endDateStr)
		if err != nil {
			http.Error(w, "Invalid internship end date format", http.StatusBadRequest)
			return
		}
		application.InternshipEndDate = endDate
	}

	// Handle file uploads
	uploadDir := "./static/uploads/internship-applications"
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
		application.KtpFilePath = &ktpPath
	}

	// Upload Student Card file
	if studentCardFile, header, err := r.FormFile("student_card_file_path"); err == nil {
		defer studentCardFile.Close()
		studentCardPath, err := h.saveFile(studentCardFile, header, uploadDir, "student_card")
		if err != nil {
			http.Error(w, "Failed to save student card file: "+err.Error(), http.StatusInternalServerError)
			return
		}
		application.StudentCardFilePath = &studentCardPath
	}

	// Upload Recommendation Letter file
	if recommendationFile, header, err := r.FormFile("recommendation_letter_file_path"); err == nil {
		defer recommendationFile.Close()
		recommendationPath, err := h.saveFile(recommendationFile, header, uploadDir, "recommendation_letter")
		if err != nil {
			http.Error(w, "Failed to save recommendation letter file: "+err.Error(), http.StatusInternalServerError)
			return
		}
		application.RecommendationLetterFilePath = &recommendationPath
	}

	// Reset status to pending and notes to empty when user updates application
	application.Status = "pending"
	application.Notes = nil

	// Update application
	if err := h.service.UpdateApplication(application); err != nil {
		http.Error(w, "Failed to update application", http.StatusInternalServerError)
		return
	}

	// Send email notification to admin about updated application
	if err := h.emailService.SendUpdatedApplicationNotification(application); err != nil {
		// Log error but don't fail the request
		log.Printf("ERROR: Failed to send updated application email notification: %v", err)
	}

	// Send confirmation email to user
	if err := h.emailService.SendApplicationConfirmationEmail(application); err != nil {
		// Log error but don't fail the request
		log.Printf("ERROR: Failed to send application confirmation email: %v", err)
	}

	// Transform to response format
	response := h.service.TransformToClientResponse([]*models.SatuApplicationInternship{application})

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response[0])
}

// GetAllApplications gets all internship applications (Admin Endpoint)
func (h *SatuApplicationInternshipHandler) GetAllApplications(w http.ResponseWriter, r *http.Request) {
	// Get page and limit from query parameters
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	status := r.URL.Query().Get("status")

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

	// Get applications from service
	applications, total, err := h.service.GetAllApplications(page, limit, status)
	if err != nil {
		http.Error(w, "Failed to get applications", http.StatusInternalServerError)
		return
	}

	// Transform to response format
	responseData := h.service.TransformToAdminResponse(applications)

	// Create pagination
	var pagination *models.Pagination
	if page*limit < int(total) {
		nextURL := "/v2/admin/internship-applications?page=" + strconv.Itoa(page+1)
		if limit != 10 {
			nextURL += "&limit=" + strconv.Itoa(limit)
		}
		if status != "" {
			nextURL += "&status=" + status
		}
		pagination = &models.Pagination{
			Next: nextURL,
		}
	}

	// Create API response
	apiResponse := models.APIResponse{
		Success:    true,
		Message:    "Internship applications retrieved successfully",
		Data:       responseData,
		Pagination: pagination,
		Total:      &total,
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(apiResponse)
}

// GetApplicationByIDAdmin gets a single internship application by ID (Admin Endpoint)
func (h *SatuApplicationInternshipHandler) GetApplicationByIDAdmin(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Get application from service
	application, err := h.service.GetApplicationByID(uint(id))
	if err != nil {
		http.Error(w, "Application not found", http.StatusNotFound)
		return
	}

	// Transform to response format
	response := h.service.TransformToAdminResponse([]*models.SatuApplicationInternship{application})

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response[0])
}

// UpdateApplicationAdmin updates an existing internship application (Admin Endpoint)
func (h *SatuApplicationInternshipHandler) UpdateApplicationAdmin(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Get existing application
	application, err := h.service.GetApplicationByID(uint(id))
	if err != nil {
		http.Error(w, "Application not found", http.StatusNotFound)
		return
	}

	// Parse form data with max file size 10MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	// Update application fields from form data
	if status := r.FormValue("status"); status != "" {
		application.Status = status
	}
	if notes := r.FormValue("notes"); notes != "" {
		application.Notes = &notes
	}

	// Handle file upload for internship acceptance letter
	uploadDir := "./static/uploads/internship-applications"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		http.Error(w, "Failed to create upload directory", http.StatusInternalServerError)
		return
	}

	// Upload Internship Acceptance Letter file
	if acceptanceFile, header, err := r.FormFile("internship_acceptance_letter_file_path"); err == nil {
		defer acceptanceFile.Close()
		acceptancePath, err := h.saveFile(acceptanceFile, header, uploadDir, "acceptance_letter")
		if err != nil {
			http.Error(w, "Failed to save acceptance letter file: "+err.Error(), http.StatusInternalServerError)
			return
		}
		application.InternshipAcceptanceLetterPath = &acceptancePath
	}

	// Update application
	if err := h.service.UpdateApplication(application); err != nil {
		http.Error(w, "Failed to update application", http.StatusInternalServerError)
		return
	}

	// Send email based on status change
	if application.Status == "rejected" {
		// Get base URL from environment or use default
		baseURL := os.Getenv("BASE_URL")
		if baseURL == "" {
			baseURL = "http://localhost:3000" // Default for development
		}

		// Send rejection email to user
		if err := h.emailService.SendRejectionEmail(application, baseURL); err != nil {
			// Log error but don't fail the request
			log.Printf("ERROR: Failed to send rejection email: %v", err)
		}
	} else if application.Status == "approved" {
		// Send acceptance email to user
		if err := h.emailService.SendAcceptanceEmail(application); err != nil {
			// Log error but don't fail the request
			log.Printf("ERROR: Failed to send acceptance email: %v", err)
		}
	}

	// Transform to response format
	response := h.service.TransformToAdminResponse([]*models.SatuApplicationInternship{application})

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response[0])
}

// DeleteApplication deletes an internship application (Admin Endpoint)
func (h *SatuApplicationInternshipHandler) DeleteApplication(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Delete application
	if err := h.service.DeleteApplication(uint(id)); err != nil {
		http.Error(w, "Failed to delete application", http.StatusInternalServerError)
		return
	}

	// Create response
	response := models.APIResponse{
		Success: true,
		Message: "Internship application deleted successfully",
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// saveFile saves an uploaded file to the specified directory
func (h *SatuApplicationInternshipHandler) saveFile(file multipart.File, header *multipart.FileHeader, uploadDir, fileType string) (string, error) {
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
