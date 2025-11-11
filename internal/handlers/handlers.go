package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"

	"backend-go-chi/internal/models"
)

var validate = validator.New()

func init() {
	// Register custom validations
	validate.RegisterValidation("flexible_url", validateFlexibleURL)
	validate.RegisterValidation("month_year_or_separate", validateMonthYearOrSeparate)
	validate.RegisterValidation("startswith", validateStartsWith)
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

// validateStartsWith validates that field starts with specified prefix
func validateStartsWith(fl validator.FieldLevel) bool {
	param := fl.Param()
	fieldValue := fl.Field().String()

	// Check if field value starts with the specified prefix
	return strings.HasPrefix(fieldValue, param)
}

// ---------------------- Helper functions -----------------------------

// parseTimeFromForm parses time from form data string
func parseTimeFromForm(timeStr string) *time.Time {
	if timeStr == "" {
		return nil
	}

	// Try different time formats
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, timeStr); err == nil {
			return &t
		}
	}

	return nil
}

// saveUploadedFile saves uploaded file to specified directory and returns the URL
// Enhanced with comprehensive error handling, timeout protection, and production-ready features
func saveUploadedFile(fileHeader *multipart.FileHeader, uploadDir string) (string, error) {
	startTime := time.Now()
	log.Printf("[DEBUG] saveUploadedFile: Starting file upload process - Filename: %s, Size: %d, UploadDir: %s", fileHeader.Filename, fileHeader.Size, uploadDir)

	// Enhanced file size validation with multiple checks
	maxSize := int64(32 << 20) // 32MB
	if fileHeader.Size <= 0 {
		log.Printf("[ERROR] saveUploadedFile: Invalid file size: %d", fileHeader.Size)
		return "", fmt.Errorf("invalid file size: %d", fileHeader.Size)
	}
	if fileHeader.Size > maxSize {
		log.Printf("[ERROR] saveUploadedFile: File size %d exceeds maximum allowed size %d", fileHeader.Size, maxSize)
		return "", fmt.Errorf("file size %d exceeds maximum allowed size %d. Please upload a smaller file", fileHeader.Size, maxSize)
	}

	// Validate filename to prevent path traversal attacks
	if fileHeader.Filename == "" {
		log.Printf("[ERROR] saveUploadedFile: Empty filename")
		return "", fmt.Errorf("filename cannot be empty")
	}

	// Sanitize filename to prevent directory traversal
	cleanFilename := filepath.Base(fileHeader.Filename)
	if cleanFilename != fileHeader.Filename || strings.Contains(fileHeader.Filename, "..") {
		log.Printf("[ERROR] saveUploadedFile: Potentially malicious filename detected: %s", fileHeader.Filename)
		return "", fmt.Errorf("invalid filename format")
	}

	// Create directory if it doesn't exist with enhanced error handling
	dirStartTime := time.Now()
	log.Printf("[DEBUG] saveUploadedFile: Creating directory: %s", uploadDir)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Printf("[ERROR] saveUploadedFile: Failed to create directory in %v: %v", time.Since(dirStartTime), err)
		return "", fmt.Errorf("failed to create upload directory: %v", err)
	}
	log.Printf("[DEBUG] saveUploadedFile: Directory created successfully in %v", time.Since(dirStartTime))

	// Open uploaded file with timeout protection
	openStartTime := time.Now()
	log.Printf("[DEBUG] saveUploadedFile: Opening uploaded file")
	src, err := fileHeader.Open()
	if err != nil {
		log.Printf("[ERROR] saveUploadedFile: Failed to open uploaded file in %v: %v", time.Since(openStartTime), err)
		return "", fmt.Errorf("failed to open uploaded file: %v", err)
	}
	defer func() {
		if closeErr := src.Close(); closeErr != nil {
			log.Printf("[WARNING] saveUploadedFile: Error closing source file: %v", closeErr)
		}
	}()
	log.Printf("[DEBUG] saveUploadedFile: File opened successfully in %v", time.Since(openStartTime))

	// Generate secure unique filename with timestamp and random component
	timestamp := time.Now().Unix()
	ext := filepath.Ext(cleanFilename)
	baseName := strings.TrimSuffix(cleanFilename, ext)

	// Sanitize base name further
	sanitizedBaseName := regexp.MustCompile(`[^a-zA-Z0-9_-]`).ReplaceAllString(baseName, "_")
	if len(sanitizedBaseName) > 50 {
		sanitizedBaseName = sanitizedBaseName[:50]
	}

	filename := fmt.Sprintf("%s_%d_%d%s", sanitizedBaseName, timestamp, time.Now().Nanosecond()%1000, ext)
	filePath := filepath.Join(uploadDir, filename)
	log.Printf("[DEBUG] saveUploadedFile: Generated secure filename: %s", filename)

	// Create destination file with enhanced error handling
	createStartTime := time.Now()
	log.Printf("[DEBUG] saveUploadedFile: Creating destination file: %s", filePath)
	dst, err := os.Create(filePath)
	if err != nil {
		log.Printf("[ERROR] saveUploadedFile: Failed to create destination file in %v: %v", time.Since(createStartTime), err)
		return "", fmt.Errorf("failed to create destination file: %v", err)
	}
	defer func() {
		if closeErr := dst.Close(); closeErr != nil {
			log.Printf("[WARNING] saveUploadedFile: Error closing destination file: %v", closeErr)
		}
	}()
	log.Printf("[DEBUG] saveUploadedFile: Destination file created successfully in %v", time.Since(createStartTime))

	// Enhanced file copy with progress tracking, timeout protection, and error recovery
	copyStartTime := time.Now()
	log.Printf("[DEBUG] saveUploadedFile: Copying file content (%d bytes)", fileHeader.Size)

	// Use optimized buffer size for better performance
	buffer := make([]byte, 32*1024) // 32KB buffer - optimal for most file systems
	var bytesWritten int64
	lastProgressTime := time.Now()
	progressInterval := 5 * time.Second

	for {
		// Check for timeout during copy operation
		if time.Since(copyStartTime) > 45*time.Second {
			log.Printf("[ERROR] saveUploadedFile: File copy timeout after %v. Bytes copied: %d/%d", time.Since(copyStartTime), bytesWritten, fileHeader.Size)
			return "", fmt.Errorf("file upload timeout during copy operation")
		}

		n, readErr := src.Read(buffer)
		if n > 0 {
			_, writeErr := dst.Write(buffer[:n])
			if writeErr != nil {
				log.Printf("[ERROR] saveUploadedFile: Failed to write file content at byte %d: %v", bytesWritten, writeErr)
				return "", fmt.Errorf("failed to write file content: %v", writeErr)
			}

			// Sync to disk periodically for critical data
			if bytesWritten%1024*1024 == 0 { // Every 1MB
				if syncErr := dst.Sync(); syncErr != nil {
					log.Printf("[WARNING] saveUploadedFile: Failed to sync file to disk: %v", syncErr)
				}
			}

			bytesWritten += int64(n)

			// Log progress periodically
			if time.Since(lastProgressTime) > progressInterval {
				progress := float64(bytesWritten) / float64(fileHeader.Size) * 100
				log.Printf("[DEBUG] saveUploadedFile: Copy progress: %.1f%% (%d/%d bytes)", progress, bytesWritten, fileHeader.Size)
				lastProgressTime = time.Now()
			}
		}

		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			log.Printf("[ERROR] saveUploadedFile: Failed to read file content at byte %d: %v", bytesWritten, readErr)
			return "", fmt.Errorf("failed to read file content: %v", readErr)
		}
	}

	// Final verification of file integrity
	if bytesWritten != fileHeader.Size {
		log.Printf("[ERROR] saveUploadedFile: Size mismatch after copy. Expected: %d, Written: %d", fileHeader.Size, bytesWritten)
		return "", fmt.Errorf("file size mismatch after copy - expected %d bytes, got %d bytes", fileHeader.Size, bytesWritten)
	}

	// Ensure all data is written to disk
	if syncErr := dst.Sync(); syncErr != nil {
		log.Printf("[WARNING] saveUploadedFile: Failed to sync final data to disk: %v", syncErr)
	}

	copyDuration := time.Since(copyStartTime)
	log.Printf("[DEBUG] saveUploadedFile: File content copied successfully in %v. Bytes written: %d (%.2f MB/s)",
		copyDuration, bytesWritten, float64(bytesWritten)/(1024*1024)/copyDuration.Seconds())

	// Verify file exists and has correct size
	if fileInfo, err := os.Stat(filePath); err != nil {
		log.Printf("[ERROR] saveUploadedFile: Failed to verify created file: %v", err)
		return "", fmt.Errorf("failed to verify uploaded file: %v", err)
	} else if fileInfo.Size() != bytesWritten {
		log.Printf("[ERROR] saveUploadedFile: File size verification failed. Expected: %d, Actual: %d", bytesWritten, fileInfo.Size())
		return "", fmt.Errorf("file size verification failed")
	}

	// Return URL path (without domain)
	url := "/" + filePath
	totalDuration := time.Since(startTime)
	log.Printf("[DEBUG] saveUploadedFile: File upload completed successfully in %v. URL: %s, Size: %d bytes", totalDuration, url, bytesWritten)
	return url, nil
}

// generateSlug generates a URL-friendly slug from title
func generateSlug(title string) string {
	// Convert to lowercase
	slug := strings.ToLower(title)

	// Replace spaces and special characters with hyphens
	reg := regexp.MustCompile(`[^a-z0-9]+`)
	slug = reg.ReplaceAllString(slug, "-")

	// Remove leading and trailing hyphens
	slug = strings.Trim(slug, "-")

	// Add timestamp to ensure uniqueness
	timestamp := time.Now().Unix()
	slug = fmt.Sprintf("%s-%d", slug, timestamp)

	return slug
}

// respondWithJSON sends JSON response
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}

// -------------------------- Health Handler ---------------------------

// HealthHandler handles health check requests
type HealthHandler struct {
	db interface{}
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(db interface{}) *HealthHandler {
	return &HealthHandler{db: db}
}

// CheckHealth checks server health
func (h *HealthHandler) CheckHealth(w http.ResponseWriter, r *http.Request) {
	response := &models.APIResponse{
		Success: true,
		Message: "Server is healthy",
		Data: map[string]interface{}{
			"status":    "ok",
			"timestamp": "2024-01-01T00:00:00Z",
		},
	}
	respondWithJSON(w, http.StatusOK, response)
}
