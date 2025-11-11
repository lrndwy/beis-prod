package models

import (
	"time"

	"gorm.io/gorm"
)

// NewsCategory represents news category model (mapped to existing news_categories table)
type NewsCategory struct {
	ID          uint       `json:"id" gorm:"primaryKey"`
	Name        string     `json:"name" gorm:"not null"`
	Slug        string     `json:"slug" gorm:"not null"`
	Type        string     `json:"type,omitempty"`
	Description string     `json:"description,omitempty"`
	CreatedDate time.Time  `json:"created_date" gorm:"not null"`
	CreatedBy   uint       `json:"created_by" gorm:"not null"`
	UpdatedDate *time.Time `json:"updated_date,omitempty"`
	UpdatedBy   *uint      `json:"updated_by,omitempty"`
}

// TableName specifies the table name for NewsCategory model
func (NewsCategory) TableName() string {
	return "news_categories"
}

// ServiceHours represents service_hours settings (only 1 row per title)
type ServiceHours struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"type:service_hours_title;uniqueIndex;not null"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	IsActive  bool      `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (ServiceHours) TableName() string { return "service_hours" }

// ServiceHoursAdminResponse for admin listing
type ServiceHoursAdminResponse struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ServiceHoursClientResponse for public listing
type ServiceHoursClientResponse struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ShortProfile represents short profile model (single data)
type ShortProfile struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"not null;default:'Profil Singkat'"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ShortProfileRequest represents short profile update request
type ShortProfileRequest struct {
	Title   string `json:"title" validate:"required,min=1"`
	Content string `json:"content" validate:"required,min=1"`
}

// ShortProfileResponse represents short profile response for client
type ShortProfileResponse struct {
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ShortProfileAdminResponse represents short profile response for admin
type ShortProfileAdminResponse struct {
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName specifies the table name for ShortProfile model
func (ShortProfile) TableName() string { return "short_profile" }

// VisionMission represents vision mission model (single data)
type VisionMission struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	Vision         string    `json:"vision" gorm:"type:text;not null"`
	Mission        string    `json:"mission" gorm:"type:text;not null"`
	Motto          string    `json:"motto" gorm:"type:text;not null"`
	ServicePromise string    `json:"service_promise" gorm:"type:text;not null"`
	Image          string    `json:"image" gorm:"type:varchar(500)"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// VisionMissionRequest represents vision mission update request (for form-data)
type VisionMissionRequest struct {
	Vision         string `form:"vision" validate:"required,min=1"`
	Mission        string `form:"mission" validate:"required,min=1"`
	Motto          string `form:"motto" validate:"required,min=1"`
	ServicePromise string `form:"service_promise" validate:"required,min=1"`
	Image          string `form:"image" validate:"omitempty"`
}

