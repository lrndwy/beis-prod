package models

import (
	"time"

	"gorm.io/gorm"
)

// PressRelease represents press release model (mapped to press_conferences table)
type PressRelease struct {
	ID             uint       `json:"id" gorm:"primaryKey"`
	NewsCategoryID uint       `json:"news_category_id" gorm:"not null"` // existing field
	Title          string     `json:"title" gorm:"not null"`            // existing field
	Slug           string     `json:"slug" gorm:"not null"`             // existing field
	Content        string     `json:"content" gorm:"type:text"`         // existing field (nullable)
	FileName       string     `json:"file_name,omitempty"`              // existing field
	FileURL        string     `json:"file_url,omitempty"`               // existing field (untuk PDF)
	FilePath       string     `json:"file_path,omitempty"`              // existing field
	IsPublish      bool       `json:"is_publish" gorm:"not null"`       // existing field
	PublishDate    *time.Time `json:"publish_date,omitempty"`           // existing field
	CreatedDate    time.Time  `json:"created_date" gorm:"not null"`     // existing field
	CreatedBy      uint       `json:"created_by" gorm:"not null"`       // existing field
	UpdatedDate    *time.Time `json:"updated_date,omitempty"`           // existing field
	UpdatedBy      *uint      `json:"updated_by,omitempty"`             // existing field
	// New columns added via migration
	ImageURL  string         `json:"image_url,omitempty"` // new field
	UpdatedAt time.Time      `json:"updated_at"`          // new field
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`      // new field

	// Relations (tidak disimpan di database, hanya untuk join)
	NewsCategory *NewsCategory `json:"news_category,omitempty" gorm:"foreignKey:NewsCategoryID"`
}

// PressReleaseRequest represents press release creation request (for form-data)
type PressReleaseRequest struct {
	Title       string    `form:"title" validate:"required,min=1,max=255"`
	Category    uint      `form:"category" validate:"required"` // maps to news_category_id
	Content     string    `form:"content" validate:"required,min=1"`
	ImageURL    string    `form:"image_url" validate:"omitempty,url"`                                       // optional image URL
	PDFURL      string    `form:"pdf_url" validate:"omitempty,url"`                                         // optional PDF URL, maps to file_url
	ReleaseDate time.Time `form:"release_date" validate:"required" time_format:"2006-01-02T15:04:05Z07:00"` // maps to publish_date
	IsActive    bool      `form:"is_active"`                                                                // maps to is_publish
}

// PressReleaseUpdateRequest represents press release update request (for form-data)
type PressReleaseUpdateRequest struct {
	Title       string     `form:"title" validate:"omitempty,min=1,max=255"`
	Category    *uint      `form:"category" validate:"omitempty"` // maps to news_category_id
	Content     string     `form:"content" validate:"omitempty,min=1"`
	ImageURL    string     `form:"image_url" validate:"omitempty,url"`                                        // optional image URL
	PDFURL      string     `form:"pdf_url" validate:"omitempty,url"`                                          // optional PDF URL, maps to file_url
	ReleaseDate *time.Time `form:"release_date" validate:"omitempty" time_format:"2006-01-02T15:04:05Z07:00"` // maps to publish_date
	IsActive    *bool      `form:"is_active"`                                                                 // maps to is_publish
}

// PressReleaseResponse represents press release response for client
type PressReleaseResponse struct {
	ID             uint      `json:"id"`
	Title          string    `json:"title"`
	NewsCategoryID uint      `json:"news_category_id"`
	CategoryName   string    `json:"category_name,omitempty"` // dari relasi news_categories
	Content        string    `json:"content"`
	ImageURL       string    `json:"image_url,omitempty"`
	FileName       string    `json:"file_name,omitempty"` // menggunakan existing field
	FileURL        string    `json:"file_url,omitempty"`  // menggunakan existing field
	FilePath       string    `json:"file_path,omitempty"` // menggunakan existing field
	ImageData      string    `json:"image_data,omitempty"`
	PDFData        string    `json:"pdf_data,omitempty"`
	PublishDate    time.Time `json:"publish_date"` // menggunakan existing field
	IsPublish      bool      `json:"is_publish"`   // menggunakan existing field
}

// PressReleaseAPIResponse represents press release response for public API endpoint
type PressReleaseAPIResponse struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Category    string    `json:"category"`
	Content     string    `json:"content"`
	ImageURL    string    `json:"image_url"`
	PDFURL      string    `json:"pdf_url"`
	ReleaseDate time.Time `json:"release_date"`
}

// PressReleaseAdminResponse represents press release response for admin
type PressReleaseAdminResponse struct {
	ID             uint      `json:"id"`
	Title          string    `json:"title"`
	NewsCategoryID uint      `json:"news_category_id"`
	CategoryName   string    `json:"category_name,omitempty"` // dari relasi news_categories
	Content        string    `json:"content,omitempty"`
	ImageURL       string    `json:"image_url,omitempty"`
	FileName       string    `json:"file_name,omitempty"` // menggunakan existing field
	FileURL        string    `json:"file_url,omitempty"`  // menggunakan existing field
	FilePath       string    `json:"file_path,omitempty"` // menggunakan existing field
	ImageData      string    `json:"image_data,omitempty"`
	PDFData        string    `json:"pdf_data,omitempty"`
	PublishDate    time.Time `json:"publish_date"` // menggunakan existing field
	IsPublish      bool      `json:"is_publish"`   // menggunakan existing field
	CreatedBy      uint      `json:"created_by"`
	UpdatedBy      *uint     `json:"updated_by,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// PressReleaseListResponse represents press release list response for admin
type PressReleaseListResponse struct {
	ID             uint      `json:"id"`
	Title          string    `json:"title"`
	NewsCategoryID uint      `json:"news_category_id"`
	CategoryName   string    `json:"category_name,omitempty"` // dari relasi news_categories
	IsPublish      bool      `json:"is_publish"`              // menggunakan existing field
	PublishDate    time.Time `json:"publish_date"`            // menggunakan existing field
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// TableName specifies the table name for PressRelease model
func (PressRelease) TableName() string {
	return "press_conferences"
}
