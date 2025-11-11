package models

import "time"

// SatuKainStatus represents the status of a satu kain request
type SatuKainStatus string

const (
	SatuKainStatusPending SatuKainStatus = "pending"
	SatuKainStatusDone    SatuKainStatus = "done"
)

// SatuKain represents satu_kain model
type SatuKain struct {
	ID                    uint           `json:"id" gorm:"primaryKey"`
	FullName              string         `json:"full_name" gorm:"column:full_name;not null"`
	Company               string         `json:"company" gorm:"column:company"`
	Position              string         `json:"position" gorm:"column:position"`
	Email                 string         `json:"email" gorm:"column:email"`
	WhatsAppNumber        string         `json:"whatsapp_number" gorm:"column:whatsapp_number"`
	Reason                string         `json:"reason" gorm:"column:reason;type:text"`
	CompanyAddress        string         `json:"company_address" gorm:"column:company_address;type:text"`
	KtpFilePath           string         `json:"ktp_file_path" gorm:"column:ktp_file_path;type:varchar(500)"`
	RequestLetterFilePath string         `json:"request_letter_file_path" gorm:"column:request_letter_file_path;type:varchar(500)"`
	KainLetterFilePath    *string        `json:"kain_letter_file_path" gorm:"column:kain_letter_file_path;type:varchar(500)"`
	Status                SatuKainStatus `json:"status" gorm:"column:status;type:varchar(20);default:'pending'"`
	CreatedAt             time.Time      `json:"created_at" gorm:"column:created_at"`
	UpdatedAt             time.Time      `json:"updated_at" gorm:"column:updated_at"`
}

// SatuKainRequest represents satu_kain creation request (for form-data)
type SatuKainRequest struct {
	FullName              string `form:"full_name" validate:"required,min=1,max=255"`
	Company               string `form:"company" validate:"omitempty,max=255"`
	Position              string `form:"position" validate:"omitempty,max=255"`
	Email                 string `form:"email" validate:"omitempty,email,max=255"`
	WhatsAppNumber        string `form:"whatsapp_number" validate:"omitempty,max=50"`
	Reason                string `form:"reason" validate:"omitempty"`
	CompanyAddress        string `form:"company_address" validate:"omitempty"`
	KtpFilePath           string `form:"ktp_file_path" validate:"omitempty"`
	RequestLetterFilePath string `form:"request_letter_file_path" validate:"omitempty"`
}

// SatuKainUpdateRequest represents satu_kain update request (for form-data)
type SatuKainUpdateRequest struct {
	KainLetterFilePath string `form:"kain_letter_file_path" validate:"omitempty"`
}

// SatuKainResponse represents satu_kain response for client
type SatuKainResponse struct {
	ID                    uint           `json:"id"`
	FullName              string         `json:"full_name"`
	Company               string         `json:"company"`
	Position              string         `json:"position"`
	Email                 string         `json:"email"`
	WhatsAppNumber        string         `json:"whatsapp_number"`
	Reason                string         `json:"reason"`
	CompanyAddress        string         `json:"company_address"`
	KtpFilePath           string         `json:"ktp_file_path"`
	RequestLetterFilePath string         `json:"request_letter_file_path"`
	KainLetterFilePath    *string        `json:"kain_letter_file_path"`
	Status                SatuKainStatus `json:"status"`
	CreatedAt             time.Time      `json:"created_at"`
	UpdatedAt             time.Time      `json:"updated_at"`
}

// SatuKainAdminResponse represents satu_kain response for admin
type SatuKainAdminResponse struct {
	ID                    uint           `json:"id"`
	FullName              string         `json:"full_name"`
	Company               string         `json:"company"`
	Position              string         `json:"position"`
	Email                 string         `json:"email"`
	WhatsAppNumber        string         `json:"whatsapp_number"`
	Reason                string         `json:"reason"`
	CompanyAddress        string         `json:"company_address"`
	KtpFilePath           string         `json:"ktp_file_path"`
	RequestLetterFilePath string         `json:"request_letter_file_path"`
	KainLetterFilePath    *string        `json:"kain_letter_file_path"`
	Status                SatuKainStatus `json:"status"`
	CreatedAt             time.Time      `json:"created_at"`
	UpdatedAt             time.Time      `json:"updated_at"`
}

// TableName specifies the table name for SatuKain model
func (SatuKain) TableName() string {
	return "satu_kain"
}
