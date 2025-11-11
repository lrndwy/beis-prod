package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
)

// ImmigrationLawsChapterHandler handles immigration laws chapter endpoints
type ImmigrationLawsChapterHandler struct {
	chapterService services.ImmigrationLawsChapterServiceInterface
}

// NewImmigrationLawsChapterHandler creates a new immigration laws chapter handler
func NewImmigrationLawsChapterHandler(chapterService services.ImmigrationLawsChapterServiceInterface) *ImmigrationLawsChapterHandler {
	return &ImmigrationLawsChapterHandler{
		chapterService: chapterService,
	}
}

// GetImmigrationLawsChapters handles GET /v2/immigration-laws-chapter (Client)
func (h *ImmigrationLawsChapterHandler) GetImmigrationLawsChapters(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	page := 1
	limit := 10

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	// Get chapters
	chapters, total, err := h.chapterService.GetAllChapters(page, limit)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve immigration laws chapters",
			Error:   err.Error(),
		})
		return
	}

	// Transform to response format
	chapterResponses := h.chapterService.TransformToChapterResponse(chapters)

	// Build pagination info
	pagination := buildPagination(r, page, limit, total)

	render.JSON(w, r, models.APIResponse{
		Success:    true,
		Message:    "Daftar Bab berhasil diambil",
		Data:       chapterResponses,
		Pagination: pagination,
		Total:      &total,
	})
}

// GetAdminImmigrationLawsChapters handles GET /v2/admin/immigration-laws-chapter (Admin)
func (h *ImmigrationLawsChapterHandler) GetAdminImmigrationLawsChapters(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	page := 1
	limit := 10

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	// Get chapters
	chapters, total, err := h.chapterService.GetAllChapters(page, limit)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve immigration laws chapters",
			Error:   err.Error(),
		})
		return
	}

	// Transform to response format
	chapterResponses := h.chapterService.TransformToChapterResponse(chapters)

	// Build pagination info
	pagination := buildPagination(r, page, limit, total)

	render.JSON(w, r, models.APIResponse{
		Success:    true,
		Message:    "Daftar Bab berhasil diambil",
		Data:       chapterResponses,
		Pagination: pagination,
		Total:      &total,
	})
}

// CreateImmigrationLawsChapter handles POST /v2/admin/immigration-laws-chapter (Admin)
func (h *ImmigrationLawsChapterHandler) CreateImmigrationLawsChapter(w http.ResponseWriter, r *http.Request) {
	var req models.ImmigrationLawsChapterRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid request format",
			Error:   err.Error(),
		})
		return
	}

	// Validate request
	if err := validate.Struct(req); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Validation failed",
			Error:   err.Error(),
		})
		return
	}

	// Create chapter
	chapter := &models.ImmigrationLawsChapter{
		Title: req.Title,
	}

	if err := h.chapterService.CreateChapter(chapter); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to create immigration laws chapter",
			Error:   err.Error(),
		})
		return
	}

	// Transform to response format
	chapterResponse := h.chapterService.TransformToChapterResponse([]*models.ImmigrationLawsChapter{chapter})

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Message: "Immigration laws chapter created successfully",
		Data:    chapterResponse[0],
	})
}

// UpdateImmigrationLawsChapter handles PUT /v2/admin/immigration-laws-chapter/:id (Admin)
func (h *ImmigrationLawsChapterHandler) UpdateImmigrationLawsChapter(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid chapter ID",
			Error:   err.Error(),
		})
		return
	}

	var req models.ImmigrationLawsChapterUpdateRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid request format",
			Error:   err.Error(),
		})
		return
	}

	// Validate request
	if err := validate.Struct(req); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Validation failed",
			Error:   err.Error(),
		})
		return
	}

	// Get existing chapter
	chapter, err := h.chapterService.GetChapterByID(uint(id))
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Chapter not found",
			Error:   err.Error(),
		})
		return
	}

	// Update chapter
	chapter.Title = req.Title

	if err := h.chapterService.UpdateChapter(chapter); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to update immigration laws chapter",
			Error:   err.Error(),
		})
		return
	}

	// Transform to response format
	chapterResponse := h.chapterService.TransformToChapterResponse([]*models.ImmigrationLawsChapter{chapter})

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Message: "Immigration laws chapter updated successfully",
		Data:    chapterResponse[0],
	})
}

// DeleteImmigrationLawsChapter handles DELETE /v2/admin/immigration-laws-chapter/:id (Admin)
func (h *ImmigrationLawsChapterHandler) DeleteImmigrationLawsChapter(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid chapter ID",
			Error:   err.Error(),
		})
		return
	}

	if err := h.chapterService.DeleteChapter(uint(id)); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to delete immigration laws chapter",
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Message: "Immigration laws chapter deleted successfully",
	})
}

// ImmigrationLawsHandler handles immigration laws endpoints
type ImmigrationLawsHandler struct {
	lawsService services.ImmigrationLawsServiceInterface
}

// NewImmigrationLawsHandler creates a new immigration laws handler
func NewImmigrationLawsHandler(lawsService services.ImmigrationLawsServiceInterface) *ImmigrationLawsHandler {
	return &ImmigrationLawsHandler{
		lawsService: lawsService,
	}
}

