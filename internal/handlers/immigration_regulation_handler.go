package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
)

// ImmigrationRegulationHandler handles immigration regulation endpoints
type ImmigrationRegulationHandler struct {
	immigrationRegulationService services.ImmigrationRegulationServiceInterface
}

// NewImmigrationRegulationHandler creates a new immigration regulation handler
func NewImmigrationRegulationHandler(
	immigrationRegulationService services.ImmigrationRegulationServiceInterface,
) *ImmigrationRegulationHandler {
	return &ImmigrationRegulationHandler{
		immigrationRegulationService: immigrationRegulationService,
	}
}

// GetImmigrationRegulations handles GET /v2/immigration-regulations (Client)
func (h *ImmigrationRegulationHandler) GetImmigrationRegulations(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	category := r.URL.Query().Get("category")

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
		validCategories := []string{"Peraturan Presiden", "Peraturan Pemerintah", "Peraturan Menteri", "Peraturan SE Dirjenim"}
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
				Message: "Invalid category. Valid categories are: Peraturan Presiden, Peraturan Pemerintah, Peraturan Menteri, Peraturan SE Dirjenim",
			})
			return
		}
	}

	// Get active regulations
	regulations, total, err := h.immigrationRegulationService.GetActiveRegulations(page, limit, category)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve immigration regulations",
			Error:   err.Error(),
		})
		return
	}

	// Transform to client response
	clientRegulations := h.immigrationRegulationService.TransformToClientResponse(regulations)

	// Build pagination
	pagination := buildPagination(r, page, limit, total)

	render.JSON(w, r, models.APIResponse{
		Success:    true,
		Message:    "Immigration regulations retrieved successfully",
		Data:       clientRegulations,
		Pagination: pagination,
		Total:      &total,
	})
}

// GetImmigrationRegulationByID handles GET /v2/immigration-regulations/:id (Client)
func (h *ImmigrationRegulationHandler) GetImmigrationRegulationByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid regulation ID",
		})
		return
	}

	// Get regulation
	regulation, err := h.immigrationRegulationService.GetRegulationByID(uint(id))
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Immigration regulation not found",
			Error:   err.Error(),
		})
		return
	}

	// Check if regulation is active (for client endpoint)
	if !regulation.IsActive {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Immigration regulation not found",
		})
		return
	}

	// Transform to client response
	clientRegulation := models.ImmigrationRegulationResponse{
		ID:          regulation.ID,
		Title:       regulation.Title,
		Category:    regulation.Category,
		PublishDate: regulation.PublishDate,
		PdfFile:     regulation.PdfFile,
		IsActive:    regulation.IsActive,
	}

	render.JSON(w, r, clientRegulation)
}

// GetAdminImmigrationRegulations handles GET /v2/admin/immigration-regulations (Admin)
func (h *ImmigrationRegulationHandler) GetAdminImmigrationRegulations(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	category := r.URL.Query().Get("category")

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
		validCategories := []string{"Peraturan Presiden", "Peraturan Pemerintah", "Peraturan Menteri", "Peraturan SE Dirjenim"}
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
				Message: "Invalid category. Valid categories are: Peraturan Presiden, Peraturan Pemerintah, Peraturan Menteri, Peraturan SE Dirjenim",
			})
			return
		}
	}

	// Get all regulations (including inactive)
	regulations, total, err := h.immigrationRegulationService.GetAllRegulations(page, limit, category)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve immigration regulations",
			Error:   err.Error(),
		})
		return
	}

	// Transform to admin response
	adminRegulations := h.immigrationRegulationService.TransformToAdminResponse(regulations)

	// Build pagination
	pagination := buildPagination(r, page, limit, total)

	render.JSON(w, r, models.APIResponse{
		Success:    true,
		Message:    "Immigration regulations retrieved successfully",
		Data:       adminRegulations,
		Pagination: pagination,
		Total:      &total,
	})
}

// GetAdminImmigrationRegulationByID handles GET /v2/admin/immigration-regulations/:id (Admin)
func (h *ImmigrationRegulationHandler) GetAdminImmigrationRegulationByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid regulation ID",
		})
		return
	}

	// Get regulation
	regulation, err := h.immigrationRegulationService.GetRegulationByID(uint(id))
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Immigration regulation not found",
			Error:   err.Error(),
		})
		return
	}

	// Transform to admin response
	adminRegulation := models.ImmigrationRegulationAdminResponse{
		ID:          regulation.ID,
		Title:       regulation.Title,
		Category:    regulation.Category,
		PublishDate: regulation.PublishDate,
		PdfFile:     regulation.PdfFile,
		IsActive:    regulation.IsActive,
		CreatedAt:   regulation.CreatedAt,
		UpdatedAt:   regulation.UpdatedAt,
	}

	render.JSON(w, r, adminRegulation)
}

