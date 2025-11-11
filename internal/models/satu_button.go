package models

import "time"

// SatuButton represents satu_button model
type SatuButton struct {
	ID                uint      `json:"id" gorm:"primaryKey"`
	Nama              string    `json:"nama" gorm:"column:nama;not null"`
	Email             string    `json:"email" gorm:"column:email"`
	WhatsAppNumber    string    `json:"whatsapp_number" gorm:"column:whatsapp_number"`
	ApplicationDate   time.Time `json:"application_date" gorm:"column:application_date;type:date"`
	IntendedRecipient string    `json:"intended_recipient" gorm:"column:intended_recipient"`
	KtpFilePath       string    `json:"ktp_file_path" gorm:"column:ktp_file_path;type:varchar(500)"`
	NeedsNotes        string    `json:"needs_notes" gorm:"column:needs_notes;type:text"`
	Origin            string    `json:"origin" gorm:"column:origin;type:varchar(255)"`
	Address           string    `json:"address" gorm:"column:address;type:varchar(512)"`
	CreatedAt         time.Time `json:"created_at" gorm:"column:created_at"`
}

// SatuButtonRequest represents satu_button creation request (for form-data)
type SatuButtonRequest struct {
	Nama              string `form:"nama" validate:"required,min=1,max=255"`
	Email             string `form:"email" validate:"omitempty,email,max=255"`
	WhatsAppNumber    string `form:"whatsapp_number" validate:"omitempty,max=20"`
	ApplicationDate   string `form:"application_date" validate:"required"`
	IntendedRecipient string `form:"intended_recipient" validate:"omitempty,max=255"`
	KtpFilePath       string `form:"ktp_file_path" validate:"omitempty"`
	NeedsNotes        string `form:"needs_notes" validate:"omitempty"`
	Origin            string `form:"origin" validate:"omitempty,max=255"`
	Address           string `form:"address" validate:"omitempty,max=512"`
}

// SatuButtonResponse represents satu_button response for client
type SatuButtonResponse struct {
	ID                uint      `json:"id"`
	Nama              string    `json:"nama"`
	Email             string    `json:"email"`
	WhatsAppNumber    string    `json:"whatsapp_number"`
	ApplicationDate   time.Time `json:"application_date"`
	IntendedRecipient string    `json:"intended_recipient"`
	KtpFilePath       string    `json:"ktp_file_path"`
	NeedsNotes        string    `json:"needs_notes"`
	Origin            string    `json:"origin"`
	Address           string    `json:"address"`
	CreatedAt         time.Time `json:"created_at"`
}

// SatuButtonAdminResponse represents satu_button response for admin
type SatuButtonAdminResponse struct {
	ID                uint      `json:"id"`
	Nama              string    `json:"nama"`
	Email             string    `json:"email"`
	WhatsAppNumber    string    `json:"whatsapp_number"`
	ApplicationDate   time.Time `json:"application_date"`
	IntendedRecipient string    `json:"intended_recipient"`
	KtpFilePath       string    `json:"ktp_file_path"`
	NeedsNotes        string    `json:"needs_notes"`
	Origin            string    `json:"origin"`
	Address           string    `json:"address"`
	CreatedAt         time.Time `json:"created_at"`
}

// TableName specifies the table name for SatuButton model
func (SatuButton) TableName() string {
	return "satu_button"
}
