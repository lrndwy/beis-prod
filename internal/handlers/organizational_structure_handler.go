package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// -------------------------- OrganizationalStructureHandler ---------------------------

// OrganizationalStructureHandler handles list + update endpoints
type OrganizationalStructureHandler struct {
	service services.OrganizationalStructureServiceInterface
}

func NewOrganizationalStructureHandler(service services.OrganizationalStructureServiceInterface) *OrganizationalStructureHandler {
	return &OrganizationalStructureHandler{service: service}
}

// GetStructures (client) GET /v2/structure
func (h *OrganizationalStructureHandler) GetStructures(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.GetAll()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get organizational structure")
		return
	}

	// Ensure image_url has full path
	for i, row := range rows {
		fmt.Printf("Original image_url[%d]: %s\n", i, row.ImageURL)
		if row.ImageURL != "" && !strings.HasPrefix(row.ImageURL, "http") && !strings.HasPrefix(row.ImageURL, "/") {
			rows[i].ImageURL = "/static/organizational-structure/" + row.ImageURL
			fmt.Printf("Updated image_url[%d]: %s\n", i, rows[i].ImageURL)
		}
	}

	respondWithJSON(w, http.StatusOK, rows)
}

// GetAdminStructures (admin) GET /v2/admin/structure
func (h *OrganizationalStructureHandler) GetAdminStructures(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.GetAll()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get organizational structure")
		return
	}

	// Ensure image_url has full path
	for _, row := range rows {
		if row.ImageURL != "" && !strings.HasPrefix(row.ImageURL, "http") && !strings.HasPrefix(row.ImageURL, "/") {
			row.ImageURL = "/static/organizational-structure/" + row.ImageURL
		}
	}

	respondWithJSON(w, http.StatusOK, rows)
}

// UpdateStructure (admin) POST /v2/admin/structure/{id}
func (h *OrganizationalStructureHandler) UpdateStructure(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10MB
		respondWithError(w, http.StatusBadRequest, "Failed to parse form data")
		return
	}

	// Read fields from form
	req := models.OrganizationalStructureUpdateRequest{
		Title:       r.FormValue("title"),
		Name:        r.FormValue("name"),
		Division:    r.FormValue("division"),
		Position:    r.FormValue("position"),
		NIP:         r.FormValue("nip"),
		ImageURL:    r.FormValue("image_url"), // fallback if no file uploaded
		Description: r.FormValue("description"),
	}
	// Booleans - handle all cases including false values
	if v := r.FormValue("is_active"); v != "" {
		b := strings.ToLower(v) == "true" || v == "1"
		req.IsActive = &b
	}
	if v := r.FormValue("is_head_division"); v != "" {
		b := strings.ToLower(v) == "true" || v == "1"
		req.IsHeadDivision = &b
	}

	// Handle file upload for image_url
	file, header, err := r.FormFile("image_url")
	if err == nil {
		// File uploaded, process it
		defer file.Close()

		// Validate file type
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

		// Use saveUploadedFile function to get full path
		uploadDir := "static/organizational-structure"
		savedImageURL, err := saveUploadedFile(header, uploadDir)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to save file: "+err.Error())
			return
		}

		// Update ImageURL with the full path
		req.ImageURL = savedImageURL
	}

	row, err := h.service.Update(uint(id64), &req)
	if err != nil {
		// Clean up uploaded file if database update fails
		if req.ImageURL != "" && !strings.HasPrefix(req.ImageURL, "http") {
			// Remove leading slash if present
			filePath := strings.TrimPrefix(req.ImageURL, "/")
			os.Remove(filePath)
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to update organizational structure: "+err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, row)
}

// ----------- buildPagination builds pagination info for responses ------------------
func buildPagination(r *http.Request, page, limit int, total int64) *models.Pagination {
	var prev, next string

	// Build base URL
	baseURL := strings.Split(r.URL.String(), "?")[0]
	if baseURL == "" {
		baseURL = r.URL.Path
	}

	// Calculate pagination
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	if page > 1 {
		prev = baseURL + "?page=" + strconv.Itoa(page-1) + "&limit=" + strconv.Itoa(limit)
	}

	if page < totalPages {
		next = baseURL + "?page=" + strconv.Itoa(page+1) + "&limit=" + strconv.Itoa(limit)
	}

	return &models.Pagination{
		Prev: prev,
		Next: next,
	}
}