// GetImmigrationLaws handles GET /v2/immigration-laws (Client)
func (h *ImmigrationLawsHandler) GetImmigrationLaws(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	page := 1
	limit := 10
	var chapterID uint

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if chapterIDStr := r.URL.Query().Get("chapter_id"); chapterIDStr != "" {
		if c, err := strconv.ParseUint(chapterIDStr, 10, 32); err == nil {
			chapterID = uint(c)
		}
	}

	// Get laws
	laws, total, err := h.lawsService.GetAllLaws(page, limit, chapterID)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve immigration laws",
			Error:   err.Error(),
		})
		return
	}

	// Transform to client response format (without is_active field)
	lawResponses := h.lawsService.TransformToClientResponse(laws)

	// Build pagination info
	pagination := buildPagination(r, page, limit, total)
	if chapterID > 0 {
		// Add chapter_id to pagination URLs if filtering by chapter
		if pagination.Prev != "" {
			pagination.Prev += "&chapter_id=" + strconv.FormatUint(uint64(chapterID), 10)
		}
		if pagination.Next != "" {
			pagination.Next += "&chapter_id=" + strconv.FormatUint(uint64(chapterID), 10)
		}
	}

	render.JSON(w, r, models.APIResponse{
		Success:    true,
		Message:    "Daftar bagian dan pasal berhasil diambil",
		Data:       lawResponses,
		Pagination: pagination,
		Total:      &total,
	})
}

// GetAdminImmigrationLaws handles GET /v2/admin/immigration-laws (Admin)
func (h *ImmigrationLawsHandler) GetAdminImmigrationLaws(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	page := 1
	limit := 10
	var chapterID uint

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if chapterIDStr := r.URL.Query().Get("chapter"); chapterIDStr != "" {
		if c, err := strconv.ParseUint(chapterIDStr, 10, 32); err == nil {
			chapterID = uint(c)
		}
	}

	// Get laws
	laws, total, err := h.lawsService.GetAllLaws(page, limit, chapterID)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve immigration laws",
			Error:   err.Error(),
		})
		return
	}

	// Transform to admin response format (with is_active field)
	lawResponses := h.lawsService.TransformToAdminResponse(laws)

	// Build pagination info
	pagination := buildPagination(r, page, limit, total)
	if chapterID > 0 {
		// Add chapter parameter to pagination URLs if filtering by chapter
		if pagination.Prev != "" {
			pagination.Prev += "&chapter=" + strconv.FormatUint(uint64(chapterID), 10)
		}
		if pagination.Next != "" {
			pagination.Next += "&chapter=" + strconv.FormatUint(uint64(chapterID), 10)
		}
	}

	render.JSON(w, r, models.APIResponse{
		Success:    true,
		Message:    "Daftar bagian dan pasal berhasil diambil",
		Data:       lawResponses,
		Pagination: pagination,
		Total:      &total,
	})
}

// CreateImmigrationLaws handles POST /v2/admin/immigration-laws (Admin)
func (h *ImmigrationLawsHandler) CreateImmigrationLaws(w http.ResponseWriter, r *http.Request) {
	var req models.ImmigrationLawsRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid request format",
			Error:   err.Error(),
		})
		return
	}

	// Validate request
	if err := validate.Struct(req); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Validation failed",
			Error:   err.Error(),
		})
		return
	}

	// Create law
	law := &models.ImmigrationLaws{
		ImmigrationLawsChapterID: req.ImmigrationLawsChapterID,
		Title:                    req.Title,
		Articles:                 req.Articles,
	}

	if err := h.lawsService.CreateLaw(law); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to create immigration law",
			Error:   err.Error(),
		})
		return
	}

	// Transform to admin response format
	lawResponse := h.lawsService.TransformToAdminResponse([]*models.ImmigrationLaws{law})

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Message: "Immigration law created successfully",
		Data:    lawResponse[0],
	})
}

// UpdateImmigrationLaws handles PUT /v2/admin/immigration-laws/:id (Admin)
func (h *ImmigrationLawsHandler) UpdateImmigrationLaws(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid law ID",
			Error:   err.Error(),
		})
		return
	}

	var req models.ImmigrationLawsUpdateRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid request format",
			Error:   err.Error(),
		})
		return
	}

	// Validate request
	if err := validate.Struct(req); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Validation failed",
			Error:   err.Error(),
		})
		return
	}

	// Get existing law
	law, err := h.lawsService.GetLawByID(uint(id))
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Law not found",
			Error:   err.Error(),
		})
		return
	}

	// Update law
	law.ImmigrationLawsChapterID = req.ImmigrationLawsChapterID
	law.Title = req.Title
	law.Articles = req.Articles

	if err := h.lawsService.UpdateLaw(law); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to update immigration law",
			Error:   err.Error(),
		})
		return
	}

	// Transform to admin response format
	lawResponse := h.lawsService.TransformToAdminResponse([]*models.ImmigrationLaws{law})

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Message: "Immigration law updated successfully",
		Data:    lawResponse[0],
	})
}

// DeleteImmigrationLaws handles DELETE /v2/admin/immigration-laws/:id (Admin)
func (h *ImmigrationLawsHandler) DeleteImmigrationLaws(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Invalid law ID",
			Error:   err.Error(),
		})
		return
	}

	if err := h.lawsService.DeleteLaw(uint(id)); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to delete immigration law",
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Message: "Immigration law deleted successfully",
	})
}
