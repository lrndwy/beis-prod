package models

import (
	"time"
)

// User represents user model (mapped to existing users table)
type User struct {
	ID                 uint       `json:"id" gorm:"primaryKey"`
	Role               string     `json:"role" gorm:"not null"`
	Name               string     `json:"name" gorm:"not null;size:50"`
	Email              string     `json:"email" gorm:"not null;uniqueIndex;size:100"`
	Phone              string     `json:"phone,omitempty" gorm:"uniqueIndex;size:15"`
	Image              string     `json:"image,omitempty"`
	Password           string     `json:"-" gorm:"not null;size:100"`
	Status             int        `json:"status" gorm:"not null"`
	LastLogin          *time.Time `json:"last_login,omitempty"`
	CreatedDate        time.Time  `json:"created_date" gorm:"not null"`
	UpdatedDate        *time.Time `json:"updated_date,omitempty"`
	ResetPasswordToken string     `json:"-" gorm:"size:255"`
}

// UserLoginRequest represents user login request
type UserLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

// UserLoginResponse represents user login response
type UserLoginResponse struct {
	User  UserResponse `json:"user"`
	Token string       `json:"token"`
}

// UserResponse represents user response (without sensitive data)
type UserResponse struct {
	ID          uint       `json:"id"`
	Role        string     `json:"role"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Phone       string     `json:"phone,omitempty"`
	Image       string     `json:"image,omitempty"`
	Status      int        `json:"status"`
	LastLogin   *time.Time `json:"last_login,omitempty"`
	CreatedDate time.Time  `json:"created_date"`
	UpdatedDate *time.Time `json:"updated_date,omitempty"`
}

// UserCreateRequest represents user creation request
type UserCreateRequest struct {
	Role     string `json:"role" validate:"required,oneof=admin user"`
	Name     string `json:"name" validate:"required,min=1,max=50"`
	Email    string `json:"email" validate:"required,email,max=100"`
	Phone    string `json:"phone" validate:"omitempty,max=15"`
	Password string `json:"password" validate:"required,min=6,max=100"`
	Status   int    `json:"status" validate:"required,oneof=0 1"`
}

// UserUpdateRequest represents user update request
type UserUpdateRequest struct {
	Role     string `json:"role" validate:"omitempty,oneof=admin user"`
	Name     string `json:"name" validate:"omitempty,min=1,max=50"`
	Email    string `json:"email" validate:"omitempty,email,max=100"`
	Phone    string `json:"phone" validate:"omitempty,max=15"`
	Password string `json:"password" validate:"omitempty,min=6,max=100"`
	Status   *int   `json:"status" validate:"omitempty,oneof=0 1"`
}

// UserChangePasswordRequest represents user change password request
type UserChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=6,max=100"`
}

// UserResetPasswordRequest represents user reset password request
type UserResetPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// UserResetPasswordConfirmRequest represents user reset password confirmation request
type UserResetPasswordConfirmRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=6,max=100"`
}

// TableName specifies the table name for User model
func (User) TableName() string {
	return "users"
}
