package models

import "time"

// SatuApplicationInternship represents satu_application_internship model
type SatuApplicationInternship struct {
	ID                             uint      `json:"id" gorm:"primaryKey"`
	FullName                       string    `json:"full_name" gorm:"column:full_name;not null"`
	IDCardNumber                   string    `json:"id_card_number" gorm:"column:id_card_number;not null"`
	UniversityName                 string    `json:"university_name" gorm:"column:university_name;not null"`
	Major                          string    `json:"major" gorm:"column:major;not null"`
	Email                          string    `json:"email" gorm:"column:email;not null"`
	WhatsAppNumber                 string    `json:"whatsapp_number" gorm:"column:whatsapp_number;not null"`
	InternshipStartDate            time.Time `json:"internship_start_date" gorm:"column:internship_start_date;not null;type:date"`
	InternshipEndDate              time.Time `json:"internship_end_date" gorm:"column:internship_end_date;not null;type:date"`
	AppliedPosition                string    `json:"applied_position" gorm:"column:applied_position;not null"`
	ApplicationDate                time.Time `json:"application_date" gorm:"column:application_date;type:date;default:CURRENT_DATE"`
	Status                         string    `json:"status" gorm:"column:status;type:varchar(20);default:'pending';check:status IN ('pending', 'approved', 'rejected')"`
	Notes                          *string   `json:"notes" gorm:"column:notes;type:text"`
	KtpFilePath                    *string   `json:"ktp_file_path" gorm:"column:ktp_file_path;type:varchar(500)"`
	StudentCardFilePath            *string   `json:"student_card_file_path" gorm:"column:student_card_file_path;type:varchar(500)"`
	RecommendationLetterFilePath   *string   `json:"recommendation_letter_file_path" gorm:"column:recommendation_letter_file_path;type:varchar(500)"`
	InternshipAcceptanceLetterPath *string   `json:"internship_acceptance_letter_file_path" gorm:"column:internship_acceptance_letter_file_path;type:varchar(500)"`
	CreatedAt                      time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt                      time.Time `json:"updated_at" gorm:"column:updated_at"`
}

// SatuApplicationInternshipRequest represents internship application creation request (for form-data)
type SatuApplicationInternshipRequest struct {
	FullName                     string `form:"full_name" validate:"required,min=1,max=255"`
	IDCardNumber                 string `form:"id_card_number" validate:"required,min=1,max=50"`
	UniversityName               string `form:"university_name" validate:"required,min=1,max=255"`
	Major                        string `form:"major" validate:"required,min=1,max=255"`
	Email                        string `form:"email" validate:"required,email,max=255"`
	WhatsAppNumber               string `form:"whatsapp_number" validate:"required,min=1,max=20"`
	InternshipStartDate          string `form:"internship_start_date" validate:"required"`
	InternshipEndDate            string `form:"internship_end_date" validate:"required"`
	AppliedPosition              string `form:"applied_position" validate:"required,min=1,max=255"`
	KtpFilePath                  string `form:"ktp_file_path" validate:"omitempty"`
	StudentCardFilePath          string `form:"student_card_file_path" validate:"omitempty"`
	RecommendationLetterFilePath string `form:"recommendation_letter_file_path" validate:"omitempty"`
}

// SatuApplicationInternshipUpdateRequest represents internship application update request (for form-data)
type SatuApplicationInternshipUpdateRequest struct {
	FullName                     string `form:"full_name" validate:"omitempty,min=1,max=255"`
	IDCardNumber                 string `form:"id_card_number" validate:"omitempty,min=1,max=50"`
	UniversityName               string `form:"university_name" validate:"omitempty,min=1,max=255"`
	Major                        string `form:"major" validate:"omitempty,min=1,max=255"`
	Email                        string `form:"email" validate:"omitempty,email,max=255"`
	WhatsAppNumber               string `form:"whatsapp_number" validate:"omitempty,min=1,max=20"`
	InternshipStartDate          string `form:"internship_start_date" validate:"omitempty"`
	InternshipEndDate            string `form:"internship_end_date" validate:"omitempty"`
	AppliedPosition              string `form:"applied_position" validate:"omitempty,min=1,max=255"`
	KtpFilePath                  string `form:"ktp_file_path" validate:"omitempty"`
	StudentCardFilePath          string `form:"student_card_file_path" validate:"omitempty"`
	RecommendationLetterFilePath string `form:"recommendation_letter_file_path" validate:"omitempty"`
}

// SatuApplicationInternshipResponse represents internship application response for client
type SatuApplicationInternshipResponse struct {
	ID                             uint      `json:"id"`
	FullName                       string    `json:"full_name"`
	IDCardNumber                   string    `json:"id_card_number"`
	UniversityName                 string    `json:"university_name"`
	Major                          string    `json:"major"`
	Email                          string    `json:"email"`
	WhatsAppNumber                 string    `json:"whatsapp_number"`
	InternshipStartDate            time.Time `json:"internship_start_date"`
	InternshipEndDate              time.Time `json:"internship_end_date"`
	AppliedPosition                string    `json:"applied_position"`
	ApplicationDate                time.Time `json:"application_date"`
	Status                         string    `json:"status"`
	Notes                          *string   `json:"notes"`
	KtpFilePath                    *string   `json:"ktp_file_path"`
	StudentCardFilePath            *string   `json:"student_card_file_path"`
	RecommendationLetterFilePath   *string   `json:"recommendation_letter_file_path"`
	InternshipAcceptanceLetterPath *string   `json:"internship_acceptance_letter_file_path"`
	CreatedAt                      time.Time `json:"created_at"`
	UpdatedAt                      time.Time `json:"updated_at"`
}

// SatuApplicationInternshipAdminResponse represents internship application response for admin
type SatuApplicationInternshipAdminResponse struct {
	ID                             uint      `json:"id"`
	FullName                       string    `json:"full_name"`
	IDCardNumber                   string    `json:"id_card_number"`
	UniversityName                 string    `json:"university_name"`
	Major                          string    `json:"major"`
	Email                          string    `json:"email"`
	WhatsAppNumber                 string    `json:"whatsapp_number"`
	InternshipStartDate            time.Time `json:"internship_start_date"`
	InternshipEndDate              time.Time `json:"internship_end_date"`
	AppliedPosition                string    `json:"applied_position"`
	ApplicationDate                time.Time `json:"application_date"`
	Status                         string    `json:"status"`
	Notes                          *string   `json:"notes"`
	KtpFilePath                    *string   `json:"ktp_file_path"`
	StudentCardFilePath            *string   `json:"student_card_file_path"`
	RecommendationLetterFilePath   *string   `json:"recommendation_letter_file_path"`
	InternshipAcceptanceLetterPath *string   `json:"internship_acceptance_letter_file_path"`
	CreatedAt                      time.Time `json:"created_at"`
	UpdatedAt                      time.Time `json:"updated_at"`
}

// SatuApplicationInternshipAdminUpdateRequest represents internship application admin update request (for form-data)
type SatuApplicationInternshipAdminUpdateRequest struct {
	Status                         string `form:"status" validate:"omitempty,oneof=pending approved rejected"`
	Notes                          string `form:"notes" validate:"omitempty"`
	InternshipAcceptanceLetterPath string `form:"internship_acceptance_letter_file_path" validate:"omitempty"`
}

// TableName specifies the table name for SatuApplicationInternship model
func (SatuApplicationInternship) TableName() string {
	return "satu_application_internship"
}
