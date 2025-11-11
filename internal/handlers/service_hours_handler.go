package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"backend-go-chi/internal/utils"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// -------------------------- ServiceHoursHandler ---------------------------

// ServiceHoursHandler handles service hours requests
type ServiceHoursHandler struct {
	service services.ServiceHoursServiceInterface
}

func NewServiceHoursHandler(service services.ServiceHoursServiceInterface) *ServiceHoursHandler {
	return &ServiceHoursHandler{service: service}
}

// GetServiceHours (client) GET /v2/service-hours
func (h *ServiceHoursHandler) GetServiceHours(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Query().Get("title")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	rows, total, err := h.service.GetClientList(page, limit, title)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get service hours")
		return
	}

	baseURL := "/v2/service-hours"
	if title != "" {
		baseURL += "?title=" + title
	}
	prev, next := utils.GeneratePaginationURLs(baseURL, page, limit, total)
	pagination := &models.Pagination{Prev: prev, Next: next}

	// Map to client response
	var data []models.ServiceHoursClientResponse
	for _, row := range rows {
		data = append(data, models.ServiceHoursClientResponse{
			ID:        row.ID,
			Title:     row.Title,
			Content:   row.Content,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
		})
	}

	response := &models.APIResponse{
		Success:    true,
		Message:    "Service hours retrieved successfully",
		Data:       data,
		Pagination: pagination,
		Total:      &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetServiceHourByID (client) GET /v2/service-hours/{id}
func (h *ServiceHoursHandler) GetServiceHourByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	row, err := h.service.GetClientByID(uint(id64))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Service hour not found")
		return
	}
	resp := models.ServiceHoursClientResponse{
		ID:        row.ID,
		Title:     row.Title,
		Content:   row.Content,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// GetAdminServiceHours GET /v2/admin/service-hours
func (h *ServiceHoursHandler) GetAdminServiceHours(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Query().Get("title")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	rows, total, err := h.service.GetAdminList(page, limit, title)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get service hours")
		return
	}
	baseURL := "/v2/admin/service-hours"
	if title != "" {
		baseURL += "?title=" + title
	}
	prev, next := utils.GeneratePaginationURLs(baseURL, page, limit, total)
	pagination := &models.Pagination{Prev: prev, Next: next}

	var data []models.ServiceHoursAdminResponse
	for _, row := range rows {
		data = append(data, models.ServiceHoursAdminResponse{
			ID:        row.ID,
			Title:     row.Title,
			Content:   row.Content,
			IsActive:  row.IsActive,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
		})
	}

	response := &models.APIResponse{
		Success:    true,
		Message:    "Service hours retrieved successfully",
		Data:       data,
		Pagination: pagination,
		Total:      &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetAdminServiceHourByID GET /v2/admin/service-hours/{id}
func (h *ServiceHoursHandler) GetAdminServiceHourByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	row, err := h.service.GetAdminByID(uint(id64))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Service hour not found")
		return
	}
	resp := models.ServiceHoursAdminResponse{
		ID:        row.ID,
		Title:     row.Title,
		Content:   row.Content,
		IsActive:  row.IsActive,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
	respondWithJSON(w, http.StatusOK, resp)
}

// UpdateAdminServiceHour PUT /v2/admin/service-hours/{id}
func (h *ServiceHoursHandler) UpdateAdminServiceHour(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	var payload struct {
		Title    string `json:"title"`
		Content  string `json:"content"`
		IsActive *bool  `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	update := &models.ServiceHours{Title: payload.Title, Content: payload.Content}
	if payload.IsActive != nil {
		update.IsActive = *payload.IsActive
	} else {
		// Keep existing IsActive value if not provided in request
		// We'll need to get the existing record first to preserve IsActive
		existing, err := h.service.GetAdminByID(uint(id64))
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to get existing service hour")
			return
		}
		update.IsActive = existing.IsActive
	}
	row, err := h.service.Update(uint(id64), update)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update service hour")
		return
	}
	resp := models.ServiceHoursAdminResponse{
		ID:        row.ID,
		Title:     row.Title,
		Content:   row.Content,
		IsActive:  row.IsActive,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
	respondWithJSON(w, http.StatusOK, resp)
}
