package repository

import (
	"time"

	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// BudgetAbsorptionRepositoryInterface defines budget absorption repository methods
type BudgetAbsorptionRepositoryInterface interface {
	GetClientList(limit, offset int, field, year string) ([]*models.BudgetAbsorption, int64, error)
	GetClientByID(id uint) (*models.BudgetAbsorption, error)
	GetAdminList(limit, offset int, field, year string) ([]*models.BudgetAbsorption, int64, error)
	GetAdminByID(id uint) (*models.BudgetAbsorption, error)
	GetChartData(year int) (*models.BudgetAbsorptionChartResponse, error)
	GetChartDataCustom(year int) (*models.BudgetAbsorptionChartCustomResponse, error)
	Create(budgetAbsorption *models.BudgetAbsorption) error
	Update(budgetAbsorption *models.BudgetAbsorption) error
	Delete(id uint) error
}

// BudgetAbsorptionRepository implements BudgetAbsorptionRepositoryInterface
type BudgetAbsorptionRepository struct {
	db *gorm.DB
}

// NewBudgetAbsorptionRepository creates a new budget absorption repository
func NewBudgetAbsorptionRepository(db *gorm.DB) BudgetAbsorptionRepositoryInterface {
	return &BudgetAbsorptionRepository{db: db}
}

// GetClientList gets budget absorptions for client with pagination and filters
func (r *BudgetAbsorptionRepository) GetClientList(limit, offset int, field, year string) ([]*models.BudgetAbsorption, int64, error) {
	var budgetAbsorptions []*models.BudgetAbsorption
	var total int64

	// Build query with filters
	query := r.db.Model(&models.BudgetAbsorption{})

	if field != "" {
		query = query.Where("field = ?", field)
	}

	if year != "" {
		query = query.Where("year = ?", year)
	}

	// Count records with filters
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results with filters
	query = r.db

	if field != "" {
		query = query.Where("field = ?", field)
	}

	if year != "" {
		query = query.Where("year = ?", year)
	}

	err := query.Limit(limit).
		Offset(offset).
		Order("year DESC, month DESC").
		Find(&budgetAbsorptions).Error

	return budgetAbsorptions, total, err
}

// GetClientByID gets budget absorption by ID for client
func (r *BudgetAbsorptionRepository) GetClientByID(id uint) (*models.BudgetAbsorption, error) {
	var budgetAbsorption models.BudgetAbsorption
	err := r.db.Where("id = ?", id).First(&budgetAbsorption).Error
	if err != nil {
		return nil, err
	}
	return &budgetAbsorption, nil
}

// GetAdminList gets all budget absorptions for admin with pagination and filters
func (r *BudgetAbsorptionRepository) GetAdminList(limit, offset int, field, year string) ([]*models.BudgetAbsorption, int64, error) {
	var budgetAbsorptions []*models.BudgetAbsorption
	var total int64

	// Build query with filters
	query := r.db.Model(&models.BudgetAbsorption{})

	if field != "" {
		query = query.Where("field = ?", field)
	}

	if year != "" {
		query = query.Where("year = ?", year)
	}

	// Count total records with filters
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results with filters
	query = r.db

	if field != "" {
		query = query.Where("field = ?", field)
	}

	if year != "" {
		query = query.Where("year = ?", year)
	}

	err := query.Limit(limit).
		Offset(offset).
		Order("year DESC, month DESC").
		Find(&budgetAbsorptions).Error

	return budgetAbsorptions, total, err
}

// GetAdminByID gets budget absorption by ID for admin
func (r *BudgetAbsorptionRepository) GetAdminByID(id uint) (*models.BudgetAbsorption, error) {
	var budgetAbsorption models.BudgetAbsorption
	err := r.db.Where("id = ?", id).First(&budgetAbsorption).Error
	if err != nil {
		return nil, err
	}
	return &budgetAbsorption, nil
}

// GetChartData gets chart data for budget absorption based on year
func (r *BudgetAbsorptionRepository) GetChartData(year int) (*models.BudgetAbsorptionChartResponse, error) {
	currentYear := time.Now().Year()
	currentMonth := int32(time.Now().Month())

	var startMonth, endMonth int32

	// Determine month range based on year
	if year < currentYear {
		// If year < current year, get July to December
		startMonth = 7
		endMonth = 12
	} else if year == currentYear {
		// If year == current year, get current month to 6 months before
		if currentMonth > 6 {
			startMonth = currentMonth - 5
			endMonth = currentMonth
		} else {
			// If current month is Jan-Jun, get Jan to current month
			startMonth = 1
			endMonth = currentMonth
		}
	} else {
		// Future year, get full year
		startMonth = 1
		endMonth = 12
	}

	// Get all unique fields for the given year
	var fields []string
	err := r.db.Model(&models.BudgetAbsorption{}).
		Select("DISTINCT field").
		Where("year = ?", year).
		Order("field ASC").
		Pluck("field", &fields).Error
	if err != nil {
		return nil, err
	}

	// Initialize chart response
	response := &models.BudgetAbsorptionChartResponse{
		Fields: fields,
		Data:   make([]models.BudgetAbsorptionChartData, 0),
		Summary: models.BudgetAbsorptionChartSummary{
			TotalCeiling:      0,
			TotalRealization:  0,
			TotalActivities:   0,
			OverallPercentage: 0,
		},
	}

	// Get data for each month in the range
	for month := startMonth; month <= endMonth; month++ {
		var results []struct {
			Field       string
			Ceiling     int64
			Realization int64
			Activities  int64
		}

		// Query aggregated data for this month across all fields
		err := r.db.Model(&models.BudgetAbsorption{}).
			Select("field, SUM(ceiling) as ceiling, SUM(realization) as realization, SUM(activities) as activities").
			Where("year = ? AND month = ?", year, month).
			Group("field").
			Order("field ASC").
			Scan(&results).Error
		if err != nil {
			return nil, err
		}

		// Calculate totals for this month
		var monthCeiling, monthRealization, monthActivities int64
		for _, result := range results {
			monthCeiling += result.Ceiling
			monthRealization += result.Realization
			monthActivities += result.Activities
		}

		// Calculate percentage
		var percentage float64
		if monthCeiling > 0 {
			percentage = float64(monthRealization) / float64(monthCeiling) * 100
		}

		// Add to chart data
		response.Data = append(response.Data, models.BudgetAbsorptionChartData{
			Month:       month,
			Ceiling:     monthCeiling,
			Realization: monthRealization,
			Activities:  monthActivities,
			Percentage:  percentage,
		})

		// Update summary
		response.Summary.TotalCeiling += monthCeiling
		response.Summary.TotalRealization += monthRealization
		response.Summary.TotalActivities += monthActivities
	}

	// Calculate overall percentage
	if response.Summary.TotalCeiling > 0 {
		response.Summary.OverallPercentage = float64(response.Summary.TotalRealization) / float64(response.Summary.TotalCeiling) * 100
	}

	return response, nil
}

// GetChartDataCustom gets chart data in custom format for budget absorption based on year
func (r *BudgetAbsorptionRepository) GetChartDataCustom(year int) (*models.BudgetAbsorptionChartCustomResponse, error) {
	// Get all unique fields for the given year
	var fields []string
	err := r.db.Model(&models.BudgetAbsorption{}).
		Select("DISTINCT field").
		Where("year = ?", year).
		Order("field ASC").
		Pluck("field", &fields).Error
	if err != nil {
		return nil, err
	}

	// Initialize custom chart response
	response := &models.BudgetAbsorptionChartCustomResponse{
		CeilingTotal:     0,
		RealizationTotal: 0,
		ActivitiesTotal:  0,
		BudgetSurplus:    0,
		Absorption:       make(map[string]map[string]models.AbsorptionData),
	}

	// Initialize absorption map for each field
	for _, field := range fields {
		response.Absorption[field] = make(map[string]models.AbsorptionData)
	}

	// Get all unique months for the given year that have data
	var months []int32
	err = r.db.Model(&models.BudgetAbsorption{}).
		Select("DISTINCT month").
		Where("year = ?", year).
		Order("month ASC").
		Pluck("month", &months).Error
	if err != nil {
		return nil, err
	}

	// Get data for each month that has data in the given year
	for _, month := range months {
		var results []struct {
			Field       string
			Ceiling     int64
			Realization int64
			Activities  int64
		}

		// Query aggregated data for this month across all fields
		err := r.db.Model(&models.BudgetAbsorption{}).
			Select("field, SUM(ceiling) as ceiling, SUM(realization) as realization, SUM(activities) as activities").
			Where("year = ? AND month = ?", year, month).
			Group("field").
			Order("field ASC").
			Scan(&results).Error
		if err != nil {
			return nil, err
		}

		// Process each field for this month
		for _, result := range results {
			// Calculate percentage for this field and month
			var percentage float64
			if result.Ceiling > 0 {
				percentage = float64(result.Realization) / float64(result.Ceiling) * 100
			}

			// Add to absorption map with Indonesian month name
			monthName := models.GetMonthName(month)
			response.Absorption[result.Field][monthName] = models.AbsorptionData{
				Percentage:      percentage,
				TotalActivities: result.Activities,
			}

			// Update totals
			response.CeilingTotal += result.Ceiling
			response.RealizationTotal += result.Realization
			response.ActivitiesTotal += result.Activities
		}
	}

	// Calculate budget surplus
	response.BudgetSurplus = response.CeilingTotal - response.RealizationTotal

	return response, nil
}

// Create creates a new budget absorption
func (r *BudgetAbsorptionRepository) Create(budgetAbsorption *models.BudgetAbsorption) error {
	return r.db.Create(budgetAbsorption).Error
}

// Update updates budget absorption
func (r *BudgetAbsorptionRepository) Update(budgetAbsorption *models.BudgetAbsorption) error {
	return r.db.Save(budgetAbsorption).Error
}

// Delete deletes budget absorption
func (r *BudgetAbsorptionRepository) Delete(id uint) error {
	return r.db.Delete(&models.BudgetAbsorption{}, id).Error
}
