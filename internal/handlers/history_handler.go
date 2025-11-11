package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
)

// HistoryHandler handles history requests
type HistoryHandler struct {
	service services.HistoryServiceInterface
}

// NewHistoryHandler creates a new history handler
func NewHistoryHandler(service services.HistoryServiceInterface) *HistoryHandler {
	return &HistoryHandler{service: service}
}

// GetHistory (client) GET /v2/history
func (h *HistoryHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	// pagination params
	page := 1
	limit := 10
	if v := r.URL.Query().Get("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			page = p
		}
	}
	if v := r.URL.Query().Get("limit"); v != "" {
		if l, err := strconv.Atoi(v); err == nil && l > 0 {
			limit = l
		}
	}

	rows, total, err := h.service.GetAllWithPagination(page, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get history")
		return
	}

	data := h.service.TransformToResponse(rows)

	// build pagination links (basic)
	base := r.URL
	q := base.Query()
	// prev
	prev := ""
	if page > 1 {
		q.Set("page", strconv.Itoa(page-1))
		q.Set("limit", strconv.Itoa(limit))
		base.RawQuery = q.Encode()
		prev = base.String()
	}
	// next
	next := ""
	if int64(page*limit) < total {
		q.Set("page", strconv.Itoa(page+1))
		q.Set("limit", strconv.Itoa(limit))
		base.RawQuery = q.Encode()
		next = base.String()
	}

	response := &models.APIResponse{
		Success:    true,
		Message:    "History retrieved successfully",
		Data:       data,
		Pagination: &models.Pagination{Prev: prev, Next: next},
		Total:      &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetAdminHistory (admin) GET /v2/admin/history
func (h *HistoryHandler) GetAdminHistory(w http.ResponseWriter, r *http.Request) {
	// reuse client pagination behavior
	h.GetHistory(w, r)
}

// CreateHistory (admin) POST /v2/admin/history
func (h *HistoryHandler) CreateHistory(w http.ResponseWriter, r *http.Request) {
	var req models.HistoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	validate := validator.New()
	if err := validate.Struct(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	item := &models.History{
		Title:         req.Title,
		TimelineTitle: req.TimelineTitle,
	}
	if req.Content != "" {
		item.Content = &req.Content
	}
	if err := h.service.Create(item); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create history")
		return
	}
	response := &models.APIResponse{Success: true, Message: "History created successfully", Data: item}
	respondWithJSON(w, http.StatusCreated, response)
}

// UpdateHistory (admin) PUT /v2/admin/history/{id}
func (h *HistoryHandler) UpdateHistory(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	existing, err := h.service.GetByID(uint(id64))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "History not found")
		return
	}
	var req models.HistoryUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	validate := validator.New()
	if err := validate.Struct(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}
	existing.Title = req.Title
	existing.TimelineTitle = req.TimelineTitle
	if req.Content != "" {
		existing.Content = &req.Content
	} else {
		existing.Content = nil
	}
	if err := h.service.Update(existing); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update history")
		return
	}
	response := &models.APIResponse{Success: true, Message: "History updated successfully", Data: existing}
	respondWithJSON(w, http.StatusOK, response)
}

// DeleteHistory (admin) DELETE /v2/admin/history/{id}
func (h *HistoryHandler) DeleteHistory(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if _, err := h.service.GetByID(uint(id64)); err != nil {
		respondWithError(w, http.StatusNotFound, "History not found")
		return
	}
	if err := h.service.Delete(uint(id64)); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete history")
		return
	}
	response := &models.APIResponse{Success: true, Message: "History deleted successfully"}
	respondWithJSON(w, http.StatusOK, response)
}
