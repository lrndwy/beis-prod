package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"backend-go-chi/internal/utils"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

// -------------------------- PressReleaseHandler ---------------------------

// PressReleaseHandler handles press release requests
type PressReleaseHandler struct {
	pressReleaseService services.PressReleaseServiceInterface
}

// NewPressReleaseHandler creates a new press release handler
func NewPressReleaseHandler(pressReleaseService services.PressReleaseServiceInterface) *PressReleaseHandler {
	return &PressReleaseHandler{
		pressReleaseService: pressReleaseService,
	}
}

// CreatePressRelease creates a new press release
func (h *PressReleaseHandler) CreatePressRelease(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form
	if err := r.ParseMultipartForm(32 << 20); err != nil { // 32MB limit
		respondWithError(w, http.StatusBadRequest, "Failed to parse multipart form: "+err.Error())
		return
	}

	// Parse form data
	var req models.PressReleaseRequest

	// Parse basic fields
	req.Title = r.FormValue("title")
	req.Content = r.FormValue("content")
	req.ImageURL = r.FormValue("image_url")
	req.PDFURL = r.FormValue("pdf_url")

	// Parse category
	if categoryStr := r.FormValue("category"); categoryStr != "" {
		if categoryID, err := strconv.ParseUint(categoryStr, 10, 32); err == nil {
			req.Category = uint(categoryID)
		} else {
			respondWithError(w, http.StatusBadRequest, "Invalid category ID")
			return
		}
	}

	// Parse release_date
	if releaseDateStr := r.FormValue("release_date"); releaseDateStr != "" {
		if releaseDate, err := time.Parse(time.RFC3339, releaseDateStr); err == nil {
			req.ReleaseDate = releaseDate
		} else {
			respondWithError(w, http.StatusBadRequest, "Invalid release_date format. Use ISO8601 format")
			return
		}
	}

	// Parse is_active
	req.IsActive = r.FormValue("is_active") == "true"

	// Validate request
	if err := validate.Struct(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Handle file uploads
	imageURL := req.ImageURL
	pdfURL := req.PDFURL

	// Handle image file upload
	if imageFile, imageHeader, err := r.FormFile("image_file"); err == nil {
		defer imageFile.Close()

		// Save image file
		uploadDir := "static/press-releases/images"
		savedImageURL, err := saveUploadedFile(imageHeader, uploadDir)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to save image file: "+err.Error())
			return
		}
		imageURL = savedImageURL
	}

	// Handle PDF file upload
	fileName := ""
	filePath := ""
	if pdfFile, pdfHeader, err := r.FormFile("pdf_file"); err == nil {
		defer pdfFile.Close()

		// Save PDF file
		uploadDir := "static/press-releases/pdfs"
		savedPDFURL, err := saveUploadedFile(pdfHeader, uploadDir)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to save PDF file: "+err.Error())
			return
		}
		pdfURL = savedPDFURL
		fileName = pdfHeader.Filename
		filePath = savedPDFURL
	}

	// Generate slug from title
	slug := generateSlug(req.Title)

	// Create press release model
	pressRelease := models.PressRelease{
		NewsCategoryID: req.Category,
		Title:          req.Title,
		Slug:           slug,
		Content:        req.Content,
		FileName:       fileName,
		FileURL:        pdfURL,
		FilePath:       filePath,
		IsPublish:      req.IsActive,
		PublishDate:    &req.ReleaseDate,
		ImageURL:       imageURL,
		CreatedDate:    time.Now(),
		CreatedBy:      1, // TODO: Get from authenticated user
		UpdatedAt:      time.Now(),
	}

	// Save to database
	if err := h.pressReleaseService.CreatePressRelease(&pressRelease); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create press release: "+err.Error())
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Press release created successfully",
		Data:    pressRelease,
	}
	respondWithJSON(w, http.StatusCreated, response)
}

