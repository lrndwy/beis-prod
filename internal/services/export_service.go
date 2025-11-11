package services

import (
	"fmt"

	"github.com/xuri/excelize/v2"

	"backend-go-chi/internal/models"
)

// ExportServiceInterface defines export service methods
type ExportServiceInterface interface {
	ExportInternshipApplications() (*excelize.File, error)
	ExportKainRequests() (*excelize.File, error)
	ExportButtonRequests() (*excelize.File, error)
}

// ExportService implements ExportServiceInterface
type ExportService struct {
	internshipService SatuApplicationInternshipServiceInterface
	kainService       SatuKainServiceInterface
	buttonService     SatuButtonServiceInterface
}

// NewExportService creates a new export service
func NewExportService(
	internshipService SatuApplicationInternshipServiceInterface,
	kainService SatuKainServiceInterface,
	buttonService SatuButtonServiceInterface,
) ExportServiceInterface {
	return &ExportService{
		internshipService: internshipService,
		kainService:       kainService,
		buttonService:     buttonService,
	}
}

// ExportInternshipApplications exports all internship applications to Excel
func (s *ExportService) ExportInternshipApplications() (*excelize.File, error) {
	f := excelize.NewFile()
	sheetName := "Internship Applications"

	// Set sheet name
	f.SetSheetName("Sheet1", sheetName)

	// Define headers
	headers := []string{
		"ID", "Full Name", "ID Card Number", "University Name", "Major",
		"Email", "WhatsApp Number", "Internship Start Date", "Internship End Date",
		"Applied Position", "Application Date", "Status", "Notes",
		"KTP File Path", "Student Card File Path", "Recommendation Letter File Path",
		"Internship Acceptance Letter Path", "Created At", "Updated At",
	}

	// Create styled header
	if err := s.createStyledHeader(f, sheetName, headers); err != nil {
		return nil, err
	}

	// Get all data
	applications, _, err := s.internshipService.GetAllApplications(1, 100000, "")
	if err != nil {
		return nil, fmt.Errorf("failed to get internship applications: %w", err)
	}

	// Add data to sheet
	if err := s.addInternshipData(f, sheetName, applications); err != nil {
		return nil, err
	}

	// Apply advanced formatting
	s.applyAdvancedFormatting(f, sheetName, len(headers), len(applications))

	return f, nil
}

// ExportKainRequests exports all kain requests to Excel
func (s *ExportService) ExportKainRequests() (*excelize.File, error) {
	f := excelize.NewFile()
	sheetName := "KAIN Requests"

	// Set sheet name
	f.SetSheetName("Sheet1", sheetName)

	// Define headers
	headers := []string{
		"ID", "Full Name", "Company", "Position", "Email", "WhatsApp Number",
		"Reason", "Company Address", "KTP File Path", "Request Letter File Path",
		"KAIN Letter File Path", "Status", "Created At", "Updated At",
	}

	// Create styled header
	if err := s.createStyledHeader(f, sheetName, headers); err != nil {
		return nil, err
	}

	// Get all data
	kains, _, err := s.kainService.GetAllKains(1, 100000)
	if err != nil {
		return nil, fmt.Errorf("failed to get kain requests: %w", err)
	}

	// Add data to sheet
	if err := s.addKainData(f, sheetName, kains); err != nil {
		return nil, err
	}

	// Apply advanced formatting
	s.applyAdvancedFormatting(f, sheetName, len(headers), len(kains))

	return f, nil
}

// ExportButtonRequests exports all button requests to Excel
func (s *ExportService) ExportButtonRequests() (*excelize.File, error) {
	f := excelize.NewFile()
	sheetName := "Button Requests"

	// Set sheet name
	f.SetSheetName("Sheet1", sheetName)

	// Define headers
	headers := []string{
		"ID", "Nama", "Email", "WhatsApp Number", "Application Date",
		"Intended Recipient", "KTP File Path", "Needs Notes", "Origin", "Created At",
	}

	// Create styled header
	if err := s.createStyledHeader(f, sheetName, headers); err != nil {
		return nil, err
	}

	// Get all data
	buttons, _, err := s.buttonService.GetAllButtons(1, 100000)
	if err != nil {
		return nil, fmt.Errorf("failed to get button requests: %w", err)
	}

	// Add data to sheet
	if err := s.addButtonData(f, sheetName, buttons); err != nil {
		return nil, err
	}

	// Apply advanced formatting
	s.applyAdvancedFormatting(f, sheetName, len(headers), len(buttons))

	return f, nil
}

