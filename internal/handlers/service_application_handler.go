package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"backend-go-chi/internal/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

// -------------------------- ServiceApplicationHandler ---------------------------

// ServiceApplicationHandler handles service application requests
type ServiceApplicationHandler struct {
	serviceService services.ServiceApplicationServiceInterface
}

// NewServiceApplicationHandler creates a new service application handler
func NewServiceApplicationHandler(serviceService services.ServiceApplicationServiceInterface) *ServiceApplicationHandler {
	return &ServiceApplicationHandler{
		serviceService: serviceService,
	}
}

// CreateService creates a new service application
func (h *ServiceApplicationHandler) CreateService(w http.ResponseWriter, r *http.Request) {
	var request models.ServiceApplicationRequest

	// Check content type to determine parsing method
	contentType := r.Header.Get("Content-Type")

	if strings.Contains(contentType, "application/json") {
		// Parse JSON request
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid JSON request body: "+err.Error())
			return
		}
	} else if strings.Contains(contentType, "multipart/form-data") {
		// Parse multipart form data request (with file uploads)
		if err := r.ParseMultipartForm(32 << 20); err != nil { // 32 MB max
			respondWithError(w, http.StatusBadRequest, "Invalid multipart form data: "+err.Error())
			return
		}

		// Map form data to request struct
		request.Title = r.FormValue("title")
		request.Description = r.FormValue("description")
		request.Type = r.FormValue("type")
		request.PublishAt = parseTimeFromForm(r.FormValue("publish_at"))

		// Parse boolean fields
		if isActiveStr := r.FormValue("is_active"); isActiveStr != "" {
			if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
				request.IsActive = &isActive
			}
		}

		// Parse arrays for images and links
		request.Images = r.Form["images"]
		request.Links = r.Form["links"]

		// Handle file uploads
		if r.MultipartForm != nil {
			for key, files := range r.MultipartForm.File {
				if key == "service_icon" {
					// Handle service_icon file upload
					for _, file := range files {
						iconURL, err := saveUploadedFile(file, "static/services/icons/")
						if err != nil {
							fmt.Printf("Error saving service icon %s: %v\n", file.Filename, err)
							continue
						}
						request.ServiceIcon = iconURL
					}
				} else if strings.HasPrefix(key, "image") {
					// Handle image file uploads
					for _, file := range files {
						imageURL, err := saveUploadedFile(file, "static/services/images/")
						if err != nil {
							fmt.Printf("Error saving image %s: %v\n", file.Filename, err)
							continue
						}
						request.Images = append(request.Images, imageURL)
					}
				}
			}
		}

		// Parse links JSON if provided as string
		if linksStr := r.FormValue("links"); linksStr != "" {
			var links []string
			if err := json.Unmarshal([]byte(linksStr), &links); err == nil {
				request.Links = links
			}
		}
	} else if strings.Contains(contentType, "application/x-www-form-urlencoded") {
		// Parse URL encoded form data request
		if err := r.ParseForm(); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid form data: "+err.Error())
			return
		}

		// Map form data to request struct
		request.Title = r.FormValue("title")
		request.Description = r.FormValue("description")
		request.Type = r.FormValue("type")
		request.ServiceIcon = r.FormValue("service_icon")
		request.PublishAt = parseTimeFromForm(r.FormValue("publish_at"))

		// Parse boolean fields
		if isActiveStr := r.FormValue("is_active"); isActiveStr != "" {
			if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
				request.IsActive = &isActive
			}
		}

		// Parse arrays for images and links
		request.Images = r.Form["images"]
		request.Links = r.Form["links"]
	} else {
		respondWithError(w, http.StatusBadRequest, "Unsupported content type. Use application/json or multipart/form-data")
		return
	}

	if err := utils.ValidateStruct(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Create service from request
	service := models.ServiceApplication{
		Title:       request.Title,
		Description: request.Description,
		Type:        request.Type,
		ServiceIcon: request.ServiceIcon,
		PublishAt:   request.PublishAt,
		CreatedBy:   1, // TODO: Get from JWT token context
	}

	// Set IsActive from request (default to true if not provided)
	if request.IsActive != nil {
		service.IsActive = *request.IsActive
	} else {
		service.IsActive = true
	}

	// Create images
	for i, imageURL := range request.Images {
		service.Images = append(service.Images, models.ServiceApplicationImage{
			ImageURL: imageURL,
			Position: i,
		})
	}

	// Create links
	for i, linkURL := range request.Links {
		service.Links = append(service.Links, models.ServiceApplicationLink{
			URL:      linkURL,
			Position: i,
		})
	}

	if err := h.serviceService.CreateService(&service); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create service: "+err.Error())
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Service created successfully",
		Data:    service,
	}
	respondWithJSON(w, http.StatusCreated, response)
}

