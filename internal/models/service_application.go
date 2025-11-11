package models

import (
	"time"

	"gorm.io/gorm"
)

// ServiceApplication represents service application model
type ServiceApplication struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Title       string         `json:"title" gorm:"not null"`
	Description string         `json:"description" gorm:"type:text"`
	Type        string         `json:"type" gorm:"not null;check:type IN ('single', 'multiple')"`
	ServiceIcon string         `json:"service_icon,omitempty"`
	IsActive    bool           `json:"is_active" gorm:"default:true"`
	PublishAt   *time.Time     `json:"publish_at,omitempty"`
	CreatedBy   uint           `json:"created_by"`
	UpdatedBy   *uint          `json:"updated_by,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Images []ServiceApplicationImage `json:"images,omitempty" gorm:"foreignKey:ServiceApplicationID"`
	Links  []ServiceApplicationLink  `json:"links,omitempty" gorm:"foreignKey:ServiceApplicationID"`
}

// ServiceApplicationImage represents service application images model
type ServiceApplicationImage struct {
	ID                   uint      `json:"id" gorm:"primaryKey"`
	ServiceApplicationID uint      `json:"service_application_id" gorm:"not null"`
	ImageURL             string    `json:"image_url" gorm:"not null"`
	Position             int       `json:"position" gorm:"default:0"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`

	// Relations
	ServiceApplication ServiceApplication `json:"-" gorm:"foreignKey:ServiceApplicationID"`
}

// ServiceApplicationLink represents service application links model
type ServiceApplicationLink struct {
	ID                   uint      `json:"id" gorm:"primaryKey"`
	ServiceApplicationID uint      `json:"service_application_id" gorm:"not null"`
	URL                  string    `json:"url" gorm:"not null"`
	Position             int       `json:"position" gorm:"default:0"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`

	// Relations
	ServiceApplication ServiceApplication `json:"-" gorm:"foreignKey:ServiceApplicationID"`
}

// ServiceApplicationRequest represents service application creation/update request
type ServiceApplicationRequest struct {
	Title       string     `json:"title" validate:"required,min=1,max=255"`
	Description string     `json:"description" validate:"omitempty"`
	Type        string     `json:"type" validate:"required,oneof=single multiple"`
	ServiceIcon string     `json:"service_icon" validate:"omitempty"`
	PublishAt   *time.Time `json:"publish_at" validate:"omitempty"`
	IsActive    *bool      `json:"is_active" validate:"omitempty"`
	Images      []string   `json:"images" validate:"omitempty"`
	Links       []string   `json:"links" validate:"omitempty"`
}

// ServiceApplicationUpdateRequest represents service application update request
type ServiceApplicationUpdateRequest struct {
	Title       string     `json:"title" validate:"omitempty,min=1,max=255"`
	Description string     `json:"description" validate:"omitempty"`
	Type        string     `json:"type" validate:"omitempty,oneof=single multiple"`
	ServiceIcon string     `json:"service_icon" validate:"omitempty"`
	PublishAt   *time.Time `json:"publish_at" validate:"omitempty"`
	IsActive    *bool      `json:"is_active" validate:"omitempty"`
	Images      []string   `json:"images" validate:"omitempty"`
	Links       []string   `json:"links" validate:"omitempty"`
}

// ServiceApplicationResponse represents service application response for client
type ServiceApplicationResponse struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Type        string     `json:"type"`
	ServiceIcon string     `json:"service_icon,omitempty"`
	Images      []string   `json:"images"`
	Links       []string   `json:"links"`
	PublishAt   *time.Time `json:"publish_at,omitempty"`
}

// ServiceApplicationAdminResponse represents service application response for admin
type ServiceApplicationAdminResponse struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Type        string     `json:"type"`
	ServiceIcon string     `json:"service_icon,omitempty"`
	IsActive    bool       `json:"is_active"`
	PublishAt   *time.Time `json:"publish_at,omitempty"`
	CreatedBy   uint       `json:"created_by"`
	UpdatedBy   *uint      `json:"updated_by,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Images      []string   `json:"images"`
	Links       []string   `json:"links"`
}

// ServiceApplicationAdminListResponse represents service application list response for admin
type ServiceApplicationAdminListResponse struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Type        string     `json:"type"`
	ServiceIcon string     `json:"service_icon,omitempty"`
	IsActive    bool       `json:"is_active"`
	PublishAt   *time.Time `json:"publish_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ServiceApplicationAdminDetailResponse represents service application detail response for admin
type ServiceApplicationAdminDetailResponse struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Type        string     `json:"type"`
	ServiceIcon string     `json:"service_icon,omitempty"`
	PublishAt   *time.Time `json:"publish_at,omitempty"`
	IsActive    bool       `json:"is_active"`
	Images      []string   `json:"images"`
	Links       []string   `json:"links"`
	CreatedBy   uint       `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedBy   *uint      `json:"updated_by,omitempty"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName specifies the table name for ServiceApplication model
func (ServiceApplication) TableName() string {
	return "service_applications"
}

// TableName specifies the table name for ServiceApplicationImage model
func (ServiceApplicationImage) TableName() string {
	return "service_application_images"
}

// TableName specifies the table name for ServiceApplicationLink model
func (ServiceApplicationLink) TableName() string {
	return "service_application_links"
}
