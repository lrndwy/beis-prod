package handlers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"backend-go-chi/internal/utils"
)

// SatuInternalServiceHandler handles satu_internal_service endpoints
type SatuInternalServiceHandler struct {
	satuInternalServiceService services.SatuInternalServiceServiceInterface
}

// NewSatuInternalServiceHandler creates a new satu_internal_service handler
func NewSatuInternalServiceHandler(
	satuInternalServiceService services.SatuInternalServiceServiceInterface,
) *SatuInternalServiceHandler {
	return &SatuInternalServiceHandler{
		satuInternalServiceService: satuInternalServiceService,
	}
}

// GetSatuInternalServices handles GET /v2/satu-internal-services (Client)
func (h *SatuInternalServiceHandler) GetSatuInternalServices(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	category := r.URL.Query().Get("category")

	// Validate category if provided
	if category != "" {
		validCategories := []string{"kepegawaian", "umum", "keuangan"}
		valid := false
		for _, validCategory := range validCategories {
			if category == validCategory {
				valid = true
				break
			}
		}
		if !valid {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Invalid category. Valid categories are: kepegawaian, umum, keuangan",
			})
			return
		}
	}

	// Get all services without pagination
	services, err := h.satuInternalServiceService.GetAllServicesWithoutPagination(category)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve satu internal services",
			Error:   err.Error(),
		})
		return
	}

	// Transform to client response
	clientServices := h.satuInternalServiceService.TransformToClientResponse(services)

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Message: "Satu internal services retrieved successfully",
		Data:    clientServices,
	})
}



// GetSatuInternalServicesForHomePage handles GET /v2/satu-internal-services/home (Client)
func (h *SatuInternalServiceHandler) GetSatuInternalServicesForHomePage(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	// Set defaults
	page := 1
	limit := 10

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	// Get services for home page
	services, total, err := h.satuInternalServiceService.GetServicesForHomePage(page, limit)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve home page services",
			Error:   err.Error(),
		})
		return
	}

	// Transform to client response
	clientServices := h.satuInternalServiceService.TransformToClientResponse(services)

	// Build pagination
	pagination := buildPagination(r, page, limit, total)

	render.JSON(w, r, models.APIResponse{
		Success:    true,
		Message:    "Home page services retrieved successfully",
		Data:       clientServices,
		Pagination: pagination,
		Total:      &total,
	})
}

// GetSatuInternalServiceByID handles GET /v2/satu-internal-services/:id (Client)
func (h *SatuInternalServiceHandler) GetSatuInternalServiceByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid service ID",
		})
		return
	}

	// Get service
	service, err := h.satuInternalServiceService.GetServiceByID(uint(id))
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Satu internal service not found",
			Error:   err.Error(),
		})
		return
	}

	// Transform to client response
	clientService := models.SatuInternalServiceResponse{
		ID:             service.ID,
		Title:          service.Title,
		Category:       service.Category,
		Image:          service.Image,
		Description:    service.Description,
		PublishedDate:  service.PublishedDate,
		ServiceType:    service.ServiceType,
		URL:            service.URL,
		PdfFilePath:    service.PdfFilePath,
		ShowInHomePage: service.ShowInHomePage,
		CreatedAt:      service.CreatedAt,
		UpdatedAt:      service.UpdatedAt,
	}

	render.JSON(w, r, clientService)
}

// GetAdminSatuInternalServices handles GET /v2/admin/satu-internal-services (Admin)
func (h *SatuInternalServiceHandler) GetAdminSatuInternalServices(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	category := r.URL.Query().Get("category")
	title := r.URL.Query().Get("title")

	// Set defaults
	page := 1
	limit := 10

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	// Validate category if provided
	if category != "" {
		validCategories := []string{"kepegawaian", "umum", "keuangan"}
		valid := false
		for _, validCategory := range validCategories {
			if category == validCategory {
				valid = true
				break
			}
		}
		if !valid {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Invalid category. Valid categories are: kepegawaian, umum, keuangan",
			})
			return
		}
	}

	// Get all services with title filter
	services, total, err := h.satuInternalServiceService.GetAllServicesWithFilter(page, limit, category, title)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve satu internal services",
			Error:   err.Error(),
		})
		return
	}

	// Transform to admin response
	adminServices := h.satuInternalServiceService.TransformToAdminResponse(services)

	// Build pagination
	pagination := buildPagination(r, page, limit, total)

	render.JSON(w, r, models.APIResponse{
		Success:    true,
		Message:    "Satu internal services retrieved successfully",
		Data:       adminServices,
		Pagination: pagination,
		Total:      &total,
	})
}

