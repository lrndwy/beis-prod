package services

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ BudgetAbsorption ------------------

// BudgetAbsorptionServiceInterface defines budget absorption service methods
type BudgetAbsorptionServiceInterface interface {
	GetClientList(page, limit int, field, year string) ([]*models.BudgetAbsorption, int64, error)
	GetClientByID(id uint) (*models.BudgetAbsorption, error)
	GetAdminList(page, limit int, field, year string) ([]*models.BudgetAbsorption, int64, error)
	GetAdminByID(id uint) (*models.BudgetAbsorption, error)
	GetChartData(year int) (*models.BudgetAbsorptionChartResponse, error)
	GetChartDataCustom(year int) (*models.BudgetAbsorptionChartCustomResponse, error)
	Create(payload *models.BudgetAbsorptionCreateRequest) (*models.BudgetAbsorption, error)
	Update(id uint, payload *models.BudgetAbsorptionUpdateRequest) (*models.BudgetAbsorption, error)
	Delete(id uint) error
}

// BudgetAbsorptionService implements BudgetAbsorptionServiceInterface
type BudgetAbsorptionService struct {
	repo repository.BudgetAbsorptionRepositoryInterface
}

// NewBudgetAbsorptionService creates a new budget absorption service
func NewBudgetAbsorptionService(repo repository.BudgetAbsorptionRepositoryInterface) BudgetAbsorptionServiceInterface {
	return &BudgetAbsorptionService{repo: repo}
}

// GetClientList gets budget absorptions for client with pagination and filters
func (s *BudgetAbsorptionService) GetClientList(page, limit int, field, year string) ([]*models.BudgetAbsorption, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetClientList(limit, offset, field, year)
}

// GetClientByID gets budget absorption by ID for client
func (s *BudgetAbsorptionService) GetClientByID(id uint) (*models.BudgetAbsorption, error) {
	return s.repo.GetClientByID(id)
}

// GetAdminList gets all budget absorptions for admin with pagination and filters
func (s *BudgetAbsorptionService) GetAdminList(page, limit int, field, year string) ([]*models.BudgetAbsorption, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAdminList(limit, offset, field, year)
}

// GetAdminByID gets budget absorption by ID for admin
func (s *BudgetAbsorptionService) GetAdminByID(id uint) (*models.BudgetAbsorption, error) {
	return s.repo.GetAdminByID(id)
}

// GetChartData gets chart data for budget absorption based on year
func (s *BudgetAbsorptionService) GetChartData(year int) (*models.BudgetAbsorptionChartResponse, error) {
	return s.repo.GetChartData(year)
}

// GetChartDataCustom gets chart data in custom format for budget absorption based on year
func (s *BudgetAbsorptionService) GetChartDataCustom(year int) (*models.BudgetAbsorptionChartCustomResponse, error) {
	return s.repo.GetChartDataCustom(year)
}

// Create creates a new budget absorption
func (s *BudgetAbsorptionService) Create(payload *models.BudgetAbsorptionCreateRequest) (*models.BudgetAbsorption, error) {
	// Parse month_year if provided (format: "10-2025")
	var year, month int32
	if payload.MonthYear != "" {
		parts := strings.Split(payload.MonthYear, "-")
		if len(parts) == 2 {
			if m, err := strconv.ParseInt(parts[0], 10, 32); err == nil {
				month = int32(m)
			}
			if y, err := strconv.ParseInt(parts[1], 10, 32); err == nil {
				year = int32(y)
			}
		}
	} else {
		// Use separate month and year fields if month_year is not provided
		month = payload.Month
		year = payload.Year
	}

	// Calculate absorption percentage automatically
	absorption := calculateAbsorption(payload.Ceiling, payload.Realization)

	// Create new budget absorption
	budgetAbsorption := &models.BudgetAbsorption{
		Field:       payload.Field,
		Year:        year,
		Month:       month,
		Ceiling:     payload.Ceiling,
		Realization: payload.Realization,
		Absorption:  absorption,
		Activities:  payload.Activities,
		CreatedDate: time.Now(),
		CreatedBy:   payload.CreatedBy,
	}

	// Create in repository
	if err := s.repo.Create(budgetAbsorption); err != nil {
		return nil, err
	}

	return budgetAbsorption, nil
}

// Update updates budget absorption
func (s *BudgetAbsorptionService) Update(id uint, payload *models.BudgetAbsorptionUpdateRequest) (*models.BudgetAbsorption, error) {
	// Get existing budget absorption
	existing, err := s.repo.GetAdminByID(id)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if payload.Field != nil {
		existing.Field = *payload.Field
	}

	// Handle month_year if provided (format: "10-2025")
	if payload.MonthYear != nil {
		parts := strings.Split(*payload.MonthYear, "-")
		if len(parts) == 2 {
			if m, err := strconv.ParseInt(parts[0], 10, 32); err == nil {
				existing.Month = int32(m)
			}
			if y, err := strconv.ParseInt(parts[1], 10, 32); err == nil {
				existing.Year = int32(y)
			}
		}
	} else {
		// Use separate month and year fields if month_year is not provided
		if payload.Year != nil {
			existing.Year = *payload.Year
		}
		if payload.Month != nil {
			existing.Month = *payload.Month
		}
	}
	if payload.Ceiling != nil {
		existing.Ceiling = *payload.Ceiling
	}
	if payload.Realization != nil {
		existing.Realization = *payload.Realization
	}
	if payload.Activities != nil {
		existing.Activities = *payload.Activities
	}
	if payload.UpdatedBy != nil {
		existing.UpdatedBy = payload.UpdatedBy
	}

	// Recalculate absorption if ceiling or realization changed
	if payload.Ceiling != nil || payload.Realization != nil {
		existing.Absorption = calculateAbsorption(existing.Ceiling, existing.Realization)
	}

	// Set updated timestamp
	now := time.Now()
	existing.UpdatedDate = &now

	// Update in repository
	if err := s.repo.Update(existing); err != nil {
		return nil, err
	}

	return existing, nil
}

// Delete deletes budget absorption
func (s *BudgetAbsorptionService) Delete(id uint) error {
	return s.repo.Delete(id)
}

// parseMonthYear parses month year string in format "MM-YYYY" and returns month, year
func parseMonthYear(monthYear string) (month, year int, err error) {
	parts := strings.Split(monthYear, "-")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid format, expected MM-YYYY")
	}

	// Parse month
	monthInt, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid month: %v", err)
	}
	if monthInt < 1 || monthInt > 12 {
		return 0, 0, fmt.Errorf("month must be between 1 and 12")
	}

	// Parse year
	yearInt, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid year: %v", err)
	}
	if yearInt < 1900 || yearInt > 2100 {
		return 0, 0, fmt.Errorf("year must be between 1900 and 2100")
	}

	return monthInt, yearInt, nil
}

// calculateAbsorption calculates absorption percentage as string
func calculateAbsorption(ceiling, realization int64) string {
	if ceiling == 0 {
		return "0"
	}
	percentage := float64(realization) / float64(ceiling) * 100
	return fmt.Sprintf("%.2f", percentage)
}
