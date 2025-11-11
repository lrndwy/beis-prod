package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// -------------------------- VisionMissionHandler ---------------------------

// VisionMissionHandler handles vision mission requests
type VisionMissionHandler struct {
	service services.VisionMissionServiceInterface
}

// NewVisionMissionHandler creates a new vision mission handler
func NewVisionMissionHandler(service services.VisionMissionServiceInterface) *VisionMissionHandler {
	return &VisionMissionHandler{service: service}
}

// GetVisionMission (client) GET /v2/vision-mission
func (h *VisionMissionHandler) GetVisionMission(w http.ResponseWriter, r *http.Request) {
	mission, err := h.service.GetVisionMission()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get vision mission")
		return
	}

	response := models.VisionMissionResponse{
		Vision:         mission.Vision,
		Mission:        mission.Mission,
		Motto:          mission.Motto,
		ServicePromise: mission.ServicePromise,
		Image:          mission.Image,
		CreatedAt:      mission.CreatedAt,
		UpdatedAt:      mission.UpdatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetAdminVisionMission (admin) GET /v2/admin/vision-mission
func (h *VisionMissionHandler) GetAdminVisionMission(w http.ResponseWriter, r *http.Request) {
	mission, err := h.service.GetVisionMission()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get vision mission")
		return
	}

	response := models.VisionMissionAdminResponse{
		Vision:         mission.Vision,
		Mission:        mission.Mission,
		Motto:          mission.Motto,
		ServicePromise: mission.ServicePromise,
		Image:          mission.Image,
		CreatedAt:      mission.CreatedAt,
		UpdatedAt:      mission.UpdatedAt,
	}

	respondWithJSON(w, http.StatusOK, response)
}

// UpdateAdminVisionMission (admin) PUT /v2/admin/vision-mission
func (h *VisionMissionHandler) UpdateAdminVisionMission(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form
	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Failed to parse multipart form")
		return
	}

	// Get form values
	vision := r.FormValue("vision")
	mission := r.FormValue("mission")
	motto := r.FormValue("motto")
	servicePromise := r.FormValue("service_promise")

	// Validate required fields
	if vision == "" || mission == "" || motto == "" || servicePromise == "" {
		respondWithError(w, http.StatusBadRequest, "All fields are required")
		return
	}

	// Handle image upload
	var imagePath string
	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()

		// Generate unique filename
		timestamp := time.Now().Unix()
		filename := fmt.Sprintf("vision_mission_%d_%s", timestamp, header.Filename)

		// Create directory if not exists
		uploadDir := "static/vision-mission"
		if err := os.MkdirAll(uploadDir, 0755); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to create upload directory")
			return
		}

		// Save file
		filePath := filepath.Join(uploadDir, filename)
		dst, err := os.Create(filePath)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to create file")
			return
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to save file")
			return
		}

		imagePath = filePath
	}

	// Update mission
	missionData, err := h.service.UpdateVisionMission(
		vision,
		mission,
		motto,
		servicePromise,
		imagePath,
	)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update vision mission")
		return
	}

	response := models.VisionMissionAdminResponse{
		Vision:         missionData.Vision,
		Mission:        missionData.Mission,
		Motto:          missionData.Motto,
		ServicePromise: missionData.ServicePromise,
		Image:          missionData.Image,
		CreatedAt:      missionData.CreatedAt,
		UpdatedAt:      missionData.UpdatedAt,
	}

	respondWithJSON(w, http.StatusOK, response)
}

// ---------------------- respondWithError sends error response ------------------------
func respondWithError(w http.ResponseWriter, code int, message string) {
	response := &models.APIResponse{
		Success: false,
		Message: message,
	}
	respondWithJSON(w, code, response)
}