// GetAdminSatuInternalServiceByID handles GET /v2/admin/satu-internal-services/:id (Admin)
func (h *SatuInternalServiceHandler) GetAdminSatuInternalServiceByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid service ID",
		})
		return
	}

	// Get service
	service, err := h.satuInternalServiceService.GetServiceByID(uint(id))
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Satu internal service not found",
			Error:   err.Error(),
		})
		return
	}

	// Transform to admin response
	adminService := models.SatuInternalServiceAdminResponse{
		ID:             service.ID,
		Title:          service.Title,
		Category:       service.Category,
		Image:          service.Image,
		Description:    service.Description,
		PublishedDate:  service.PublishedDate,
		ServiceType:    service.ServiceType,
		URL:            service.URL,
		PdfFilePath:    service.PdfFilePath,
		ShowInHomePage: service.ShowInHomePage,
		CreatedAt:      service.CreatedAt,
		UpdatedAt:      service.UpdatedAt,
	}

	render.JSON(w, r, adminService)
}

// CreateSatuInternalService handles POST /v2/admin/satu-internal-services (Admin)
func (h *SatuInternalServiceHandler) CreateSatuInternalService(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")

	if strings.Contains(contentType, "multipart/form-data") {
		var request models.SatuInternalServiceFormRequest
		// Log timing for multipart form parsing
		startTime := time.Now()
		log.Printf("[DEBUG] Starting multipart form parsing for SATU Internal Service")

		// Create context with timeout for multipart form parsing
		ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
		defer cancel()
		r = r.WithContext(ctx)

		// Parse multipart form data with timeout protection
		if err := r.ParseMultipartForm(32 << 20); err != nil { // 32MB limit
			duration := time.Since(startTime)
			log.Printf("[ERROR] Failed to parse multipart form after %v. Error: %v", duration, err)

			// Check if it's a timeout error
			if ctx.Err() == context.DeadlineExceeded {
				render.JSON(w, r, models.APIResponse{
					Success: false,
					Message: "File upload timeout. Please try again with a smaller file or check your connection.",
					Error:   "Upload timeout exceeded",
				})
				return
			}

			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Failed to parse multipart form",
				Error:   err.Error(),
			})
			return
		}

		duration := time.Since(startTime)
		log.Printf("[DEBUG] Multipart form parsing completed successfully in %v", duration)

		// Handle file upload for image
		var imageURL string
		if imageFile, imageHeader, err := r.FormFile("image_file"); err == nil {
			defer imageFile.Close()

			// Save image file
			uploadDir := "static/satu-internal-service/images"
			log.Printf("[DEBUG] Starting image file save process")
			savedImageURL, err := saveUploadedFile(imageHeader, uploadDir)
			if err != nil {
				log.Printf("[ERROR] Failed to save image file: %v", err)
				render.JSON(w, r, models.APIResponse{
					Success: false,
					Message: "Failed to save image file: " + err.Error(),
				})
				return
			}
			imageURL = savedImageURL
			log.Printf("[DEBUG] Image file uploaded successfully. URL: %s", imageURL)
		} else {
			fmt.Printf("DEBUG: No image file uploaded. Error: %v\n", err)
		}

		// Handle file upload for PDF
		var pdfFilePath string
		if pdfFile, pdfHeader, err := r.FormFile("pdf_file"); err == nil {
			defer pdfFile.Close()

			// Save PDF file
			pdfUploadDir := "static/satu-internal-service/pdfs"
			log.Printf("[DEBUG] Starting PDF file save process")
			savedPdfURL, err := saveUploadedFile(pdfHeader, pdfUploadDir)
			if err != nil {
				log.Printf("[ERROR] Failed to save PDF file: %v", err)
				render.JSON(w, r, models.APIResponse{
					Success: false,
					Message: "Failed to save PDF file: " + err.Error(),
				})
				return
			}
			pdfFilePath = savedPdfURL
			log.Printf("[DEBUG] PDF file uploaded successfully. URL: %s", pdfFilePath)
		} else {
			fmt.Printf("DEBUG: No PDF file uploaded. Error: %v\n", err)
		}

		// Get form values
		request = models.SatuInternalServiceFormRequest{
			Title:         r.FormValue("title"),
			Category:      r.FormValue("category"),
			Image:         imageURL, // Use uploaded file URL if available
			Description:   r.FormValue("description"),
			ServiceType:   r.FormValue("service_type"),
			URL:           r.FormValue("url"),
			PdfFilePath:   pdfFilePath, // Use uploaded PDF file path if available
		}

		// If no file uploaded, check for image URL from form
		if imageURL == "" {
			request.Image = r.FormValue("image")
		}

		// If no PDF file uploaded, check for PDF file path from form
		if pdfFilePath == "" {
			request.PdfFilePath = r.FormValue("pdf_file_path")
		}

		// Parse ShowInHomePage if provided
		if showInHomeStr := r.FormValue("show_in_home_page"); showInHomeStr != "" {
			if showInHome, err := strconv.ParseBool(showInHomeStr); err == nil {
				request.ShowInHomePage = &showInHome
			}
		} else {
			// Default to false if not provided
			falseVal := false
			request.ShowInHomePage = &falseVal
		}

		// Parse PublishedDate if provided - store as string for form request
		if publishedDateStr := r.FormValue("published_date"); publishedDateStr != "" {
			request.PublishedDate = publishedDateStr
		}

		// Validate form request
		if err := validate.Struct(&request); err != nil {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Validation failed",
				Error:   err.Error(),
			})
			return
		}

		// Create service from request
		service := models.SatuInternalService{
			Title:          request.Title,
			Category:       request.Category,
			Image:          request.Image,
			Description:    request.Description,
			ServiceType:    request.ServiceType,
			URL:            utils.NormalizeURL(request.URL),
			PdfFilePath:    request.PdfFilePath,
		}

		// Parse PublishedDate if provided
		if request.PublishedDate != "" {
			if publishedDate, err := time.Parse("2006-01-02T15:04:05Z07:00", request.PublishedDate); err == nil {
				service.PublishedDate = &publishedDate
			} else if publishedDate, err := time.Parse("2006-01-02", request.PublishedDate); err == nil {
				service.PublishedDate = &publishedDate
			}
		}

		// Set ShowInHomePage from request (default to false if not provided)
		if request.ShowInHomePage != nil {
			service.ShowInHomePage = *request.ShowInHomePage
		} else {
			service.ShowInHomePage = false
		}

		// Create service
		if err := h.satuInternalServiceService.CreateService(&service); err != nil {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Failed to create satu internal service",
				Error:   err.Error(),
			})
			return
		}

		render.JSON(w, r, models.APIResponse{
			Success: true,
			Message: "Satu Internal Service created successfully",
			Data:    service,
		})
		return
	} else {
		// Parse JSON request
		var jsonRequest models.SatuInternalServiceRequest
		if err := render.DecodeJSON(r.Body, &jsonRequest); err != nil {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Invalid request body",
				Error:   err.Error(),
			})
			return
		}

		// Validate JSON request
		if err := validate.Struct(&jsonRequest); err != nil {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Validation failed",
				Error:   err.Error(),
			})
			return
		}

		// Create service from JSON request
		service := models.SatuInternalService{
			Title:          jsonRequest.Title,
			Category:       jsonRequest.Category,
			Image:          jsonRequest.Image,
			Description:    jsonRequest.Description,
			PublishedDate:  jsonRequest.PublishedDate,
			ServiceType:    jsonRequest.ServiceType,
			URL:            utils.NormalizeURL(jsonRequest.URL),
			PdfFilePath:    jsonRequest.PdfFilePath,
		}

		// Set ShowInHomePage from request (default to false if not provided)
		if jsonRequest.ShowInHomePage != nil {
			service.ShowInHomePage = *jsonRequest.ShowInHomePage
		} else {
			service.ShowInHomePage = false
		}

		// Create service
		if err := h.satuInternalServiceService.CreateService(&service); err != nil {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Failed to create satu internal service",
				Error:   err.Error(),
			})
			return
		}

		render.JSON(w, r, models.APIResponse{
			Success: true,
			Message: "Satu Internal Service created successfully",
			Data:    service,
		})
		return
	}
}