// GetPressReleaseByID gets press release by ID
func (h *PressReleaseHandler) GetPressReleaseByID(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		respondWithError(w, http.StatusBadRequest, "ID parameter is required")
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	// Get press release by ID
	pressRelease, err := h.pressReleaseService.GetPressReleaseByID(uint(id))
	if err != nil {
		if err.Error() == "record not found" {
			respondWithError(w, http.StatusNotFound, "Press release not found")
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to get press release: "+err.Error())
		return
	}

	// Check if press release is published
	if !pressRelease.IsPublish {
		respondWithError(w, http.StatusNotFound, "Press release not found")
		return
	}

	// Transform to API response format
	categoryName := ""
	if pressRelease.NewsCategory != nil {
		categoryName = pressRelease.NewsCategory.Name
	}

	apiResponse := models.PressReleaseAPIResponse{
		ID:          pressRelease.ID,
		Title:       pressRelease.Title,
		Category:    categoryName,
		Content:     pressRelease.Content,
		ImageURL:    pressRelease.ImageURL,
		PDFURL:      pressRelease.FileURL,
		ReleaseDate: *pressRelease.PublishDate,
	}

	// Send response
	response := &models.APIResponse{
		Success: true,
		Message: "Press release retrieved successfully",
		Data:    apiResponse,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetAdminPressReleaseByID gets press release by ID for admin
func (h *PressReleaseHandler) GetAdminPressReleaseByID(w http.ResponseWriter, r *http.Request) {
	pressReleaseIDStr := chi.URLParam(r, "id")
	pressReleaseID, err := strconv.ParseUint(pressReleaseIDStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid press release ID")
		return
	}

	pressRelease, err := h.pressReleaseService.GetPressReleaseByID(uint(pressReleaseID))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Press release not found")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Press release retrieved successfully",
		Data:    pressRelease,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetAllPressReleases gets all press releases (admin endpoint - includes unpublished)
func (h *PressReleaseHandler) GetAllPressReleases(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	title := r.URL.Query().Get("title")

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	pressReleases, total, err := h.pressReleaseService.GetAllPressReleases(page, limit, title)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get press releases")
		return
	}

	// Transform to admin response format
	var adminResponses []models.PressReleaseAdminResponse
	for _, pr := range pressReleases {
		categoryName := ""
		if pr.NewsCategory != nil {
			categoryName = pr.NewsCategory.Name
		}

		adminResponse := models.PressReleaseAdminResponse{
			ID:             pr.ID,
			Title:          pr.Title,
			NewsCategoryID: pr.NewsCategoryID,
			CategoryName:   categoryName,
			Content:        pr.Content,
			ImageURL:       pr.ImageURL,
			FileName:       pr.FileName,
			FileURL:        pr.FileURL,
			FilePath:       pr.FilePath,
			PublishDate:    *pr.PublishDate,
			IsPublish:      pr.IsPublish,
			CreatedBy:      pr.CreatedBy,
			UpdatedBy:      pr.UpdatedBy,
			CreatedAt:      pr.CreatedDate,
			UpdatedAt:      pr.UpdatedAt,
		}
		adminResponses = append(adminResponses, adminResponse)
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
		Message:    "Press releases retrieved successfully",
		Data:       adminResponses,
		Pagination: pagination,
		Total:      &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetPressReleases gets active press releases
func (h *PressReleaseHandler) GetPressReleases(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	queryParams := r.URL.Query()

	// Get page parameter (default: 1)
	page := 1
	if pageStr := queryParams.Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	// Get limit parameter (default: 10)
	limit := 10
	if limitStr := queryParams.Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	// Get category parameter (optional)
	category := queryParams.Get("category")

	// Get title parameter (optional)
	title := queryParams.Get("title")

	// Get press releases based on category filter
	var pressReleases []*models.PressRelease
	var total int64
	var err error

	if category != "" {
		pressReleases, total, err = h.pressReleaseService.GetPressReleasesByCategory(category, page, limit, title)
	} else {
		pressReleases, total, err = h.pressReleaseService.GetPressReleases(page, limit, title)
	}

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get press releases: "+err.Error())
		return
	}

	// Transform to API response format
	var apiResponses []models.PressReleaseAPIResponse
	for _, pr := range pressReleases {
		categoryName := ""
		if pr.NewsCategory != nil {
			categoryName = pr.NewsCategory.Name
		}

		apiResponse := models.PressReleaseAPIResponse{
			ID:          pr.ID,
			Title:       pr.Title,
			Category:    categoryName,
			Content:     pr.Content,
			ImageURL:    pr.ImageURL,
			PDFURL:      pr.FileURL,
			ReleaseDate: *pr.PublishDate,
		}
		apiResponses = append(apiResponses, apiResponse)
	}

	// Calculate pagination
	totalPages := (int(total) + limit - 1) / limit

	// Create pagination URLs
	baseURL := "/v2/press-releases"
	params := []string{}
	if category != "" {
		params = append(params, "category="+category)
	}
	if title != "" {
		params = append(params, "title="+title)
	}

	if len(params) > 0 {
		baseURL += "?" + strings.Join(params, "&") + "&"
	} else {
		baseURL += "?"
	}

	var pagination *models.Pagination
	if page > 1 || page < totalPages {
		pagination = &models.Pagination{}

		if page > 1 {
			pagination.Prev = fmt.Sprintf("%spage=%d&limit=%d", baseURL, page-1, limit)
		}

		if page < totalPages {
			pagination.Next = fmt.Sprintf("%spage=%d&limit=%d", baseURL, page+1, limit)
		}
	}

	// Send response
	response := &models.APIResponse{
		Success:    true,
		Message:    "Press releases retrieved successfully",
		Data:       apiResponses,
		Pagination: pagination,
		Total:      &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// UpdatePressRelease updates press release
func (h *PressReleaseHandler) UpdatePressRelease(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	pressReleaseIDStr := chi.URLParam(r, "id")
	pressReleaseID, err := strconv.ParseUint(pressReleaseIDStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid press release ID")
		return
	}

	// Get existing press release
	existingPressRelease, err := h.pressReleaseService.GetPressReleaseByID(uint(pressReleaseID))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Press release not found")
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(32 << 20); err != nil { // 32MB limit
		respondWithError(w, http.StatusBadRequest, "Failed to parse multipart form: "+err.Error())
		return
	}

	// Parse form data
	var req models.PressReleaseUpdateRequest

	// Parse basic fields
	req.Title = r.FormValue("title")
	req.Content = r.FormValue("content")
	req.ImageURL = r.FormValue("image_url")
	req.PDFURL = r.FormValue("pdf_url")

	// Parse category
	if categoryStr := r.FormValue("category"); categoryStr != "" {
		fmt.Printf("DEBUG: Received category string: %s\n", categoryStr)
		if categoryID, err := strconv.ParseUint(categoryStr, 10, 32); err == nil {
			categoryUint := uint(categoryID)
			req.Category = &categoryUint
			fmt.Printf("DEBUG: Parsed category ID: %d\n", categoryUint)
		} else {
			fmt.Printf("DEBUG: Failed to parse category: %v\n", err)
			respondWithError(w, http.StatusBadRequest, "Invalid category ID")
			return
		}
	} else {
		fmt.Printf("DEBUG: No category provided in form\n")
	}

	// Parse release_date
	if releaseDateStr := r.FormValue("release_date"); releaseDateStr != "" {
		if releaseDate, err := time.Parse(time.RFC3339, releaseDateStr); err == nil {
			req.ReleaseDate = &releaseDate
		} else {
			respondWithError(w, http.StatusBadRequest, "Invalid release_date format. Use ISO8601 format")
			return
		}
	}

	// Parse is_active
	if isActiveStr := r.FormValue("is_active"); isActiveStr != "" {
		isActive := isActiveStr == "true"
		req.IsActive = &isActive
	}

	// Validate request
	if err := validate.Struct(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Update fields only if provided
	if req.Title != "" {
		existingPressRelease.Title = req.Title
		existingPressRelease.Slug = generateSlug(req.Title)
	}

	if req.Content != "" {
		existingPressRelease.Content = req.Content
	}

	if req.Category != nil {
		fmt.Printf("DEBUG: Updating NewsCategoryID from %d to %d\n", existingPressRelease.NewsCategoryID, *req.Category)
		existingPressRelease.NewsCategoryID = *req.Category
	} else {
		fmt.Printf("DEBUG: req.Category is nil, not updating category\n")
	}

	if req.ReleaseDate != nil {
		existingPressRelease.PublishDate = req.ReleaseDate
	}

	if req.IsActive != nil {
		existingPressRelease.IsPublish = *req.IsActive
	}

	// Handle file uploads
	imageURL := existingPressRelease.ImageURL
	pdfURL := existingPressRelease.FileURL
	fileName := existingPressRelease.FileName
	filePath := existingPressRelease.FilePath

	// Update image URL if provided via form field
	if req.ImageURL != "" {
		imageURL = req.ImageURL
	}

	// Update PDF URL if provided via form field
	if req.PDFURL != "" {
		pdfURL = req.PDFURL
	}

	// Handle image file upload
	if imageFile, imageHeader, err := r.FormFile("image_file"); err == nil {
		defer imageFile.Close()

		// Save new image file
		uploadDir := "static/press-releases/images"
		savedImageURL, err := saveUploadedFile(imageHeader, uploadDir)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to save image file: "+err.Error())
			return
		}
		imageURL = savedImageURL
	}

	// Handle PDF file upload
	if pdfFile, pdfHeader, err := r.FormFile("pdf_file"); err == nil {
		defer pdfFile.Close()

		// Save new PDF file
		uploadDir := "static/press-releases/pdfs"
		savedPDFURL, err := saveUploadedFile(pdfHeader, uploadDir)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to save PDF file: "+err.Error())
			return
		}
		pdfURL = savedPDFURL
		fileName = pdfHeader.Filename
		filePath = savedPDFURL
	}

	// Update file-related fields
	existingPressRelease.ImageURL = imageURL
	existingPressRelease.FileURL = pdfURL
	existingPressRelease.FileName = fileName
	existingPressRelease.FilePath = filePath

	// Update metadata
	existingPressRelease.UpdatedDate = &time.Time{}
	*existingPressRelease.UpdatedDate = time.Now()
	existingPressRelease.UpdatedBy = &[]uint{1}[0] // TODO: Get from authenticated user
	existingPressRelease.UpdatedAt = time.Now()

	// Save to database
	fmt.Printf("DEBUG: Handler - Before service update, NewsCategoryID: %d\n", existingPressRelease.NewsCategoryID)
	if err := h.pressReleaseService.UpdatePressRelease(existingPressRelease); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update press release: "+err.Error())
		return
	}
	fmt.Printf("DEBUG: Handler - After service update completed\n")

	// Reload data from database to get updated relations (NewsCategory)
	updatedPressRelease, err := h.pressReleaseService.GetPressReleaseByID(uint(pressReleaseID))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to reload updated press release: "+err.Error())
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Press release updated successfully",
		Data:    updatedPressRelease,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// DeletePressRelease deletes press release (soft delete)
func (h *PressReleaseHandler) DeletePressRelease(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL parameter
	pressReleaseIDStr := chi.URLParam(r, "id")
	pressReleaseID, err := strconv.ParseUint(pressReleaseIDStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid press release ID")
		return
	}

	// Check if press release exists
	existingPressRelease, err := h.pressReleaseService.GetPressReleaseByID(uint(pressReleaseID))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Press release not found")
		return
	}

	// Perform soft delete
	if err := h.pressReleaseService.DeletePressRelease(uint(pressReleaseID)); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete press release: "+err.Error())
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Press release deleted successfully",
		Data: map[string]interface{}{
			"id":    existingPressRelease.ID,
			"title": existingPressRelease.Title,
		},
	}
	respondWithJSON(w, http.StatusOK, response)
}
