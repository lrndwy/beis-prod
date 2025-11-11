package handlers

import (
	"net/http"
	"time"

	"github.com/xuri/excelize/v2"

	"backend-go-chi/internal/services"
)

// ExportHandler handles export HTTP requests
type ExportHandler struct {
	exportService services.ExportServiceInterface
}

// NewExportHandler creates a new export handler
func NewExportHandler(exportService services.ExportServiceInterface) *ExportHandler {
	return &ExportHandler{
		exportService: exportService,
	}
}

// ExportInternshipApplications exports all internship applications to Excel
func (h *ExportHandler) ExportInternshipApplications(w http.ResponseWriter, r *http.Request) {
	// Generate Excel file
	file, err := h.exportService.ExportInternshipApplications()
	if err != nil {
		http.Error(w, "Failed to generate internship applications export: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Set response headers for Excel download
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=internship-applications-"+time.Now().Format("2006-01-02")+".xlsx")

	// Write file to response
	if err := file.Write(w); err != nil {
		http.Error(w, "Failed to write Excel file: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// ExportKainRequests exports all kain requests to Excel
func (h *ExportHandler) ExportKainRequests(w http.ResponseWriter, r *http.Request) {
	// Generate Excel file
	file, err := h.exportService.ExportKainRequests()
	if err != nil {
		http.Error(w, "Failed to generate kain requests export: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Set response headers for Excel download
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=kain-requests-"+time.Now().Format("2006-01-02")+".xlsx")

	// Write file to response
	if err := file.Write(w); err != nil {
		http.Error(w, "Failed to write Excel file: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// ExportButtonRequests exports all button requests to Excel
func (h *ExportHandler) ExportButtonRequests(w http.ResponseWriter, r *http.Request) {
	// Generate Excel file
	file, err := h.exportService.ExportButtonRequests()
	if err != nil {
		http.Error(w, "Failed to generate button requests export: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Set response headers for Excel download
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=button-requests-"+time.Now().Format("2006-01-02")+".xlsx")

	// Write file to response
	if err := file.Write(w); err != nil {
		http.Error(w, "Failed to write Excel file: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// ExportAllData exports all data (internship, kain, button) to a single Excel file with multiple sheets
func (h *ExportHandler) ExportAllData(w http.ResponseWriter, r *http.Request) {
	// Create new Excel file
	file := excelize.NewFile()

	// Export internship applications to first sheet
	internshipFile, err := h.exportService.ExportInternshipApplications()
	if err != nil {
		http.Error(w, "Failed to generate internship applications export: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Copy internship sheet to main file
	if err := h.copySheetToFile(internshipFile, file, "Internship Applications", 0); err != nil {
		http.Error(w, "Failed to copy internship applications sheet: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Export kain requests to second sheet
	kainFile, err := h.exportService.ExportKainRequests()
	if err != nil {
		http.Error(w, "Failed to generate kain requests export: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Copy kain sheet to main file
	if err := h.copySheetToFile(kainFile, file, "KAIN Requests", 1); err != nil {
		http.Error(w, "Failed to copy kain requests sheet: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Export button requests to third sheet
	buttonFile, err := h.exportService.ExportButtonRequests()
	if err != nil {
		http.Error(w, "Failed to generate button requests export: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Copy button sheet to main file
	if err := h.copySheetToFile(buttonFile, file, "Button Requests", 2); err != nil {
		http.Error(w, "Failed to copy button requests sheet: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Create summary sheet
	if err := h.createSummarySheet(file); err != nil {
		http.Error(w, "Failed to create summary sheet: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Set first sheet as active
	file.SetActiveSheet(0)

	// Set response headers for Excel download
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=all-satu-data-"+time.Now().Format("2006-01-02")+".xlsx")

	// Write file to response
	if err := file.Write(w); err != nil {
		http.Error(w, "Failed to write Excel file: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// copySheetToFile copies a sheet from source file to destination file
func (h *ExportHandler) copySheetToFile(sourceFile, destFile *excelize.File, sheetName string, sheetIndex int) error {
	// Get all rows from source sheet
	rows, err := sourceFile.GetRows(sheetName)
	if err != nil {
		return err
	}

	// Create new sheet in destination file if needed
	if sheetIndex == 0 {
		// Rename the default sheet
		destFile.SetSheetName("Sheet1", sheetName)
	} else {
		// Create new sheet
		destFile.NewSheet(sheetName)
	}

	// Copy all data to destination sheet
	for rowIndex, row := range rows {
		for colIndex, cellValue := range row {
			if cellValue != "" {
				cell, err := excelize.CoordinatesToCellName(colIndex+1, rowIndex+1)
				if err != nil {
					continue
				}
				destFile.SetCellValue(sheetName, cell, cellValue)
			}
		}
	}

	return nil
}

// createSummarySheet creates a summary sheet with statistics
func (h *ExportHandler) createSummarySheet(file *excelize.File) error {
	// Create summary sheet
	file.NewSheet("Summary")

	// Get data counts (simplified - in real implementation, you might want to get actual counts)
	summaryData := [][]interface{}{
		{"SATU Data Export Summary", "", ""},
		{"", "", ""},
		{"Data Type", "Total Records", "Export Date"},
		{"Internship Applications", "N/A", time.Now().Format("2006-01-02 15:04:05")},
		{"KAIN Requests", "N/A", time.Now().Format("2006-01-02 15:04:05")},
		{"Button Requests", "N/A", time.Now().Format("2006-01-02 15:04:05")},
		{"", "", ""},
		{"Export Information", "", ""},
		{"Generated By", "SATU Export System", ""},
		{"Export Date", time.Now().Format("2006-01-02 15:04:05"), ""},
		{"Format", "Microsoft Excel (.xlsx)", ""},
	}

	// Write summary data
	for i, row := range summaryData {
		for j, value := range row {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+1)
			file.SetCellValue("Summary", cell, value)
		}
	}

	// Style the summary header
	headerStyle, _ := file.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Size:   14,
			Color:  "366092",
		},
	})

	file.SetCellStyle("Summary", "A1", "A1", headerStyle)

	return nil
}
