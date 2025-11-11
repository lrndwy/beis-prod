package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
)

// Custom validation function for category
func categoryValidator(fl validator.FieldLevel) bool {
	category := fl.Field().String()
	validCategories := []string{
		"WNI", "WNA",
		"Warga Negara Indonesia", "Warga Negara Asing",
	}
	for _, valid := range validCategories {
		if category == valid {
			return true
		}
	}
	return false
}

// Category conversion helpers
func convertCategoryToFull(category string) string {
	switch category {
	case "WNI":
		return "Warga Negara Indonesia"
	case "WNA":
		return "Warga Negara Asing"
	default:
		return category
	}
}

func convertCategoryToShort(category string) string {
	switch category {
	case "Warga Negara Indonesia":
		return "WNI"
	case "Warga Negara Asing":
		return "WNA"
	default:
		return category
	}
}

// PublicServiceHandler handles public service HTTP requests
type PublicServiceHandler struct {
	service       services.PublicServiceServiceInterface
	sectionService services.PublicServiceSectionServiceInterface
	validate      *validator.Validate
}

// NewPublicServiceHandler creates a new public service handler
func NewPublicServiceHandler(service services.PublicServiceServiceInterface, sectionService services.PublicServiceSectionServiceInterface) *PublicServiceHandler {
	validate := validator.New()
	validate.RegisterValidation("categoryValidator", categoryValidator)

	return &PublicServiceHandler{
		service:       service,
		sectionService: sectionService,
		validate:      validate,
	}
}