// createStyledHeader creates a styled header row
func (s *ExportService) createStyledHeader(f *excelize.File, sheetName string, headers []string) error {
	// Create header style
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Size:   12,
			Color:  "FFFFFF",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"366092"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})
	if err != nil {
		return err
	}

	// Write headers
	for i, header := range headers {
		cell := fmt.Sprintf("%s1", s.getExcelColumn(i))
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}

	return nil
}

// addInternshipData adds internship application data to sheet
func (s *ExportService) addInternshipData(f *excelize.File, sheetName string, applications []*models.SatuApplicationInternship) error {
	for i, app := range applications {
		row := i + 2
		data := []interface{}{
			app.ID,
			app.FullName,
			app.IDCardNumber,
			app.UniversityName,
			app.Major,
			app.Email,
			app.WhatsAppNumber,
			app.InternshipStartDate.Format("2006-01-02"),
			app.InternshipEndDate.Format("2006-01-02"),
			app.AppliedPosition,
			app.ApplicationDate.Format("2006-01-02"),
			app.Status,
			s.getStringValue(app.Notes),
			s.getStringValue(app.KtpFilePath),
			s.getStringValue(app.StudentCardFilePath),
			s.getStringValue(app.RecommendationLetterFilePath),
			s.getStringValue(app.InternshipAcceptanceLetterPath),
			app.CreatedAt.Format("2006-01-02 15:04:05"),
			app.UpdatedAt.Format("2006-01-02 15:04:05"),
		}

		for j, value := range data {
			cell := fmt.Sprintf("%s%d", s.getExcelColumn(j), row)
			f.SetCellValue(sheetName, cell, value)
		}
	}

	return nil
}

// addKainData adds kain request data to sheet
func (s *ExportService) addKainData(f *excelize.File, sheetName string, kains []*models.SatuKain) error {
	for i, kain := range kains {
		row := i + 2
		data := []interface{}{
			kain.ID,
			kain.FullName,
			kain.Company,
			kain.Position,
			kain.Email,
			kain.WhatsAppNumber,
			kain.Reason,
			kain.CompanyAddress,
			kain.KtpFilePath,
			kain.RequestLetterFilePath,
			s.getStringValue(kain.KainLetterFilePath),
			string(kain.Status),
			kain.CreatedAt.Format("2006-01-02 15:04:05"),
			kain.UpdatedAt.Format("2006-01-02 15:04:05"),
		}

		for j, value := range data {
			cell := fmt.Sprintf("%s%d", s.getExcelColumn(j), row)
			f.SetCellValue(sheetName, cell, value)
		}
	}

	return nil
}

// addButtonData adds button request data to sheet
func (s *ExportService) addButtonData(f *excelize.File, sheetName string, buttons []*models.SatuButton) error {
	for i, button := range buttons {
		row := i + 2
		data := []interface{}{
			button.ID,
			button.Nama,
			button.Email,
			button.WhatsAppNumber,
			button.ApplicationDate.Format("2006-01-02"),
			button.IntendedRecipient,
			button.KtpFilePath,
			button.NeedsNotes,
			button.Origin,
			button.CreatedAt.Format("2006-01-02 15:04:05"),
		}

		for j, value := range data {
			cell := fmt.Sprintf("%s%d", s.getExcelColumn(j), row)
			f.SetCellValue(sheetName, cell, value)
		}
	}

	return nil
}

