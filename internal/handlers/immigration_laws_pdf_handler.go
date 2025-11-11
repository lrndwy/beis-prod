package handlers

import (
	"net/http"
	"strings"

	"github.com/go-chi/render"

	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
)

// ImmigrationLawsPdfHandler handles immigration laws PDF endpoints
type ImmigrationLawsPdfHandler struct {
	pdfService services.ImmigrationLawsPdfServiceInterface
}

// NewImmigrationLawsPdfHandler creates a new immigration laws PDF handler
func NewImmigrationLawsPdfHandler(pdfService services.ImmigrationLawsPdfServiceInterface) *ImmigrationLawsPdfHandler {
	return &ImmigrationLawsPdfHandler{
		pdfService: pdfService,
	}
}

// GetImmigrationLawsPdf handles GET /v2/immigration-law-pdf (Client)
func (h *ImmigrationLawsPdfHandler) GetImmigrationLawsPdf(w http.ResponseWriter, r *http.Request) {
	// Get or create PDF record
	pdf, err := h.pdfService.GetOrCreateImmigrationLawsPdf()
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve immigration laws PDF",
			Error:   err.Error(),
		})
		return
	}

	// Transform to response format
	pdfResponse := h.pdfService.TransformToResponse(pdf)

	render.JSON(w, r, pdfResponse)
}

// GetAdminImmigrationLawsPdf handles GET /v2/admin/immigration-law-pdf (Admin)
func (h *ImmigrationLawsPdfHandler) GetAdminImmigrationLawsPdf(w http.ResponseWriter, r *http.Request) {
	// Get or create PDF record
	pdf, err := h.pdfService.GetOrCreateImmigrationLawsPdf()
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve immigration laws PDF",
			Error:   err.Error(),
		})
		return
	}

	// Transform to response format
	pdfResponse := h.pdfService.TransformToResponse(pdf)

	render.JSON(w, r, pdfResponse)
}

// UpdateImmigrationLawsPdf handles PUT /v2/admin/immigration-law-pdf (Admin)
func (h *ImmigrationLawsPdfHandler) UpdateImmigrationLawsPdf(w http.ResponseWriter, r *http.Request) {
	// Parse form data
	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to parse form data",
			Error:   err.Error(),
		})
		return
	}

	// Handle PDF file upload
	pdfFile := ""
	file, header, err := r.FormFile("pdf_file")
	if err == nil && file != nil {
		defer file.Close()

		// Validate file type
		if !strings.HasSuffix(strings.ToLower(header.Filename), ".pdf") {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Only PDF files are allowed",
			})
			return
		}

		// Upload file
		uploadDir := "./static/laws"
		pdfFile, err = saveUploadedFile(header, uploadDir)
		if err != nil {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "Failed to upload PDF file",
				Error:   err.Error(),
			})
			return
		}
	} else {
		// If no file uploaded, check for pdf_file form value (manual path)
		pdfFile = r.FormValue("pdf_file")
		if pdfFile == "" {
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Message: "PDF file is required",
			})
			return
		}
	}

	// Get or create PDF record
	pdf, err := h.pdfService.GetOrCreateImmigrationLawsPdf()
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to get immigration laws PDF",
			Error:   err.Error(),
		})
		return
	}

	// Update PDF file path
	pdf.PdfFile = pdfFile

	// Update PDF
	if err := h.pdfService.UpdateImmigrationLawsPdf(pdf); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Message: "Failed to update immigration laws PDF",
			Error:   err.Error(),
		})
		return
	}

	// Transform to response format
	pdfResponse := h.pdfService.TransformToResponse(pdf)

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Message: "Immigration laws PDF updated successfully",
		Data:    pdfResponse,
	})
}
