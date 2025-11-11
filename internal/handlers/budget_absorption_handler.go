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

// -------------------------- BudgetAbsorptionHandler ---------------------------

// BudgetAbsorptionHandler handles budget absorption requests
type BudgetAbsorptionHandler struct {
	service services.BudgetAbsorptionServiceInterface
}

func NewBudgetAbsorptionHandler(service services.BudgetAbsorptionServiceInterface) *BudgetAbsorptionHandler {
	return &BudgetAbsorptionHandler{service: service}
}

// GetAbsorptionList (client) GET /v2/statistic/absorption
func (h *BudgetAbsorptionHandler) GetAbsorptionList(w http.ResponseWriter, r *http.Request) {
	field := r.URL.Query().Get("field")
	year := r.URL.Query().Get("year")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	rows, total, err := h.service.GetClientList(page, limit, field, year)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get budget absorptions")
		return
	}

	baseURL := "/v2/statistic/absorption"
	queryParams := ""
	if field != "" {
		queryParams += "field=" + field + "&"
	}
	if year != "" {
		queryParams += "year=" + year + "&"
	}
	if queryParams != "" {
		baseURL += "?" + queryParams[:len(queryParams)-1] // Remove trailing &
	}
	prev, next := utils.GeneratePaginationURLs(baseURL, page, limit, total)
	pagination := &models.Pagination{Prev: prev, Next: next}

	// Map to client response
	var data []models.BudgetAbsorptionResponse
	for _, row := range rows {
		data = append(data, models.BudgetAbsorptionResponse{
			ID:          row.ID,
			Field:       row.Field,
			Year:        row.Year,
			Month:       row.Month,
			Absorption:  row.Absorption,
			Activities:  row.Activities,
			CreatedDate: row.CreatedDate,
			CreatedBy:   row.CreatedBy,
			UpdatedDate: row.UpdatedDate,
			UpdatedBy:   row.UpdatedBy,
			Ceiling:     row.Ceiling,
			Realization: row.Realization,
		})
	}

	response := &models.APIResponse{
		Success:    true,
		Message:    "Budget absorptions retrieved successfully",
		Data:       data,
		Pagination: pagination,
		Total:      &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetAdminAbsorptionList (admin) GET /v2/admin/statistic/absorption
func (h *BudgetAbsorptionHandler) GetAdminAbsorptionList(w http.ResponseWriter, r *http.Request) {
	field := r.URL.Query().Get("field")
	year := r.URL.Query().Get("year")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	rows, total, err := h.service.GetAdminList(page, limit, field, year)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get budget absorptions")
		return
	}

	baseURL := "/v2/admin/statistic/absorption"
	queryParams := ""
	if field != "" {
		queryParams += "field=" + field + "&"
	}
	if year != "" {
		queryParams += "year=" + year + "&"
	}
	if queryParams != "" {
		baseURL += "?" + queryParams[:len(queryParams)-1] // Remove trailing &
	}
	prev, next := utils.GeneratePaginationURLs(baseURL, page, limit, total)
	pagination := &models.Pagination{Prev: prev, Next: next}

	// Map to admin response
	var data []models.BudgetAbsorptionAdminResponse
	for _, row := range rows {
		data = append(data, models.BudgetAbsorptionAdminResponse{
			ID:          row.ID,
			Field:       row.Field,
			Year:        row.Year,
			Month:       row.Month,
			Absorption:  row.Absorption,
			Activities:  row.Activities,
			CreatedDate: row.CreatedDate,
			CreatedBy:   row.CreatedBy,
			UpdatedDate: row.UpdatedDate,
			UpdatedBy:   row.UpdatedBy,
			Ceiling:     row.Ceiling,
			Realization: row.Realization,
		})
	}

	response := &models.APIResponse{
		Success:    true,
		Message:    "Budget absorptions retrieved successfully",
		Data:       data,
		Pagination: pagination,
		Total:      &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetAbsorptionChart (client) GET /v2/statistic/absorption/chart
func (h *BudgetAbsorptionHandler) GetAbsorptionChart(w http.ResponseWriter, r *http.Request) {
	yearStr := r.URL.Query().Get("year")
	if yearStr == "" {
		respondWithError(w, http.StatusBadRequest, "Year parameter is required")
		return
	}
	year, err := strconv.Atoi(yearStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid year parameter")
		return
	}

	chartData, err := h.service.GetChartDataCustom(year)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get chart data")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Chart data retrieved successfully",
		Data:    chartData,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetAbsorptionByID (client) GET /v2/statistic/absorption/{id}
func (h *BudgetAbsorptionHandler) GetAbsorptionByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	row, err := h.service.GetClientByID(uint(id64))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Budget absorption not found")
		return
	}
	resp := models.BudgetAbsorptionResponse{
		ID:          row.ID,
		Field:       row.Field,
		Year:        row.Year,
		Month:       row.Month,
		Absorption:  row.Absorption,
		Activities:  row.Activities,
		CreatedDate: row.CreatedDate,
		CreatedBy:   row.CreatedBy,
		UpdatedDate: row.UpdatedDate,
		UpdatedBy:   row.UpdatedBy,
		Ceiling:     row.Ceiling,
		Realization: row.Realization,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// GetAdminAbsorptionByID GET /v2/admin/statistic/absorption/{id}
func (h *BudgetAbsorptionHandler) GetAdminAbsorptionByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	row, err := h.service.GetAdminByID(uint(id64))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Budget absorption not found")
		return
	}
	resp := models.BudgetAbsorptionAdminResponse{
		ID:          row.ID,
		Field:       row.Field,
		Year:        row.Year,
		Month:       row.Month,
		Absorption:  row.Absorption,
		Activities:  row.Activities,
		CreatedDate: row.CreatedDate,
		CreatedBy:   row.CreatedBy,
		UpdatedDate: row.UpdatedDate,
		UpdatedBy:   row.UpdatedBy,
		Ceiling:     row.Ceiling,
		Realization: row.Realization,
	}
	respondWithJSON(w, http.StatusOK, resp)
}

// CreateAbsorption POST /v2/admin/statistic/absorption
func (h *BudgetAbsorptionHandler) CreateAbsorption(w http.ResponseWriter, r *http.Request) {
	var payload models.BudgetAbsorptionCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if err := validate.Struct(payload); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	row, err := h.service.Create(&payload)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create budget absorption")
		return
	}

	resp := models.BudgetAbsorptionAdminResponse{
		ID:          row.ID,
		Field:       row.Field,
		Year:        row.Year,
		Month:       row.Month,
		Absorption:  row.Absorption,
		Activities:  row.Activities,
		CreatedDate: row.CreatedDate,
		CreatedBy:   row.CreatedBy,
		UpdatedDate: row.UpdatedDate,
		UpdatedBy:   row.UpdatedBy,
		Ceiling:     row.Ceiling,
		Realization: row.Realization,
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Budget absorption created successfully",
		Data:    resp,
	}
	respondWithJSON(w, http.StatusCreated, response)
}

// UpdateAbsorption PUT /v2/admin/statistic/absorption/{id}
func (h *BudgetAbsorptionHandler) UpdateAbsorption(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	var payload models.BudgetAbsorptionUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if err := validate.Struct(payload); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	row, err := h.service.Update(uint(id64), &payload)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update budget absorption")
		return
	}

	resp := models.BudgetAbsorptionAdminResponse{
		ID:          row.ID,
		Field:       row.Field,
		Year:        row.Year,
		Month:       row.Month,
		Absorption:  row.Absorption,
		Activities:  row.Activities,
		CreatedDate: row.CreatedDate,
		CreatedBy:   row.CreatedBy,
		UpdatedDate: row.UpdatedDate,
		UpdatedBy:   row.UpdatedBy,
		Ceiling:     row.Ceiling,
		Realization: row.Realization,
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Budget absorption updated successfully",
		Data:    resp,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// DeleteAbsorption DELETE /v2/admin/statistic/absorption/{id}
func (h *BudgetAbsorptionHandler) DeleteAbsorption(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	if err := h.service.Delete(uint(id64)); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete budget absorption")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Budget absorption deleted successfully",
		Data:    nil,
	}
	respondWithJSON(w, http.StatusOK, response)
}
