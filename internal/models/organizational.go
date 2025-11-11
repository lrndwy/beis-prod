package models

import (
	"time"
)

// OrganizationalStructureImage represents single data for organizational structure image settings
type OrganizationalStructureImage struct {
	ID                 uint      `json:"id" gorm:"primaryKey"`
	ImageStructureFile string    `json:"image_structure_file" gorm:"not null"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (OrganizationalStructureImage) TableName() string { return "organizational_structure_image" }

// OrganizationalStructureImageResponse for client/admin GET endpoints
type OrganizationalStructureImageResponse struct {
	ImageStructureFile string    `json:"image_structure_file"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// OrganizationalStructureImageUpdateRequest for admin POST endpoint (form-data)
type OrganizationalStructureImageUpdateRequest struct {
	ImageStructureFile string `form:"image_structure_file" validate:"required"`
}

// OrganizationalStructure represents organizational_structure table
type OrganizationalStructure struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	Title          string    `json:"title" gorm:"not null"`
	Name           string    `json:"name" gorm:"not null"`
	Division       string    `json:"division" gorm:"type:varchar(100);not null"`
	Position       string    `json:"position" gorm:"not null"`
	NIP            string    `json:"nip" gorm:"column:nip;not null"`
	ImageURL       string    `json:"image_url" gorm:"column:image_url;not null"`
	Description    *string   `json:"description" gorm:"column:description;type:text"`
	IsActive       bool      `json:"is_active" gorm:"column:is_active;not null;default:true"`
	IsHeadDivision bool      `json:"is_head_division" gorm:"column:is_head_division;not null;default:false"`
	CreatedAt      time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt      time.Time `json:"updated_at" gorm:"column:updated_at"`
}

func (OrganizationalStructure) TableName() string { return "organizational_structure" }

// OrganizationalStructureUpdateRequest for form-data update (admin)
type OrganizationalStructureUpdateRequest struct {
	Title          string `form:"title" validate:"omitempty"`
	Name           string `form:"name" validate:"omitempty"`
	Division       string `form:"division" validate:"omitempty"`
	Position       string `form:"position" validate:"omitempty"`
	NIP            string `form:"nip" validate:"omitempty"`
	ImageURL       string `form:"image_url" validate:"omitempty"`
	Description    string `form:"description" validate:"omitempty"`
	IsActive       *bool  `form:"is_active"`
	IsHeadDivision *bool  `form:"is_head_division"`
}
