package models

import (
	"time"
)

// ImmigrationRegulation represents immigration regulations model
type ImmigrationRegulation struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title" gorm:"not null"`
	Category    string    `json:"category" gorm:"not null;check:category IN ('Peraturan Presiden', 'Peraturan Pemerintah', 'Peraturan Menteri', 'Peraturan SE Dirjenim')"`
	PublishDate time.Time `json:"publish_date" gorm:"type:date;not null"`
	PdfFile     string    `json:"pdf_file" gorm:"type:varchar(500)"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ImmigrationRegulationRequest represents immigration regulation creation request (for form-data)
type ImmigrationRegulationRequest struct {
	Title       string `form:"title" validate:"required,min=1,max=500"`
	Category    string `form:"category" validate:"required,oneof='Peraturan Presiden' 'Peraturan Pemerintah' 'Peraturan Menteri' 'Peraturan SE Dirjenim'"`
	PublishDate string `form:"publish_date" validate:"required"`
	PdfFile     string `form:"pdf_file" validate:"omitempty"`
	IsActive    *bool  `form:"is_active"`
}

// ImmigrationRegulationUpdateRequest represents immigration regulation update request (for form-data)
type ImmigrationRegulationUpdateRequest struct {
	Title       string `form:"title" validate:"omitempty,min=1,max=500"`
	Category    string `form:"category" validate:"omitempty,oneof='Peraturan Presiden' 'Peraturan Pemerintah' 'Peraturan Menteri' 'Peraturan SE Dirjenim'"`
	PublishDate string `form:"publish_date" validate:"omitempty"`
	PdfFile     string `form:"pdf_file" validate:"omitempty"`
	IsActive    *bool  `form:"is_active"`
}

// ImmigrationRegulationResponse represents immigration regulation response for client
type ImmigrationRegulationResponse struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Category    string    `json:"category"`
	PublishDate time.Time `json:"publish_date"`
	PdfFile     string    `json:"pdf_file"`
	IsActive    bool      `json:"is_active"`
}

// ImmigrationRegulationAdminResponse represents immigration regulation response for admin
type ImmigrationRegulationAdminResponse struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Category    string    `json:"category"`
	PublishDate time.Time `json:"publish_date"`
	PdfFile     string    `json:"pdf_file"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName specifies the table name for ImmigrationRegulation model
func (ImmigrationRegulation) TableName() string { return "immigration_regulations" }

// ImmigrationLawsChapter represents immigration laws chapter model
type ImmigrationLawsChapter struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ImmigrationLawsChapterRequest represents immigration laws chapter creation request
type ImmigrationLawsChapterRequest struct {
	Title string `json:"title" validate:"required,min=1,max=255"`
}

// ImmigrationLawsChapterUpdateRequest represents immigration laws chapter update request
type ImmigrationLawsChapterUpdateRequest struct {
	Title string `json:"title" validate:"required,min=1,max=255"`
}

// ImmigrationLawsChapterResponse represents immigration laws chapter response
type ImmigrationLawsChapterResponse struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Article represents article structure in immigration laws
type Article struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	IsActive *bool  `json:"is_active,omitempty"`
}

// ImmigrationLaws represents immigration laws model
type ImmigrationLaws struct {
	ID                       uint      `json:"id" gorm:"primaryKey"`
	ImmigrationLawsChapterID uint      `json:"immigration_laws_chapter_id" gorm:"not null;column:immigration_laws_chapter_id"`
	Title                    string    `json:"title" gorm:"not null"`
	Articles                 []Article `json:"articles" gorm:"type:jsonb;serializer:json"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

// ImmigrationLawsRequest represents immigration laws creation request
type ImmigrationLawsRequest struct {
	ImmigrationLawsChapterID uint      `json:"immigration_laws_chapter_id" validate:"required"`
	Title                    string    `json:"title" validate:"required,min=1,max=255"`
	Articles                 []Article `json:"articles" validate:"required,dive"`
}

// ImmigrationLawsUpdateRequest represents immigration laws update request
type ImmigrationLawsUpdateRequest struct {
	ImmigrationLawsChapterID uint      `json:"immigration_laws_chapter_id" validate:"required"`
	Title                    string    `json:"title" validate:"required,min=1,max=255"`
	Articles                 []Article `json:"articles" validate:"required,dive"`
}

// ImmigrationLawsResponse represents immigration laws response for client
type ImmigrationLawsResponse struct {
	ID                       uint      `json:"id"`
	ImmigrationLawsChapterID uint      `json:"immigration_laws_chapter_id"`
	Title                    string    `json:"title"`
	Articles                 []Article `json:"articles"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

// ImmigrationLawsAdminResponse represents immigration laws response for admin
type ImmigrationLawsAdminResponse struct {
	ID                       uint      `json:"id"`
	ImmigrationLawsChapterID uint      `json:"immigration_laws_chapter_id"`
	Title                    string    `json:"title"`
	Articles                 []Article `json:"articles"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

// TableName specifies the table name for ImmigrationLawsChapter model
func (ImmigrationLawsChapter) TableName() string { return "immigration_laws_chapter" }

// TableName specifies the table name for ImmigrationLaws model
func (ImmigrationLaws) TableName() string { return "immigration_laws" }

// ImmigrationLawsPdf represents immigration laws PDF model
type ImmigrationLawsPdf struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	PdfFile   string    `json:"pdf_file" gorm:"not null;type:varchar(500)"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ImmigrationLawsPdfRequest represents immigration laws PDF update request (for form-data)
type ImmigrationLawsPdfRequest struct {
	PdfFile string `form:"pdf_file" validate:"required"`
}

// ImmigrationLawsPdfResponse represents immigration laws PDF response
type ImmigrationLawsPdfResponse struct {
	ID      uint   `json:"id"`
	PdfFile string `json:"pdf_file"`
}

// TableName specifies the table name for ImmigrationLawsPdf model
func (ImmigrationLawsPdf) TableName() string { return "immigration_laws_pdf" }