// GetServiceByID gets service application by ID
func (h *ServiceApplicationHandler) GetServiceByID(w http.ResponseWriter, r *http.Request) {
	serviceIDStr := chi.URLParam(r, "id")
	serviceID, err := strconv.ParseUint(serviceIDStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	service, err := h.serviceService.GetServiceByID(uint(serviceID))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Service not found")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Service retrieved successfully",
		Data:    service,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetAllServices gets all service applications
func (h *ServiceApplicationHandler) GetAllServices(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	title := r.URL.Query().Get("title")

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	services, total, err := h.serviceService.GetAllServices(page, limit, title)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get services")
		return
	}

	// Generate pagination URLs
	scheme := r.URL.Scheme
	if scheme == "" {
		scheme = "http" // default scheme
	}

	host := r.Host
	if host == "" {
		host = "localhost:8080" // fallback for testing
	}

	baseURL := fmt.Sprintf("%s://%s%s", scheme, host, r.URL.Path)

	// Add title parameter to pagination URLs if present
	if title != "" {
		if strings.Contains(baseURL, "?") {
			baseURL += "&title=" + title
		} else {
			baseURL += "?title=" + title
		}
	}

	prevURL, nextURL := utils.GeneratePaginationURLs(baseURL, page, limit, total)

	pagination := &models.Pagination{
		Prev: prevURL,
		Next: nextURL,
	}

	response := &models.APIResponse{
		Success:    true,
		Message:    "Services retrieved successfully",
		Data:       services,
		Pagination: pagination,
		Total:      &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetActiveServices gets active service applications
func (h *ServiceApplicationHandler) GetActiveServices(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	services, total, err := h.serviceService.GetActiveServices(page, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get active services")
		return
	}

	// Convert services to the desired response format
	var serviceResponses []map[string]interface{}
	for _, service := range services {
		// Extract image URLs
		var imageURLs []string
		for _, img := range service.Images {
			imageURLs = append(imageURLs, img.ImageURL)
		}

		// Extract link URLs
		var linkURLs []string
		for _, link := range service.Links {
			linkURLs = append(linkURLs, link.URL)
		}

		// Format publish_at to ISO8601 if exists
		var publishAtISO interface{}
		if service.PublishAt != nil {
			publishAtISO = service.PublishAt.Format(time.RFC3339)
		} else {
			publishAtISO = nil
		}

		serviceResponse := map[string]interface{}{
			"id":           service.ID,
			"title":        service.Title,
			"description":  service.Description,
			"type":         service.Type,
			"service_icon": service.ServiceIcon,
			"publish_at":   publishAtISO,
			"images":       imageURLs,
			"links":        linkURLs,
		}
		serviceResponses = append(serviceResponses, serviceResponse)
	}

	// Generate pagination URLs dengan path yang benar
	baseURL := "/v2/services"
	prevURL, nextURL := utils.GeneratePaginationURLs(baseURL, page, limit, total)

	// Create response in the desired format
	response := map[string]interface{}{
		"data": serviceResponses,
		"pagination": map[string]interface{}{
			"prev": prevURL,
			"next": nextURL,
		},
		"total": total,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// UpdateService updates service application
func (h *ServiceApplicationHandler) UpdateService(w http.ResponseWriter, r *http.Request) {
	serviceIDStr := chi.URLParam(r, "id")
	serviceID, err := strconv.ParseUint(serviceIDStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	// Get existing service first
	existingService, err := h.serviceService.GetServiceByID(uint(serviceID))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Service not found")
		return
	}

	var request models.ServiceApplicationUpdateRequest

	// Check content type to determine parsing method
	contentType := r.Header.Get("Content-Type")

	if strings.Contains(contentType, "application/json") {
		// Parse JSON request
		var rawRequest map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&rawRequest); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid JSON request body: "+err.Error())
			return
		}

		// Convert back to struct for validation
		rawBytes, _ := json.Marshal(rawRequest)
		json.Unmarshal(rawBytes, &request)

	} else if strings.Contains(contentType, "multipart/form-data") {
		// Parse multipart form data request (with file uploads)
		if err := r.ParseMultipartForm(32 << 20); err != nil { // 32 MB max
			respondWithError(w, http.StatusBadRequest, "Invalid multipart form data: "+err.Error())
			return
		}

		// Map form data to request struct
		request.Title = r.FormValue("title")
		request.Description = r.FormValue("description")
		request.Type = r.FormValue("type")
		request.PublishAt = parseTimeFromForm(r.FormValue("publish_at"))

		// Parse boolean fields
		if isActiveStr := r.FormValue("is_active"); isActiveStr != "" {
			if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
				request.IsActive = &isActive
			}
		}

		// Parse arrays for images and links
		request.Images = r.Form["images"]
		request.Links = r.Form["links"]

		// Handle file uploads
		if r.MultipartForm != nil {
			for key, files := range r.MultipartForm.File {
				if key == "service_icon" {
					// Handle service_icon file upload
					for _, file := range files {
						iconURL, err := saveUploadedFile(file, "static/services/icons/")
						if err != nil {
							fmt.Printf("Error saving service icon %s: %v\n", file.Filename, err)
							continue
						}
						request.ServiceIcon = iconURL
					}
				} else if strings.HasPrefix(key, "image") {
					// Handle image file uploads
					for _, file := range files {
						imageURL, err := saveUploadedFile(file, "static/services/images/")
						if err != nil {
							fmt.Printf("Error saving image %s: %v\n", file.Filename, err)
							continue
						}
						request.Images = append(request.Images, imageURL)
					}
				}
			}
		}

		// Parse links JSON if provided as string
		if linksStr := r.FormValue("links"); linksStr != "" {
			var links []string
			if err := json.Unmarshal([]byte(linksStr), &links); err == nil {
				request.Links = links
			}
		}
	} else if strings.Contains(contentType, "application/x-www-form-urlencoded") {
		// Parse URL encoded form data request
		if err := r.ParseForm(); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid form data: "+err.Error())
			return
		}

		// Map form data to request struct
		request.Title = r.FormValue("title")
		request.Description = r.FormValue("description")
		request.Type = r.FormValue("type")
		request.ServiceIcon = r.FormValue("service_icon")
		request.PublishAt = parseTimeFromForm(r.FormValue("publish_at"))

		// Parse boolean fields
		if isActiveStr := r.FormValue("is_active"); isActiveStr != "" {
			if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
				request.IsActive = &isActive
			}
		}

		// Parse arrays for images and links
		request.Images = r.Form["images"]
		request.Links = r.Form["links"]
	} else {
		respondWithError(w, http.StatusBadRequest, "Unsupported content type. Use application/json or multipart/form-data")
		return
	}

	if err := utils.ValidateStruct(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Update only provided fields
	if request.Title != "" {
		existingService.Title = request.Title
	}
	if request.Description != "" {
		existingService.Description = request.Description
	}
	if request.Type != "" {
		existingService.Type = request.Type
	}
	if request.ServiceIcon != "" {
		existingService.ServiceIcon = request.ServiceIcon
	}
	if request.PublishAt != nil {
		existingService.PublishAt = request.PublishAt
	}
	if request.IsActive != nil {
		existingService.IsActive = *request.IsActive
	}

	// Always replace images and links arrays completely to avoid duplication
	// Clear existing images and add new ones
	existingService.Images = []models.ServiceApplicationImage{}
	for i, imageURL := range request.Images {
		existingService.Images = append(existingService.Images, models.ServiceApplicationImage{
			ImageURL: imageURL,
			Position: i,
		})
	}

	// Clear existing links and add new ones
	existingService.Links = []models.ServiceApplicationLink{}
	for i, linkURL := range request.Links {
		existingService.Links = append(existingService.Links, models.ServiceApplicationLink{
			URL:      linkURL,
			Position: i,
		})
	}

	// Set UpdatedBy
	existingService.UpdatedBy = new(uint)
	*existingService.UpdatedBy = 1 // TODO: Get from JWT token context

	if err := h.serviceService.UpdateService(existingService); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update service: "+err.Error())
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Service updated successfully",
		Data:    existingService,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// DeleteService deletes service application
func (h *ServiceApplicationHandler) DeleteService(w http.ResponseWriter, r *http.Request) {
	serviceIDStr := chi.URLParam(r, "id")
	serviceID, err := strconv.ParseUint(serviceIDStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	if err := h.serviceService.DeleteService(uint(serviceID)); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete service")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Service deleted successfully",
	}
	respondWithJSON(w, http.StatusOK, response)
}
