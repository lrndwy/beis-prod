package handlers

import (
	"encoding/json"
	"net/http"

	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
)

// WorkingAreaHandler handles working area requests
type WorkingAreaHandler struct {
	service services.WorkingAreaServiceInterface
}

// NewWorkingAreaHandler creates a new working area handler
func NewWorkingAreaHandler(service services.WorkingAreaServiceInterface) *WorkingAreaHandler {
	return &WorkingAreaHandler{service: service}
}

// GetWorkingArea (client) GET /v2/working-area
func (h *WorkingAreaHandler) GetWorkingArea(w http.ResponseWriter, r *http.Request) {
	area, err := h.service.GetWorkingArea()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get working area")
		return
	}

	response := models.WorkingAreaResponse{
		FirstContent:  area.FirstContent,
		SecondContent: area.SecondContent,
		ThirdContent:  area.ThirdContent,
		FourthContent: area.FourthContent,
		FifthContent:  area.FifthContent,
		ImageContent:  area.ImageContent,
		CreatedAt:     area.CreatedAt,
		UpdatedAt:     area.UpdatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetAdminWorkingArea (admin) GET /v2/admin/working-area
func (h *WorkingAreaHandler) GetAdminWorkingArea(w http.ResponseWriter, r *http.Request) {
	area, err := h.service.GetWorkingArea()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get working area")
		return
	}

	response := models.WorkingAreaAdminResponse{
		FirstContent:  area.FirstContent,
		SecondContent: area.SecondContent,
		ThirdContent:  area.ThirdContent,
		FourthContent: area.FourthContent,
		FifthContent:  area.FifthContent,
		ImageContent:  area.ImageContent,
		CreatedAt:     area.CreatedAt,
		UpdatedAt:     area.UpdatedAt,
	}

	respondWithJSON(w, http.StatusOK, response)
}

// UpdateAdminWorkingArea (admin) POST /v2/admin/working-area
func (h *WorkingAreaHandler) UpdateAdminWorkingArea(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form
	if err := r.ParseMultipartForm(32 << 20); err != nil { // 32MB limit
		respondWithError(w, http.StatusBadRequest, "Failed to parse multipart form: "+err.Error())
		return
	}

	// Parse form data
	var request models.WorkingAreaRequest

	// Parse basic fields
	request.FirstContent = r.FormValue("first_content")
	request.SecondContent = r.FormValue("second_content")
	request.ThirdContent = r.FormValue("third_content")
	request.FourthContent = r.FormValue("fourth_content")
	request.FifthContent = r.FormValue("fifth_content")
	request.ImageContent = r.FormValue("image_content")

	// Validate request
	if err := validate.Struct(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Handle file upload for image_content
	imageContent := request.ImageContent
	if imageFile, imageHeader, err := r.FormFile("image_content"); err == nil {
		defer imageFile.Close()

		// Save image file to static/working-area directory
		uploadDir := "static/working-area"
		savedImageURL, err := saveUploadedFile(imageHeader, uploadDir)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to save image file: "+err.Error())
			return
		}
		imageContent = savedImageURL
	}

	// Update area
	area, err := h.service.UpdateWorkingArea(
		request.FirstContent,
		request.SecondContent,
		request.ThirdContent,
		request.FourthContent,
		request.FifthContent,
		imageContent,
	)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update working area")
		return
	}

	response := models.WorkingAreaAdminResponse{
		FirstContent:  area.FirstContent,
		SecondContent: area.SecondContent,
		ThirdContent:  area.ThirdContent,
		FourthContent: area.FourthContent,
		FifthContent:  area.FifthContent,
		ImageContent:  area.ImageContent,
		CreatedAt:     area.CreatedAt,
		UpdatedAt:     area.UpdatedAt,
	}

	respondWithJSON(w, http.StatusOK, response)
}