// CreateImmigrationRegulation handles POST /v2/admin/immigration-regulations (Admin)
func (h *ImmigrationRegulationHandler) CreateImmigrationRegulation(w http.ResponseWriter, r *http.Request) {
	// Parse form data
	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to parse form data",
			Error:   err.Error(),
		})
		return
	}

	// Parse request
	title := r.FormValue("title")
	category := r.FormValue("category")
	publishDate := r.FormValue("publish_date")
	isActiveStr := r.FormValue("is_active")

	// Validate required fields
	if title == "" {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Title is required",
		})
		return
	}

	if category == "" {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Category is required",
		})
		return
	}

	if publishDate == "" {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Publish date is required",
		})
		return
	}

	// Validate category
	validCategories := []string{"Peraturan Presiden", "Peraturan Pemerintah", "Peraturan Menteri", "Peraturan SE Dirjenim"}
	validCategory := false
	for _, validCat := range validCategories {
		if category == validCat {
			validCategory = true
			break
		}
	}
	if !validCategory {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid category. Valid categories are: Peraturan Presiden, Peraturan Pemerintah, Peraturan Menteri, Peraturan SE Dirjenim",
		})
		return
	}

	// Parse publish date
	publishDateParsed, err := time.Parse("2006-01-02", publishDate)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid publish date format. Use YYYY-MM-DD",
		})
		return
	}

	// Parse is_active
	isActive := true
	if isActiveStr != "" {
		if isActiveStr == "false" || isActiveStr == "0" {
			isActive = false
		}
	}

	// Handle PDF file upload
	pdfFile := ""
	file, header, err := r.FormFile("pdf_file")
	if err == nil && file != nil {
		defer file.Close()

		// Validate file type
		contentType := header.Header.Get("Content-Type")
		if contentType != "application/pdf" {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Only PDF files are allowed",
			})
			return
		}

		// Upload file
		uploadDir := "./static/regulation"
		pdfFile, err = saveUploadedFile(header, uploadDir)
		if err != nil {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Failed to upload PDF file",
				Error:   err.Error(),
			})
			return
		}
	}

	// Create regulation
	regulation := &models.ImmigrationRegulation{
		Title:       title,
		Category:    category,
		PublishDate: publishDateParsed,
		PdfFile:     pdfFile,
		IsActive:    isActive,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err = h.immigrationRegulationService.CreateRegulation(regulation)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to create immigration regulation",
			Error:   err.Error(),
		})
		return
	}

	// Transform to admin response
	adminRegulation := models.ImmigrationRegulationAdminResponse{
		ID:          regulation.ID,
		Title:       regulation.Title,
		Category:    regulation.Category,
		PublishDate: regulation.PublishDate,
		PdfFile:     regulation.PdfFile,
		IsActive:    regulation.IsActive,
		CreatedAt:   regulation.CreatedAt,
		UpdatedAt:   regulation.UpdatedAt,
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Message: "Immigration regulation created successfully",
		Data:    adminRegulation,
	})
}

// UpdateImmigrationRegulation handles POST /v2/admin/immigration-regulations/:id (Admin)
func (h *ImmigrationRegulationHandler) UpdateImmigrationRegulation(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid regulation ID",
		})
		return
	}

	// Check if regulation exists
	existingRegulation, err := h.immigrationRegulationService.GetRegulationByID(uint(id))
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Immigration regulation not found",
			Error:   err.Error(),
		})
		return
	}

	// Parse form data
	err = r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to parse form data",
			Error:   err.Error(),
		})
		return
	}

	// Parse request
	title := r.FormValue("title")
	category := r.FormValue("category")
	publishDate := r.FormValue("publish_date")
	isActiveStr := r.FormValue("is_active")

	// Update fields if provided
	regulation := *existingRegulation

	if title != "" {
		regulation.Title = title
	}

	if category != "" {
		// Validate category
		validCategories := []string{"Peraturan Presiden", "Peraturan Pemerintah", "Peraturan Menteri", "Peraturan SE Dirjenim"}
		validCategory := false
		for _, validCat := range validCategories {
			if category == validCat {
				validCategory = true
				break
			}
		}
		if !validCategory {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Invalid category. Valid categories are: Peraturan Presiden, Peraturan Pemerintah, Peraturan Menteri, Peraturan SE Dirjenim",
			})
			return
		}
		regulation.Category = category
	}

	if publishDate != "" {
		publishDateParsed, err := time.Parse("2006-01-02", publishDate)
		if err != nil {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Invalid publish date format. Use YYYY-MM-DD",
			})
			return
		}
		regulation.PublishDate = publishDateParsed
	}

	if isActiveStr != "" {
		if isActiveStr == "false" || isActiveStr == "0" {
			regulation.IsActive = false
		} else {
			regulation.IsActive = true
		}
	}

	// Handle PDF file upload
	file, header, err := r.FormFile("pdf_file")
	if err == nil && file != nil {
		defer file.Close()

		// Validate file type
		contentType := header.Header.Get("Content-Type")
		if contentType != "application/pdf" {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Only PDF files are allowed",
			})
			return
		}

		// Upload file
		uploadDir := "./static/regulation"
		pdfFile, err := saveUploadedFile(header, uploadDir)
		if err != nil {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Failed to upload PDF file",
				Error:   err.Error(),
			})
			return
		}
		regulation.PdfFile = pdfFile
	}

	regulation.UpdatedAt = time.Now()

	// Update regulation
	err = h.immigrationRegulationService.UpdateRegulation(&regulation)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to update immigration regulation",
			Error:   err.Error(),
		})
		return
	}

	// Transform to admin response
	adminRegulation := models.ImmigrationRegulationAdminResponse{
		ID:          regulation.ID,
		Title:       regulation.Title,
		Category:    regulation.Category,
		PublishDate: regulation.PublishDate,
		PdfFile:     regulation.PdfFile,
		IsActive:    regulation.IsActive,
		CreatedAt:   regulation.CreatedAt,
		UpdatedAt:   regulation.UpdatedAt,
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Message: "Immigration regulation updated successfully",
		Data:    adminRegulation,
	})
}

// DeleteImmigrationRegulation handles DELETE /v2/admin/immigration-regulations/:id (Admin)
func (h *ImmigrationRegulationHandler) DeleteImmigrationRegulation(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid regulation ID",
		})
		return
	}

	// Check if regulation exists
	_, err = h.immigrationRegulationService.GetRegulationByID(uint(id))
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Immigration regulation not found",
			Error:   err.Error(),
		})
		return
	}

	// Delete regulation
	err = h.immigrationRegulationService.DeleteRegulation(uint(id))
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to delete immigration regulation",
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Message: "Immigration regulation deleted successfully",
	})
}