// applyAdvancedFormatting applies advanced Excel formatting
func (s *ExportService) applyAdvancedFormatting(f *excelize.File, sheetName string, numCols, numRows int) {
	if numRows == 0 {
		return
	}

	// Set column widths
	for i := 0; i < numCols; i++ {
		col := s.getExcelColumn(i)
		switch i {
		case 0: // ID column
			f.SetColWidth(sheetName, col, col, 8)
		case 1, 2: // Name, ID Card columns
			f.SetColWidth(sheetName, col, col, 20)
		case 3, 4: // University, Major columns
			f.SetColWidth(sheetName, col, col, 25)
		case 5: // Email column
			f.SetColWidth(sheetName, col, col, 30)
		case 6: // WhatsApp column
			f.SetColWidth(sheetName, col, col, 15)
		case 7, 8: // Date columns
			f.SetColWidth(sheetName, col, col, 18)
		case 10: // Application Date column
			f.SetColWidth(sheetName, col, col, 18)
		case 11: // Status column
			f.SetColWidth(sheetName, col, col, 12)
		case 12: // Notes column
			f.SetColWidth(sheetName, col, col, 30)
		default:
			f.SetColWidth(sheetName, col, col, 15)
		}
	}

	// Create data row style with alternating colors
	rowStyle1, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"F8F9FA"},
			Pattern: 1,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "D3D3D3", Style: 1},
			{Type: "bottom", Color: "D3D3D3", Style: 1},
			{Type: "right", Color: "D3D3D3", Style: 1},
		},
	})

	rowStyle2, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"FFFFFF"},
			Pattern: 1,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "D3D3D3", Style: 1},
			{Type: "bottom", Color: "D3D3D3", Style: 1},
			{Type: "right", Color: "D3D3D3", Style: 1},
		},
	})

	// Apply alternating row colors
	for i := 0; i < numRows; i++ {
		row := i + 2
		style := rowStyle1
		if i%2 == 0 {
			style = rowStyle2
		}

		startCell := fmt.Sprintf("A%d", row)
		endCell := fmt.Sprintf("%s%d", s.getExcelColumn(numCols-1), row)
		f.SetCellStyle(sheetName, startCell, endCell, style)
	}

	// Add auto filter
	lastCol := s.getExcelColumn(numCols - 1)
	filterRange := fmt.Sprintf("A1:%s%d", lastCol, numRows+1)
	f.AutoFilter(sheetName, filterRange, []excelize.AutoFilterOptions{})

	// Freeze panes at row 2
	f.SetPanes(sheetName, &excelize.Panes{
		Freeze: true,
		XSplit: 0,
		YSplit: 1,
	})

	// Add conditional formatting for status column (column L for internship, M for kain)
	if sheetName == "Internship Applications" {
		s.addStatusConditionalFormatting(f, sheetName, "L", numRows+1)
	} else if sheetName == "KAIN Requests" {
		s.addStatusConditionalFormatting(f, sheetName, "M", numRows+1)
	}
}

// addStatusConditionalFormatting adds conditional formatting for status column
func (s *ExportService) addStatusConditionalFormatting(f *excelize.File, sheetName, statusCol string, lastRow int) {
	// Create styles for conditional formatting
	greenStyle, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"C6EFCE"},
			Pattern: 1,
		},
	})

	redStyle, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"FFC7CE"},
			Pattern: 1,
		},
	})

	yellowStyle, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"FFEB9C"},
			Pattern: 1,
		},
	})

	// Green for "approved"/"done"
	f.SetConditionalFormat(sheetName, fmt.Sprintf("%s2:%s%d", statusCol, statusCol, lastRow),
		[]excelize.ConditionalFormatOptions{
			{
				Type:     "cellIs",
				Criteria: "equal",
				Value:    `"approved"`,
				Format:   &greenStyle,
			},
			{
				Type:     "cellIs",
				Criteria: "equal",
				Value:    `"done"`,
				Format:   &greenStyle,
			},
		})

	// Red for "rejected"
	f.SetConditionalFormat(sheetName, fmt.Sprintf("%s2:%s%d", statusCol, statusCol, lastRow),
		[]excelize.ConditionalFormatOptions{
			{
				Type:     "cellIs",
				Criteria: "equal",
				Value:    `"rejected"`,
				Format:   &redStyle,
			},
		})

	// Yellow for "pending"
	f.SetConditionalFormat(sheetName, fmt.Sprintf("%s2:%s%d", statusCol, statusCol, lastRow),
		[]excelize.ConditionalFormatOptions{
			{
				Type:     "cellIs",
				Criteria: "equal",
				Value:    `"pending"`,
				Format:   &yellowStyle,
			},
		})
}

// getExcelColumn converts column index to Excel column name
func (s *ExportService) getExcelColumn(index int) string {
	if index < 0 {
		return ""
	}

	column := ""
	for index >= 0 {
		column = string(rune('A'+index%26)) + column
		index = index/26 - 1
	}

	return column
}

// getStringValue safely gets string value from pointer
func (s *ExportService) getStringValue(ptr *string) string {
	if ptr == nil {
		return ""
	}
	return *ptr
}