// UpdateSatuInternalService handles PUT /v2/admin/satu-internal-services/:id (Admin)
func (h *SatuInternalServiceHandler) UpdateSatuInternalService(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid service ID",
		})
		return
	}

	// Get existing service first
	existingService, err := h.satuInternalServiceService.GetServiceByID(uint(id))
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Satu internal service not found",
			Error:   err.Error(),
		})
		return
	}

	var request models.SatuInternalServiceUpdateRequest
	contentType := r.Header.Get("Content-Type")

	if strings.Contains(contentType, "multipart/form-data") {
		// Log timing for multipart form parsing
		startTime := time.Now()
		log.Printf("[DEBUG] Starting multipart form parsing for SATU Internal Service UPDATE")

		// Create context with timeout for multipart form parsing
		ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
		defer cancel()
		r = r.WithContext(ctx)

		// Parse multipart form data with timeout protection
		if err := r.ParseMultipartForm(32 << 20); err != nil { // 32MB limit
			duration := time.Since(startTime)
			log.Printf("[ERROR] Failed to parse multipart form after %v. Error: %v", duration, err)

			// Check if it's a timeout error
			if ctx.Err() == context.DeadlineExceeded {
				render.JSON(w, r, models.APIResponse{
					Success: false,
					Message: "File upload timeout. Please try again with a smaller file or check your connection.",
					Error:   "Upload timeout exceeded",
				})
				return
			}

			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Failed to parse multipart form",
				Error:   err.Error(),
			})
			return
		}

		duration := time.Since(startTime)
		log.Printf("[DEBUG] Multipart form parsing completed successfully in %v", duration)

		// Handle file upload for image
		var imageURL string
		if imageFile, imageHeader, err := r.FormFile("image_file"); err == nil {
			defer imageFile.Close()

			// Save image file
			uploadDir := "static/satu-internal-service/images"
			log.Printf("[DEBUG] UPDATE: Starting image file save process")
			savedImageURL, err := saveUploadedFile(imageHeader, uploadDir)
			if err != nil {
				log.Printf("[ERROR] UPDATE: Failed to save image file: %v", err)
				render.JSON(w, r, models.APIResponse{
					Success: false,
					Message: "Failed to save image file: " + err.Error(),
				})
				return
			}
			imageURL = savedImageURL
			log.Printf("[DEBUG] UPDATE: Image file uploaded successfully. URL: %s", imageURL)
		} else {
			log.Printf("[DEBUG] UPDATE: No image file uploaded. Error: %v", err)
		}

		// Handle file upload for PDF
		var pdfFilePath string
		if pdfFile, pdfHeader, err := r.FormFile("pdf_file"); err == nil {
			defer pdfFile.Close()

			// Save PDF file
			pdfUploadDir := "static/satu-internal-service/pdfs"
			log.Printf("[DEBUG] UPDATE: Starting PDF file save process")
			savedPdfURL, err := saveUploadedFile(pdfHeader, pdfUploadDir)
			if err != nil {
				log.Printf("[ERROR] UPDATE: Failed to save PDF file: %v", err)
				render.JSON(w, r, models.APIResponse{
					Success: false,
					Message: "Failed to save PDF file: " + err.Error(),
				})
				return
			}
			pdfFilePath = savedPdfURL
			log.Printf("[DEBUG] UPDATE: PDF file uploaded successfully. URL: %s", pdfFilePath)
		} else {
			log.Printf("[DEBUG] UPDATE: No PDF file uploaded. Error: %v", err)
		}

		// Get form values (only non-empty values)
		if title := r.FormValue("title"); title != "" {
			request.Title = title
		}
		if category := r.FormValue("category"); category != "" {
			request.Category = category
		}
		// Use uploaded file URL if available, otherwise use form value
		if imageURL != "" {
			request.Image = imageURL
		} else if image := r.FormValue("image"); image != "" {
			request.Image = image
		}
		if description := r.FormValue("description"); description != "" {
			request.Description = description
		}
		if serviceType := r.FormValue("service_type"); serviceType != "" {
			request.ServiceType = serviceType
		}
		if url := r.FormValue("url"); url != "" {
			request.URL = url
		}
		// Use uploaded PDF file path if available, otherwise use form value
		if pdfFilePath != "" {
			request.PdfFilePath = pdfFilePath
		} else if pdfPath := r.FormValue("pdf_file_path"); pdfPath != "" {
			request.PdfFilePath = pdfPath
		}

		// Parse ShowInHomePage if provided
		if showInHomeStr := r.FormValue("show_in_home_page"); showInHomeStr != "" {
			if showInHome, err := strconv.ParseBool(showInHomeStr); err == nil {
				request.ShowInHomePage = &showInHome
			}
		}

		// Parse PublishedDate if provided
		if publishedDateStr := r.FormValue("published_date"); publishedDateStr != "" {
			if publishedDate, err := time.Parse("2006-01-02T15:04:05Z07:00", publishedDateStr); err == nil {
				request.PublishedDate = &publishedDate
			} else if publishedDate, err := time.Parse("2006-01-02", publishedDateStr); err == nil {
				request.PublishedDate = &publishedDate
			}
		}
	} else {
		// Parse JSON request
		if err := render.DecodeJSON(r.Body, &request); err != nil {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Invalid request body",
				Error:   err.Error(),
			})
			return
		}
	}

	// Validate request
	if err := validate.Struct(&request); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Validation failed",
			Error:   err.Error(),
		})
		return
	}

	// Update only provided fields
	service := *existingService

	if request.Title != "" {
		service.Title = request.Title
	}
	if request.Category != "" {
		service.Category = request.Category
	}
	if request.Image != "" {
		service.Image = request.Image
	}
	if request.Description != "" {
		service.Description = request.Description
	}
	if request.ServiceType != "" {
		service.ServiceType = request.ServiceType
	}
	if request.URL != "" {
		service.URL = utils.NormalizeURL(request.URL)
	}
	if request.PdfFilePath != "" {
		service.PdfFilePath = request.PdfFilePath
	}
	if request.PublishedDate != nil {
		service.PublishedDate = request.PublishedDate
	}
	if request.ShowInHomePage != nil {
		service.ShowInHomePage = *request.ShowInHomePage
	}

	if err := h.satuInternalServiceService.UpdateService(&service); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to update satu internal service",
			Error:   err.Error(),
		})
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Satu internal service updated successfully",
		Data:    service,
	}
	render.JSON(w, r, response)
}

// DeleteSatuInternalService handles DELETE /v2/admin/satu-internal-services/:id (Admin)
func (h *SatuInternalServiceHandler) DeleteSatuInternalService(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid service ID",
		})
		return
	}

	// Check if service exists
	_, err = h.satuInternalServiceService.GetServiceByID(uint(id))
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Satu internal service not found",
			Error:   err.Error(),
		})
		return
	}

	// Delete service
	err = h.satuInternalServiceService.DeleteService(uint(id))
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to delete satu internal service",
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Message: "Satu internal service deleted successfully",
	})
}