// GetPublicServices handles GET /v2/public-service (Client Endpoint)
func (h *PublicServiceHandler) GetPublicServices(w http.ResponseWriter, r *http.Request) {
	// Get query parameters
	category := r.URL.Query().Get("category")

	// Get all published services from service (without pagination)
	services, err := h.service.GetAllPublishedServices(category)
	if err != nil {
		// Create error response
		response := models.APIResponse{
			Success: false,
			Message: "Failed to retrieve public services",
		}

		// Send response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Transform to response format
	responseData := h.service.TransformToClientListResponse(services)

	// Create API response
	apiResponse := models.APIResponse{
		Success: true,
		Message: "Public services retrieved successfully",
		Data:    responseData,
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(apiResponse)
}

// GetPublicServiceByID handles GET /v2/public-service/:id (Client Endpoint)
func (h *PublicServiceHandler) GetPublicServiceByID(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		// Create error response
		response := models.APIResponse{
			Success: false,
			Message: "Invalid ID format",
		}

		// Send response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Get service with sections from service
	service, sections, err := h.service.GetServiceWithSections(uint(id))
	if err != nil {
		// Create error response
		response := models.APIResponse{
			Success: false,
			Message: "Public service not found",
		}

		// Send response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Check if service is published
	if !service.IsPublished {
		// Create error response
		response := models.APIResponse{
			Success: false,
			Message: "Public service not found",
		}

		// Send response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Transform to response format
	responseData := h.service.TransformToClientDetailResponse(service, sections)

	// Create API response
	apiResponse := models.APIResponse{
		Success: true,
		Message: "Public service detail retrieved successfully",
		Data:    responseData,
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(apiResponse)
}

// ==================== ADMIN ENDPOINTS ====================

// GetAdminPublicServices handles GET /v2/admin/public-service (Admin Endpoint)
func (h *PublicServiceHandler) GetAdminPublicServices(w http.ResponseWriter, r *http.Request) {
	// Get query parameters
	category := r.URL.Query().Get("category")
	search := r.URL.Query().Get("search")
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	// Set default values
	page := 1
	limit := 10

	// Parse page
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		} else {
			response := models.APIResponse{
				Success: false,
				Message: "Invalid page parameter. Must be a positive integer.",
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(response)
			return
		}
	}

	// Parse limit
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		} else {
			response := models.APIResponse{
				Success: false,
				Message: "Invalid limit parameter. Must be a positive integer (max 100).",
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(response)
			return
		}
	}

	// Get all services from service (including unpublished)
	services, total, err := h.service.GetAllServices(page, limit, category, search)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Failed to retrieve public services",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Transform to admin response format
	responseData := h.service.TransformToAdminListResponse(services)

	// Create pagination info
	paginationInfo := map[string]interface{}{
		"page":  page,
		"limit": limit,
		"total": total,
	}

	// Create custom response with pagination
	response := map[string]interface{}{
		"success":    true,
		"message":    "Public services retrieved successfully",
		"data":       responseData,
		"pagination": paginationInfo,
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// CreateAdminPublicService handles POST /v2/admin/public-service (Admin Endpoint)
func (h *PublicServiceHandler) CreateAdminPublicService(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var request models.PublicServiceRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Invalid request body",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Log the original category value received
	log.Printf("[CreateAdminPublicService] Original category received: '%s'", request.Category)

	// Validate request first (with original category value)
	if err := h.validate.Struct(&request); err != nil {
		// Log validation error details
		log.Printf("[CreateAdminPublicService] Validation failed: %v", err)

		response := models.APIResponse{
			Success: false,
			Message: "Validation failed: " + err.Error(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Convert category from short code to full description for storage
	originalCategory := request.Category
	request.Category = convertCategoryToFull(request.Category)

	// Log the converted category value
	log.Printf("[CreateAdminPublicService] Converted category for storage: '%s' -> '%s'", originalCategory, request.Category)

	// Generate slug from title if not provided
	slug := request.Slug
	if slug == "" {
		slug = generateSlug(request.Title)
		log.Printf("[CreateAdminPublicService] Generated slug from title: '%s' -> '%s'", request.Title, slug)
	}

	// Create service model
	service := &models.PublicService{
		Title:       request.Title,
		Category:    request.Category,
		SubCategory: request.SubCategory,
		Slug:        slug,
		IsPublished: false, // Default to unpublished
	}

	// Set IsPublished if provided
	if request.IsPublished != nil {
		service.IsPublished = *request.IsPublished
	}

	// Create service
	log.Printf("[CreateAdminPublicService] About to create service with data: Title='%s', Category='%s', SubCategory='%s', IsPublished=%t",
		service.Title, service.Category, service.SubCategory, service.IsPublished)

	err = h.service.CreateService(service)
	if err != nil {
		// Log detailed error information
		log.Printf("[CreateAdminPublicService] ERROR: Failed to create public service. Error: %v", err)
		log.Printf("[CreateAdminPublicService] ERROR: Service data that failed: Title='%s', Category='%s', SubCategory='%s', IsPublished=%t",
			service.Title, service.Category, service.SubCategory, service.IsPublished)

		response := models.APIResponse{
			Success: false,
			Message: "Failed to create public service: " + err.Error(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	log.Printf("[CreateAdminPublicService] Successfully created service with ID: %d", service.ID)

	// Transform to admin response format
	responseData := h.service.TransformToAdminListResponse([]*models.PublicService{service})

	// Create API response
	response := models.APIResponse{
		Success: true,
		Message: "Public service created successfully",
		Data:    responseData[0],
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// UpdateAdminPublicService handles PUT /v2/admin/public-service/:id (Admin Endpoint)
func (h *PublicServiceHandler) UpdateAdminPublicService(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Invalid ID format",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Parse request body
	var request models.PublicServiceRequest
	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Invalid request body",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Log the original category value received
	log.Printf("[UpdateAdminPublicService] Original category received: '%s'", request.Category)

	// Validate request first (with original category value)
	if err := h.validate.Struct(&request); err != nil {
		// Log validation error details
		log.Printf("[UpdateAdminPublicService] Validation failed: %v", err)

		response := models.APIResponse{
			Success: false,
			Message: "Validation failed: " + err.Error(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Convert category from short code to full description for storage
	originalCategory := request.Category
	request.Category = convertCategoryToFull(request.Category)

	// Log the converted category value
	log.Printf("[UpdateAdminPublicService] Converted category for storage: '%s' -> '%s'", originalCategory, request.Category)

	// Get existing service
	service, err := h.service.GetServiceByID(uint(id))
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Public service not found",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Update service fields
	service.Title = request.Title
	service.Category = request.Category
	service.SubCategory = request.SubCategory

	// Update IsPublished if provided
	if request.IsPublished != nil {
		service.IsPublished = *request.IsPublished
	}

	// Update service
	err = h.service.UpdateService(service)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Failed to update public service",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Transform to admin response format
	responseData := h.service.TransformToAdminListResponse([]*models.PublicService{service})

	// Create API response
	response := models.APIResponse{
		Success: true,
		Message: "Public service updated successfully",
		Data:    responseData[0],
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// DeleteAdminPublicService handles DELETE /v2/admin/public-service/:id (Admin Endpoint)
func (h *PublicServiceHandler) DeleteAdminPublicService(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Invalid ID format",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Check if service exists
	_, err = h.service.GetServiceByID(uint(id))
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Public service not found",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Delete service
	err = h.service.DeleteService(uint(id))
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Failed to delete public service",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Create API response
	response := models.APIResponse{
		Success: true,
		Message: "Public service deleted successfully",
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// GetAdminPublicServiceSections handles GET /v2/admin/public-service-section?parent_id=1 (Admin Endpoint)
func (h *PublicServiceHandler) GetAdminPublicServiceSections(w http.ResponseWriter, r *http.Request) {
	// Get parent_id from query parameter
	parentIDStr := r.URL.Query().Get("parent_id")
	if parentIDStr == "" {
		response := models.APIResponse{
			Success: false,
			Message: "parent_id parameter is required",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	parentID, err := strconv.ParseUint(parentIDStr, 10, 32)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Invalid parent_id format",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Check if parent service exists
	_, err = h.service.GetServiceByID(uint(parentID))
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Parent public service not found",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Get sections
	sections, err := h.sectionService.GetSectionsByParentID(uint(parentID))
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Failed to retrieve public service sections",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Transform to response format
	responseData := h.sectionService.TransformToSectionResponse(sections)

	// Create API response
	response := models.APIResponse{
		Success: true,
		Message: "Public service sections retrieved successfully",
		Data:    responseData,
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// CreateAdminPublicServiceSection handles POST /v2/admin/public-service-section (Admin Endpoint)
func (h *PublicServiceHandler) CreateAdminPublicServiceSection(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var request models.PublicServiceSectionRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Invalid request body",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Validate request
	if err := h.validate.Struct(&request); err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Validation failed: " + err.Error(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Check if parent service exists
	_, err = h.service.GetServiceByID(request.ParentID)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Parent public service not found",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Create section model
	section := &models.PublicServiceSection{
		ParentID:    request.ParentID,
		Title:       request.Title,
		Description: request.Description,
		OrderIndex:  0, // Default order
	}

	// Set OrderIndex if provided
	if request.OrderIndex != nil {
		section.OrderIndex = *request.OrderIndex
	}

	// Create section
	err = h.sectionService.CreateSection(section)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Failed to create public service section",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Transform to response format
	responseData := h.sectionService.TransformToSectionResponse([]*models.PublicServiceSection{section})

	// Create API response
	response := models.APIResponse{
		Success: true,
		Message: "Public service section created successfully",
		Data:    responseData[0],
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// UpdateAdminPublicServiceSection handles PUT /v2/admin/public-service-section/:id (Admin Endpoint)
func (h *PublicServiceHandler) UpdateAdminPublicServiceSection(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Invalid ID format",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Parse request body
	var request models.PublicServiceSectionRequest
	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Invalid request body",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Validate request
	if err := h.validate.Struct(&request); err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Validation failed: " + err.Error(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Get existing section
	section, err := h.sectionService.GetSectionByID(uint(id))
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Public service section not found",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Check if parent service exists
	_, err = h.service.GetServiceByID(request.ParentID)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Parent public service not found",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Update section fields
	section.ParentID = request.ParentID
	section.Title = request.Title
	section.Description = request.Description

	// Update OrderIndex if provided
	if request.OrderIndex != nil {
		section.OrderIndex = *request.OrderIndex
	}

	// Update section
	err = h.sectionService.UpdateSection(section)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Failed to update public service section",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Transform to response format
	responseData := h.sectionService.TransformToSectionResponse([]*models.PublicServiceSection{section})

	// Create API response
	response := models.APIResponse{
		Success: true,
		Message: "Public service section updated successfully",
		Data:    responseData[0],
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// DeleteAdminPublicServiceSection handles DELETE /v2/admin/public-service-section/:id (Admin Endpoint)
func (h *PublicServiceHandler) DeleteAdminPublicServiceSection(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Invalid ID format",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Check if section exists
	_, err = h.sectionService.GetSectionByID(uint(id))
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Public service section not found",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Delete section
	err = h.sectionService.DeleteSection(uint(id))
	if err != nil {
		response := models.APIResponse{
			Success: false,
			Message: "Failed to delete public service section",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Create API response
	response := models.APIResponse{
		Success: true,
		Message: "Public service section deleted successfully",
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
