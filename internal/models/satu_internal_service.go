package models

import (
	"time"
)

// SatuInternalService represents satu_internal_service model
type SatuInternalService struct {
	ID             uint       `json:"id" gorm:"primaryKey"`
	Title          string     `json:"title" gorm:"not null"`
	Category       string     `json:"category" gorm:"not null;check:category IN ('kepegawaian', 'umum', 'keuangan')"`
	Image          string     `json:"image,omitempty"`
	Description    string     `json:"description" gorm:"type:text"`
	PublishedDate  *time.Time `json:"published_date,omitempty"`
	ServiceType    string     `json:"service_type" gorm:"type:varchar(10);check:service_type IN ('pdf', 'url')"`
	URL            string     `json:"url,omitempty"`
	PdfFilePath    string     `json:"pdf_file_path,omitempty"`
	ShowInHomePage bool       `json:"show_in_home_page" gorm:"default:false"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// SatuInternalServiceRequest represents satu_internal_service creation request
type SatuInternalServiceRequest struct {
	Title          string     `json:"title" validate:"required,min=1,max=500"`
	Category       string     `json:"category" validate:"required,oneof=kepegawaian umum keuangan"`
	Image          string     `json:"image" validate:"omitempty"`
	Description    string     `json:"description" validate:"omitempty"`
	PublishedDate  *time.Time `json:"published_date" validate:"omitempty"`
	ServiceType    string     `json:"service_type" validate:"required,oneof=pdf url"`
	URL            string     `json:"url" validate:"omitempty,flexible_url"`
	PdfFilePath    string     `json:"pdf_file_path" validate:"omitempty"`
	ShowInHomePage *bool      `json:"show_in_home_page" validate:"omitempty"`
}

// SatuInternalServiceFormRequest represents satu_internal_service creation request (for form-data)
type SatuInternalServiceFormRequest struct {
	Title          string `form:"title" validate:"required,min=1,max=500"`
	Category       string `form:"category" validate:"required,oneof=kepegawaian umum keuangan"`
	Image          string `form:"image" validate:"omitempty"`
	Description    string `form:"description" validate:"omitempty"`
	PublishedDate  string `form:"published_date" validate:"omitempty"`
	ServiceType    string `form:"service_type" validate:"required,oneof=pdf url"`
	URL            string `form:"url" validate:"omitempty,flexible_url"`
	PdfFilePath    string `form:"pdf_file_path" validate:"omitempty"`
	ShowInHomePage *bool  `form:"show_in_home_page" validate:"omitempty"`
}

// SatuInternalServiceUpdateRequest represents satu_internal_service update request
type SatuInternalServiceUpdateRequest struct {
	Title          string     `json:"title" validate:"omitempty,min=1,max=500"`
	Category       string     `json:"category" validate:"omitempty,oneof=kepegawaian umum keuangan"`
	Image          string     `json:"image" validate:"omitempty"`
	Description    string     `json:"description" validate:"omitempty"`
	PublishedDate  *time.Time `json:"published_date" validate:"omitempty"`
	ServiceType    string     `json:"service_type" validate:"omitempty,oneof=pdf url"`
	URL            string     `json:"url" validate:"omitempty,flexible_url"`
	PdfFilePath    string     `json:"pdf_file_path" validate:"omitempty"`
	ShowInHomePage *bool      `json:"show_in_home_page" validate:"omitempty"`
}

// SatuInternalServiceFormUpdateRequest represents satu_internal service update request (for form-data)
type SatuInternalServiceFormUpdateRequest struct {
	Title          string `form:"title" validate:"omitempty,min=1,max=500"`
	Category       string `form:"category" validate:"omitempty,oneof=kepegawaian umum keuangan"`
	Image          string `form:"image" validate:"omitempty"`
	Description    string `form:"description" validate:"omitempty"`
	PublishedDate  string `form:"published_date" validate:"omitempty"`
	ServiceType    string `form:"service_type" validate:"omitempty,oneof=pdf url"`
	URL            string `form:"url" validate:"omitempty,flexible_url"`
	PdfFilePath    string `form:"pdf_file_path" validate:"omitempty"`
	ShowInHomePage *bool  `form:"show_in_home_page" validate:"omitempty"`
}

// SatuInternalServiceResponse represents satu_internal_service response for client
type SatuInternalServiceResponse struct {
	ID             uint       `json:"id"`
	Title          string     `json:"title"`
	Category       string     `json:"category"`
	Image          string     `json:"image,omitempty"`
	Description    string     `json:"description"`
	PublishedDate  *time.Time `json:"published_date,omitempty"`
	ServiceType    string     `json:"service_type"`
	URL            string     `json:"url,omitempty"`
	PdfFilePath    string     `json:"pdf_file_path,omitempty"`
	ShowInHomePage bool       `json:"show_in_home_page"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// SatuInternalServiceAdminResponse represents satu_internal_service response for admin
type SatuInternalServiceAdminResponse struct {
	ID             uint       `json:"id"`
	Title          string     `json:"title"`
	Category       string     `json:"category"`
	Image          string     `json:"image,omitempty"`
	Description    string     `json:"description"`
	PublishedDate  *time.Time `json:"published_date,omitempty"`
	ServiceType    string     `json:"service_type"`
	URL            string     `json:"url,omitempty"`
	PdfFilePath    string     `json:"pdf_file_path,omitempty"`
	ShowInHomePage bool       `json:"show_in_home_page"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// TableName specifies the table name for SatuInternalService model
func (SatuInternalService) TableName() string {
	return "satu_internal_service"
}
