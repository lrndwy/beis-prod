package utils

import (
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
)

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors represents multiple validation errors
type ValidationErrors []ValidationError

// Error implements error interface
func (ve ValidationErrors) Error() string {
	var messages []string
	for _, err := range ve {
		messages = append(messages, fmt.Sprintf("%s: %s", err.Field, err.Message))
	}
	return strings.Join(messages, ", ")
}

// ValidateStruct validates a struct and returns formatted errors
func ValidateStruct(s interface{}) error {
	validate := validator.New()

	// Register custom validations
	validate.RegisterValidation("strong_password", validateStrongPassword)
	validate.RegisterValidation("username", validateUsername)
	validate.RegisterValidation("flexible_url", validateFlexibleURL)
	validate.RegisterValidation("month_year_or_separate", validateMonthYearOrSeparate)

	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	var validationErrors ValidationErrors

	for _, err := range err.(validator.ValidationErrors) {
		validationError := ValidationError{
			Field:   err.Field(),
			Message: getValidationMessage(err),
		}
		validationErrors = append(validationErrors, validationError)
	}

	return validationErrors
}

// getValidationMessage returns custom validation messages
func getValidationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", fe.Field())
	case "email":
		return "Invalid email format"
	case "min":
		return fmt.Sprintf("%s must be at least %s characters long", fe.Field(), fe.Param())
	case "max":
		return fmt.Sprintf("%s must not exceed %s characters", fe.Field(), fe.Param())
	case "strong_password":
		return "Password must contain at least one uppercase letter, one lowercase letter, one number, and one special character"
	case "username":
		return "Username can only contain letters, numbers, and underscores"
	case "flexible_url":
		return "Invalid URL format"
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", fe.Field(), fe.Param())
	case "month_year_or_separate":
		return "Either month_year (format: MM-YYYY) or both month and year fields must be provided"
	case "startswith":
		return fmt.Sprintf("%s must start with: %s", fe.Field(), fe.Param())
	default:
		return fmt.Sprintf("%s is invalid", fe.Field())
	}
}

// Custom validation functions

// validateStrongPassword validates password strength
func validateStrongPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()

	if len(password) < 8 {
		return false
	}

	// Check for at least one uppercase letter
	hasUpper, _ := regexp.MatchString(`[A-Z]`, password)
	if !hasUpper {
		return false
	}

	// Check for at least one lowercase letter
	hasLower, _ := regexp.MatchString(`[a-z]`, password)
	if !hasLower {
		return false
	}

	// Check for at least one digit
	hasDigit, _ := regexp.MatchString(`\d`, password)
	if !hasDigit {
		return false
	}

	// Check for at least one special character
	hasSpecial, _ := regexp.MatchString(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?~]`, password)
	return hasSpecial
}

// validateUsername validates username format
func validateUsername(fl validator.FieldLevel) bool {
	username := fl.Field().String()

	// Username should only contain letters, numbers, and underscores
	match, _ := regexp.MatchString(`^[a-zA-Z0-9_]+$`, username)
	return match
}

// validateFlexibleURL validates URL format with flexible protocol handling
func validateFlexibleURL(fl validator.FieldLevel) bool {
	urlStr := fl.Field().String()

	// If empty, it's valid (since we're using omitempty)
	if urlStr == "" {
		return true
	}

	// Check if URL has protocol prefix
	hasProtocol := strings.HasPrefix(urlStr, "http://") || strings.HasPrefix(urlStr, "https://")

	// If no protocol, add https:// for validation
	testURL := urlStr
	if !hasProtocol {
		testURL = "https://" + urlStr
	}

	// Parse and validate the URL
	parsedURL, err := url.Parse(testURL)
	if err != nil {
		return false
	}

	// Check if host is valid
	if parsedURL.Host == "" {
		return false
	}

	// Basic URL validation - check if it has a valid domain structure
	host := parsedURL.Host
	if strings.Contains(host, ":") {
		// Remove port if present
		host = strings.Split(host, ":")[0]
	}

	// Simple domain validation - should have at least one dot and valid characters
	if !strings.Contains(host, ".") {
		return false
	}

	// Check for valid domain characters
	domainRegex := regexp.MustCompile(`^[a-zA-Z0-9.-]+$`)
	if !domainRegex.MatchString(host) {
		return false
	}

	return true
}

// validateMonthYearOrSeparate validates that either month_year is provided or both month and year are provided
func validateMonthYearOrSeparate(fl validator.FieldLevel) bool {
	// Get the struct being validated
	structValue := fl.Top()
	if structValue.Kind() != reflect.Struct {
		return false
	}

	// Get the field values
	monthYearField := structValue.FieldByName("MonthYear")
	monthField := structValue.FieldByName("Month")
	yearField := structValue.FieldByName("Year")

	// Check if month_year is provided
	if monthYearField.IsValid() && monthYearField.String() != "" {
		return true
	}

	// Check if both month and year are provided
	if monthField.IsValid() && yearField.IsValid() {
		month := monthField.Int()
		year := yearField.Int()
		return month > 0 && year > 0
	}

	return false
}

// NormalizeURL normalizes URL by adding https:// protocol if missing
func NormalizeURL(urlStr string) string {
	if urlStr == "" {
		return urlStr
	}

	// Check if URL already has protocol
	if strings.HasPrefix(urlStr, "http://") || strings.HasPrefix(urlStr, "https://") {
		return urlStr
	}

	// Add https:// protocol
	return "https://" + urlStr
}

// SanitizeInput removes potentially harmful characters from input
func SanitizeInput(input string) string {
	// Remove null bytes
	input = strings.ReplaceAll(input, "\x00", "")

	// Trim whitespace
	input = strings.TrimSpace(input)

	return input
}

// IsValidEmail validates email format
func IsValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// IsValidUUID validates UUID format
func IsValidUUID(uuid string) bool {
	uuidRegex := regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	return uuidRegex.MatchString(uuid)
}

// ValidatePasswordStrength checks password strength without validator
func ValidatePasswordStrength(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}

	if len(password) > 128 {
		return errors.New("password must not exceed 128 characters")
	}

	hasUpper, _ := regexp.MatchString(`[A-Z]`, password)
	if !hasUpper {
		return errors.New("password must contain at least one uppercase letter")
	}

	hasLower, _ := regexp.MatchString(`[a-z]`, password)
	if !hasLower {
		return errors.New("password must contain at least one lowercase letter")
	}

	hasDigit, _ := regexp.MatchString(`\d`, password)
	if !hasDigit {
		return errors.New("password must contain at least one number")
	}

	hasSpecial, _ := regexp.MatchString(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?~]`, password)
	if !hasSpecial {
		return errors.New("password must contain at least one special character")
	}

	return nil
}

// GeneratePaginationURLs generates prev and next URLs for pagination
func GeneratePaginationURLs(baseURL string, currentPage, limit int, totalRecords int64) (string, string) {
	// Parse the base URL to get query parameters
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", ""
	}

	query := u.Query()

	// Calculate total pages
	totalPages := int((totalRecords + int64(limit) - 1) / int64(limit))

	var prevURL, nextURL string

	// Generate previous URL
	if currentPage > 1 {
		query.Set("page", strconv.Itoa(currentPage-1))
		query.Set("limit", strconv.Itoa(limit))
		u.RawQuery = query.Encode()
		prevURL = u.String()
	}

	// Generate next URL
	if currentPage < totalPages {
		query.Set("page", strconv.Itoa(currentPage+1))
		query.Set("limit", strconv.Itoa(limit))
		u.RawQuery = query.Encode()
		nextURL = u.String()
	}

	return prevURL, nextURL
}
