package models

import "time"

// PublicService represents public_service model
type PublicService struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title" gorm:"column:title;not null;size:255"`
	Category    string    `json:"category" gorm:"column:category;size:100;check:category IN ('Warga Negara Indonesia', 'Warga Negara Asing')"`
	SubCategory string    `json:"sub_category" gorm:"column:sub_category;size:255"`
	Slug        string    `json:"slug" gorm:"column:slug;uniqueIndex;size:255"`
	IsPublished bool      `json:"is_published" gorm:"column:is_published;default:true"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"column:updated_at"`
}

// PublicServiceSection represents public_service_section model
type PublicServiceSection struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	ParentID    uint      `json:"parent_id" gorm:"column:parent_id;not null;constraint:OnDelete:CASCADE"`
	Title       string    `json:"title" gorm:"column:title;not null;size:255"`
	Description string    `json:"description" gorm:"column:description;not null;type:text"`
	OrderIndex  int       `json:"order_index" gorm:"column:order_index;default:0"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"column:updated_at"`

	// Association
	PublicService PublicService `json:"-" gorm:"foreignKey:ParentID;references:ID"`
}

// PublicServiceClientListResponse represents public_service list response for client
type PublicServiceClientListResponse struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	SubCategory string `json:"sub_category"`
}

// PublicServiceClientDetailResponse represents public_service detail response for client
type PublicServiceClientDetailResponse struct {
	ID          uint                   `json:"id"`
	Title       string                 `json:"title"`
	Category    string                 `json:"category"`
	SubCategory string                 `json:"sub_category"`
	Slug        string                 `json:"slug"`
	Sections    []PublicServiceSection `json:"sections"`
}

// PublicServiceAdminListResponse represents public_service list response for admin
type PublicServiceAdminListResponse struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Category    string    `json:"category"`
	SubCategory string    `json:"sub_category"`
	Slug        string    `json:"slug"`
	IsPublished bool      `json:"is_published"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// PublicServiceAdminDetailResponse represents public_service detail response for admin
type PublicServiceAdminDetailResponse struct {
	ID          uint                   `json:"id"`
	Title       string                 `json:"title"`
	Category    string                 `json:"category"`
	SubCategory string                 `json:"sub_category"`
	Slug        string                 `json:"slug"`
	IsPublished bool                   `json:"is_published"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	Sections    []PublicServiceSection `json:"sections"`
}

// PublicServiceRequest represents public_service creation/update request
type PublicServiceRequest struct {
	Title       string `json:"title" validate:"required,min=1,max=255"`
	Category    string `json:"category" validate:"required,categoryValidator"`
	SubCategory string `json:"sub_category" validate:"omitempty,max=255"`
	Slug        string `json:"slug" validate:"omitempty,max=255"`
	IsPublished *bool  `json:"is_published"`
}

// PublicServiceSectionRequest represents public_service_section creation/update request
type PublicServiceSectionRequest struct {
	ParentID    uint   `json:"parent_id" validate:"required"`
	Title       string `json:"title" validate:"required,min=1,max=255"`
	Description string `json:"description" validate:"required,min=1"`
	OrderIndex  *int   `json:"order_index"`
}

// PublicServiceSectionResponse represents public_service_section response
type PublicServiceSectionResponse struct {
	ID          uint      `json:"id"`
	ParentID    uint      `json:"parent_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	OrderIndex  int       `json:"order_index"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName specifies the table name for PublicService model
func (PublicService) TableName() string {
	return "public_service"
}

// TableName specifies the table name for PublicServiceSection model
func (PublicServiceSection) TableName() string {
	return "public_service_section"
}
