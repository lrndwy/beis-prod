package models

import (
	"time"
)

// BudgetAbsorption represents budget_absorption model
type BudgetAbsorption struct {
	ID          int32      `json:"id" gorm:"primaryKey;autoIncrement"`
	Field       string     `json:"field" gorm:"type:varchar(255);not null"`
	Year        int32      `json:"year" gorm:"not null"`
	Month       int32      `json:"month" gorm:"not null"`
	Absorption  string     `json:"absorption" gorm:"type:varchar(255)"`
	Activities  int32      `json:"activities" gorm:"type:int;not null"`
	CreatedDate time.Time  `json:"created_date" gorm:"type:timestamptz;not null"`
	CreatedBy   int32      `json:"created_by" gorm:"not null"`
	UpdatedDate *time.Time `json:"updated_date,omitempty" gorm:"type:timestamptz"`
	UpdatedBy   *int32     `json:"updated_by,omitempty"`
	Ceiling     int64      `json:"ceiling" gorm:"type:bigint;not null"`
	Realization int64      `json:"realization" gorm:"type:bigint;not null"`
}

// TableName specifies the table name for BudgetAbsorption model
func (BudgetAbsorption) TableName() string {
	return "budget_absorption"
}

// BudgetAbsorptionRequest represents budget absorption creation/update request
type BudgetAbsorptionRequest struct {
	Field       string `json:"field" validate:"required,startswith=Bidang|oneof=TPI Doklanintalkim TIKKIM Inteldakim TU"`
	Year        int32  `json:"year" validate:"omitempty,min=1900,max=2100"`
	Month       int32  `json:"month" validate:"omitempty,min=1,max=12"`
	MonthYear   string `json:"month_year" validate:"omitempty,month_year_or_separate"` // Frontend sends "10-2025" format
	Absorption  string `json:"absorption" validate:"omitempty,max=255"`
	Activities  int32  `json:"activities" validate:"omitempty"`
	Ceiling     int64  `json:"ceiling" validate:"required,min=0"`
	Realization int64  `json:"realization" validate:"required,min=0"`
}

// BudgetAbsorptionCreateRequest represents budget absorption creation request with audit fields
type BudgetAbsorptionCreateRequest struct {
	BudgetAbsorptionRequest
	CreatedBy int32 `json:"created_by" validate:"required"`
}

// BudgetAbsorptionUpdateRequest represents budget absorption update request
type BudgetAbsorptionUpdateRequest struct {
	Field       *string    `json:"field" validate:"omitempty,startswith=Bidang|oneof=TPI Doklanintalkim TIKKIM Inteldakim TU"`
	Year        *int32     `json:"year" validate:"omitempty,min=1900,max=2100"`
	Month       *int32     `json:"month" validate:"omitempty,min=1,max=12"`
	MonthYear   *string    `json:"month_year" validate:"omitempty,month_year_or_separate"` // Frontend sends "10-2025" format
	Absorption  *string    `json:"absorption" validate:"omitempty,max=255"`
	Activities  *int32     `json:"activities" validate:"omitempty"`
	Ceiling     *int64     `json:"ceiling" validate:"omitempty,min=0"`
	Realization *int64     `json:"realization" validate:"omitempty,min=0"`
	UpdatedBy   *int32     `json:"updated_by" validate:"omitempty"`
}

// BudgetAbsorptionResponse represents budget absorption response for client
type BudgetAbsorptionResponse struct {
	ID          int32      `json:"id"`
	Field       string     `json:"field"`
	Year        int32      `json:"year"`
	Month       int32      `json:"month"`
	Absorption  string     `json:"absorption"`
	Activities  int32      `json:"activities"`
	CreatedDate time.Time  `json:"created_date"`
	CreatedBy   int32      `json:"created_by"`
	UpdatedDate *time.Time `json:"updated_date,omitempty"`
	UpdatedBy   *int32     `json:"updated_by,omitempty"`
	Ceiling     int64      `json:"ceiling"`
	Realization int64      `json:"realization"`
}

// BudgetAbsorptionAdminResponse represents budget absorption response for admin
type BudgetAbsorptionAdminResponse struct {
	ID          int32      `json:"id"`
	Field       string     `json:"field"`
	Year        int32      `json:"year"`
	Month       int32      `json:"month"`
	Absorption  string     `json:"absorption"`
	Activities  int32      `json:"activities"`
	CreatedDate time.Time  `json:"created_date"`
	CreatedBy   int32      `json:"created_by"`
	UpdatedDate *time.Time `json:"updated_date,omitempty"`
	UpdatedBy   *int32     `json:"updated_by,omitempty"`
	Ceiling     int64      `json:"ceiling"`
	Realization int64      `json:"realization"`
}

// BudgetAbsorptionChartResponse represents chart data for /v2/statistic/absorption/chart endpoint
type BudgetAbsorptionChartResponse struct {
	Fields     []string                      `json:"fields"`
	Data       []BudgetAbsorptionChartData   `json:"data"`
	Summary    BudgetAbsorptionChartSummary  `json:"summary"`
}

// BudgetAbsorptionChartData represents individual chart data point
type BudgetAbsorptionChartData struct {
	Month       int32   `json:"month"`
	Ceiling     int64   `json:"ceiling"`
	Realization int64   `json:"realization"`
	Activities  int64   `json:"activities"`
	Percentage  float64 `json:"percentage"`
}

// BudgetAbsorptionChartSummary represents summary data for the chart
type BudgetAbsorptionChartSummary struct {
	TotalCeiling      int64   `json:"total_ceiling"`
	TotalRealization  int64   `json:"total_realization"`
	TotalActivities   int64   `json:"total_activities"`
	OverallPercentage float64 `json:"overall_percentage"`
}

// AbsorptionData represents absorption data with percentage and total activities
type AbsorptionData struct {
	Percentage      float64 `json:"percentage"`
	TotalActivities int64   `json:"total_activities"`
}

// BudgetAbsorptionChartCustomResponse represents custom chart data format for /v2/statistic/absorption/chart endpoint
type BudgetAbsorptionChartCustomResponse struct {
	CeilingTotal     int64                                   `json:"ceiling_total"`
	RealizationTotal int64                                   `json:"realization_total"`
	ActivitiesTotal  int64                                   `json:"activities_total"`
	BudgetSurplus    int64                                   `json:"budget_surplus"`
	Absorption       map[string]map[string]AbsorptionData    `json:"absorption"`
}

// Helper function to get month name in Indonesian
func GetMonthName(month int32) string {
	months := map[int32]string{
		1:  "januari",
		2:  "februari",
		3:  "maret",
		4:  "april",
		5:  "mei",
		6:  "juni",
		7:  "juli",
		8:  "agustus",
		9:  "september",
		10: "oktober",
		11: "november",
		12: "desember",
	}
	return months[month]
}
