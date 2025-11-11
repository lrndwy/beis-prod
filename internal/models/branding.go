package models

import (
	"time"

	"gorm.io/gorm"
)

// BrandingSettings represents branding settings model
type BrandingSettings struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	LogoFile1    string         `json:"logo_file1"`
	LogoFile2    string         `json:"logo_file2"`
	HeaderColor  string         `json:"header_color"`
	FooterColor1 string         `json:"footer_color1"`
	FooterColor2 string         `json:"footer_color2"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

// BrandingSettingsRequest represents branding settings update request
type BrandingSettingsRequest struct {
	LogoFile1    string `json:"logo_file1" validate:"omitempty"`
	LogoFile2    string `json:"logo_file2" validate:"omitempty"`
	HeaderColor  string `json:"header_color" validate:"omitempty,hexcolor"`
	FooterColor1 string `json:"footer_color1" validate:"omitempty,hexcolor"`
	FooterColor2 string `json:"footer_color2" validate:"omitempty,hexcolor"`
}

// TableName specifies the table name for BrandingSettings model
func (BrandingSettings) TableName() string {
	return "branding_settings"
}

// PassportAPISettings represents passport API settings model
type PassportAPISettings struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	URL       string         `json:"url" gorm:"not null"`
	IsActive  bool           `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// PassportAPISettingsRequest represents passport API settings update request
type PassportAPISettingsRequest struct {
	ID       uint   `json:"id" validate:"required"`
	URL      string `json:"url" validate:"required,url"`
	IsActive bool   `json:"is_active"`
}

// TableName specifies the table name for PassportAPISettings model
func (PassportAPISettings) TableName() string {
	return "cek_pasport_api"
}
