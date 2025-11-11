package models

import (
	"time"
)

// Magazine represents magazine model
type Magazine struct {
	ID          uint       `json:"id" gorm:"primaryKey"`
	Title       string     `json:"title" gorm:"not null"`
	Slug        string     `json:"slug" gorm:"not null;uniqueIndex"`
	Year        int        `json:"year" gorm:"not null"`
	Edition     string     `json:"edition" gorm:"not null"`
	CoverName   string     `json:"cover_name"`
	CoverPath   string     `json:"cover_path"`
	CoverURL    string     `json:"cover_url"`
	ContentName string     `json:"content_name"`
	ContentPath string     `json:"content_path"`
	ContentURL  string     `json:"content_url"`
	CreatedDate time.Time  `json:"created_date" gorm:"not null"`
	CreatedBy   uint       `json:"created_by" gorm:"not null"`
	UpdatedDate *time.Time `json:"updated_date"`
	UpdatedBy   *uint      `json:"updated_by"`
}

// MagazineResponse represents magazine response for client
type MagazineResponse struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Slug        string    `json:"slug"`
	Year        int       `json:"year"`
	Edition     string    `json:"edition"`
	CoverURL    string    `json:"cover_url"`
	ContentURL  string    `json:"content_url"`
	CreatedDate time.Time `json:"created_date"`
}

// MagazineDetailResponse represents magazine detail response for client
type MagazineDetailResponse struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Year        int        `json:"year"`
	Edition     string     `json:"edition"`
	CoverName   string     `json:"cover_name"`
	CoverPath   string     `json:"cover_path"`
	CoverURL    string     `json:"cover_url"`
	ContentName string     `json:"content_name"`
	ContentPath string     `json:"content_path"`
	ContentURL  string     `json:"content_url"`
	CreatedDate time.Time  `json:"created_date"`
	CreatedBy   uint       `json:"created_by"`
	UpdatedDate *time.Time `json:"updated_date"`
	UpdatedBy   *uint      `json:"updated_by"`
}

// TableName specifies the table name for Magazine model
func (Magazine) TableName() string { return "magazines" }