// VisionMissionResponse represents vision mission response for client
type VisionMissionResponse struct {
	Vision         string    `json:"vision"`
	Mission        string    `json:"mission"`
	Motto          string    `json:"motto"`
	ServicePromise string    `json:"service_promise"`
	Image          string    `json:"image"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// VisionMissionAdminResponse represents vision mission response for admin
type VisionMissionAdminResponse struct {
	Vision         string    `json:"vision"`
	Mission        string    `json:"mission"`
	Motto          string    `json:"motto"`
	ServicePromise string    `json:"service_promise"`
	Image          string    `json:"image"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// TableName specifies the table name for VisionMission model
func (VisionMission) TableName() string { return "vision_mission" }

// WorkingArea represents working area model (single data)
type WorkingArea struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	FirstContent  string    `json:"first_content" gorm:"type:text;not null"`
	SecondContent string    `json:"second_content" gorm:"type:text;not null"`
	ThirdContent  string    `json:"third_content" gorm:"type:text;not null"`
	FourthContent string    `json:"fourth_content" gorm:"type:text;not null"`
	FifthContent  string    `json:"fifth_content" gorm:"type:text;not null"`
	ImageContent  string    `json:"image_content" gorm:"type:varchar(255)"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// WorkingAreaRequest represents working area update request
type WorkingAreaRequest struct {
	FirstContent  string `form:"first_content" validate:"required,min=1"`
	SecondContent string `form:"second_content" validate:"required,min=1"`
	ThirdContent  string `form:"third_content" validate:"required,min=1"`
	FourthContent string `form:"fourth_content" validate:"required,min=1"`
	FifthContent  string `form:"fifth_content" validate:"required,min=1"`
	ImageContent  string `form:"image_content" validate:"omitempty"`
}

// WorkingAreaResponse represents working area response for client
type WorkingAreaResponse struct {
	FirstContent  string    `json:"first_content"`
	SecondContent string    `json:"second_content"`
	ThirdContent  string    `json:"third_content"`
	FourthContent string    `json:"fourth_content"`
	FifthContent  string    `json:"fifth_content"`
	ImageContent  string    `json:"image_content"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// WorkingAreaAdminResponse represents working area response for admin
type WorkingAreaAdminResponse struct {
	FirstContent  string    `json:"first_content"`
	SecondContent string    `json:"second_content"`
	ThirdContent  string    `json:"third_content"`
	FourthContent string    `json:"fourth_content"`
	FifthContent  string    `json:"fifth_content"`
	ImageContent  string    `json:"image_content"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName specifies the table name for WorkingArea model
func (WorkingArea) TableName() string { return "working_area" }

// PageSection represents page section model
type PageSection struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	Name       string         `json:"name" gorm:"not null"`
	Key        string         `json:"key" gorm:"uniqueIndex;not null"`
	OrderIndex int            `json:"order_index" gorm:"not null;default:0"`
	IsActive   bool           `json:"is_active" gorm:"default:true"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

// PageSectionRequest represents page section update request
type PageSectionRequest struct {
	Name       string `json:"name" validate:"omitempty,min=1,max=255"`
	Key        string `json:"key" validate:"omitempty,min=1,max=100"`
	OrderIndex *int   `json:"order_index" validate:"omitempty,min=0"`
	IsActive   *bool  `json:"is_active" validate:"omitempty"`
}

// PageSectionResponse represents page section response for client
type PageSectionResponse struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	Key        string `json:"key"`
	OrderIndex int    `json:"order_index"`
}

// PageSectionAdminResponse represents page section response for admin
type PageSectionAdminResponse struct {
	ID         uint      `json:"id"`
	Name       string    `json:"name"`
	Key        string    `json:"key"`
	OrderIndex int       `json:"order_index"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// TableName specifies the table name for PageSection model
func (PageSection) TableName() string {
	return "page_sections"
}

// Menu represents menu model for hierarchical menu management
type Menu struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Title     string         `json:"title" gorm:"not null"`
	ParentID  *uint          `json:"parent_id" gorm:"index"`
	Position  int            `json:"position" gorm:"not null;default:0"`
	URL       *string        `json:"url"`
	IsActive  bool           `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Parent   *Menu  `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children []Menu `json:"children,omitempty" gorm:"foreignKey:ParentID"`
}

// MenuRequest represents menu creation/update request
type MenuRequest struct {
	Title    string `json:"title" validate:"required,min=1,max=255"`
	ParentID *uint  `json:"parent_id" validate:"omitempty"`
	Position int    `json:"position" validate:"omitempty,min=0"`
	URL      string `json:"url" validate:"omitempty,max=500"`
	IsActive *bool  `json:"is_active" validate:"omitempty"`
}

// MenuUpdateRequest represents menu update request
type MenuUpdateRequest struct {
	Title    string `json:"title" validate:"omitempty,min=1,max=255"`
	ParentID *uint  `json:"parent_id"` // ParentID bisa null untuk menu utama, tidak ada validasi required
	Position *int   `json:"position" validate:"omitempty,min=0"`
	URL      string `json:"url" validate:"omitempty,max=500"`
	IsActive *bool  `json:"is_active" validate:"omitempty"`
}

// MenuResponse represents menu response for client (nested structure)
type MenuResponse struct {
	ID       uint           `json:"id"`
	Title    string         `json:"title"`
	Position int            `json:"position"`
	URL      *string        `json:"url"`
	Children []MenuResponse `json:"children"`
}

// MenuAdminResponse represents menu response for admin (includes is_active)
type MenuAdminResponse struct {
	ID       uint                `json:"id"`
	Title    string              `json:"title"`
	Position int                 `json:"position"`
	URL      *string             `json:"url"`
	IsActive bool                `json:"is_active"`
	Children []MenuAdminResponse `json:"children"`
}

// MenuReorderRequest represents menu reorder request
type MenuReorderRequest struct {
	ID       uint  `json:"id" validate:"required"`
	ParentID *uint `json:"parent_id"` // ParentID bisa null untuk menu utama, tidak ada validasi required
	Position int   `json:"position" validate:"required,min=0"`
}

// TableName specifies the table name for Menu model
func (Menu) TableName() string { return "menus" }

// MenuFooter represents footer menu model (flat, no hierarchy)
type MenuFooter struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"not null"`
	URL       string    `json:"url" gorm:"not null"`
	Position  int       `json:"position" gorm:"not null;default:0"`
	IsActive  bool      `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName specifies the table name for MenuFooter model
func (MenuFooter) TableName() string { return "menus_footer" }

// MenuFooterClientResponse represents response for client
type MenuFooterClientResponse struct {
	ID       uint   `json:"id"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}

// MenuFooterAdminResponse represents response for admin
type MenuFooterAdminResponse struct {
	ID       uint   `json:"id"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Position int    `json:"position"`
	IsActive bool   `json:"is_active"`
}

// MenuFooterRequest for create
type MenuFooterRequest struct {
	Title    string `json:"title" validate:"required,min=1,max=255"`
	URL      string `json:"url" validate:"required,max=500"`
	Position int    `json:"position" validate:"required,min=0"`
	IsActive bool   `json:"is_active" validate:"required"`
}

// MenuFooterUpdateRequest for update
type MenuFooterUpdateRequest struct {
	Title    string `json:"title" validate:"omitempty,min=1,max=255"`
	URL      string `json:"url" validate:"omitempty,max=500"`
	Position *int   `json:"position" validate:"omitempty,min=0"`
	IsActive *bool  `json:"is_active" validate:"omitempty"`
}

// MenuFooterReorderRequest for batch reorder
type MenuFooterReorderRequest struct {
	ID       uint `json:"id" validate:"required"`
	Position int  `json:"position" validate:"required,min=0"`
}

// MenuLink represents footer social/external links
type MenuLink struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"not null"`
	URL       string    `json:"url" gorm:"not null"`
	Position  int       `json:"position" gorm:"not null;default:0"`
	IsActive  bool      `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (MenuLink) TableName() string { return "menus_links" }

type MenuLinkClientResponse struct {
	ID       uint   `json:"id"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}

type MenuLinkAdminResponse struct {
	ID       uint   `json:"id"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Position int    `json:"position"`
	IsActive bool   `json:"is_active"`
}

type MenuLinkRequest struct {
	Title    string `json:"title" validate:"required,min=1,max=255"`
	URL      string `json:"url" validate:"required,max=500"`
	Position int    `json:"position" validate:"required,min=0"`
	IsActive bool   `json:"is_active" validate:"required"`
}

type MenuLinkUpdateRequest struct {
	Title    string `json:"title" validate:"omitempty,min=1,max=255"`
	URL      string `json:"url" validate:"omitempty,max=500"`
	Position *int   `json:"position" validate:"omitempty,min=0"`
	IsActive *bool  `json:"is_active" validate:"omitempty"`
}

type MenuLinkReorderRequest struct {
	ID       uint `json:"id" validate:"required"`
	Position int  `json:"position" validate:"required,min=0"`
}

// Page represents pages model
type Page struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	PageTitle string    `json:"page_title" gorm:"not null"`
	PageType  int       `json:"page_type" gorm:"not null"`
	Content   *string   `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PageResponse represents page response for client and admin
type PageResponse struct {
	ID        uint      `json:"id"`
	PageTitle string    `json:"page_title"`
	PageType  int       `json:"page_type"`
	Content   *string   `json:"content,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PageUpdateRequest represents page update request
type PageUpdateRequest struct {
	PageTitle string `json:"page_title" validate:"required,min=1,max=255"`
	PageType  int    `json:"page_type" validate:"required,min=1"`
	Content   string `json:"content" validate:"omitempty"`
}

// TableName specifies the table name for Page model
func (Page) TableName() string { return "pages" }

// History represents timeline/history content
type History struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	Title         string    `json:"title" gorm:"not null"`
	TimelineTitle string    `json:"timeline_title"`
	Content       *string   `json:"content"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (History) TableName() string { return "history" }

type HistoryRequest struct {
	Title         string `json:"title" validate:"required,min=1,max=255"`
	TimelineTitle string `json:"timeline_title" validate:"omitempty,max=255"`
	Content       string `json:"content" validate:"omitempty"`
}

type HistoryUpdateRequest struct {
	Title         string `json:"title" validate:"required,min=1,max=255"`
	TimelineTitle string `json:"timeline_title" validate:"omitempty,max=255"`
	Content       string `json:"content" validate:"omitempty"`
}

type HistoryResponse struct {
	ID            uint      `json:"id"`
	Title         string    `json:"title"`
	TimelineTitle string    `json:"timeline_title"`
	Content       *string   `json:"content"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// IntegrationSystem represents single data for integration system settings
type IntegrationSystem struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"not null;default:'sistem integrasi'"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (IntegrationSystem) TableName() string { return "integration_system" }

// IntegrationSystemResponse for client/admin GET endpoints
type IntegrationSystemResponse struct {
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// IntegrationSystemUpdateRequest for admin PUT
type IntegrationSystemUpdateRequest struct {
	Title   string `json:"title" validate:"omitempty,min=1,max=255"`
	Content string `json:"content" validate:"required"`
}

// HeadOffice represents head_office table
type HeadOffice struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Year      string    `json:"year" gorm:"not null"`
	HeadName  string    `json:"head_name" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (HeadOffice) TableName() string { return "head_office" }

// HeadOfficeRequest for create/update
type HeadOfficeRequest struct {
	Year     string `json:"year" validate:"required,min=1,max=100"`
	HeadName string `json:"head_name" validate:"required,min=1,max=255"`
}

// ServiceAnnouncement represents service announcement model (single data)
type ServiceAnnouncement struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	PdfFile   string    `json:"pdf_file" gorm:"type:text"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ServiceAnnouncementRequest represents service announcement update request (for form-data)
type ServiceAnnouncementRequest struct {
	Content string `form:"content" validate:"required,min=1"`
	PdfFile string `form:"pdf_file" validate:"omitempty"`
}

// ServiceAnnouncementResponse represents service announcement response for client
type ServiceAnnouncementResponse struct {
	Content   string    `json:"content"`
	PdfFile   string    `json:"pdf_file"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ServiceAnnouncementAdminResponse represents service announcement response for admin
type ServiceAnnouncementAdminResponse struct {
	Content   string    `json:"content"`
	PdfFile   string    `json:"pdf_file"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName specifies the table name for ServiceAnnouncement model
func (ServiceAnnouncement) TableName() string { return "service_announcement" }

// ImmigrationComplex represents immigration complex model (single data)
type ImmigrationComplex struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Filled    int       `json:"filled" gorm:"not null"`
	Empty     int       `json:"empty" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ImmigrationComplexRequest represents immigration complex update request
type ImmigrationComplexRequest struct {
	Filled int `json:"filled" validate:"required"`
	Empty  int `json:"empty" validate:"required"`
}

// ImmigrationComplexResponse represents immigration complex response for client
type ImmigrationComplexResponse struct {
	Filled    int       `json:"filled"`
	Empty     int       `json:"empty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ImmigrationComplexAdminResponse represents immigration complex response for admin
type ImmigrationComplexAdminResponse struct {
	Filled    int       `json:"filled"`
	Empty     int       `json:"empty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName specifies the table name for ImmigrationComplex model
func (ImmigrationComplex) TableName() string { return "immigration_complex" }
