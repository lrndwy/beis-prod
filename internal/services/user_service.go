package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// ------------------ User ------------------

// UserServiceInterface defines user service methods
type UserServiceInterface interface {
	Login(email, password string) (*models.User, string, error)
	ValidateToken(tokenString string) (*models.User, error)
}

// UserService implements UserServiceInterface
type UserService struct {
	userRepo  repository.UserRepositoryInterface
	jwtSecret string
}

// NewUserService creates a new user service
func NewUserService(userRepo repository.UserRepositoryInterface, jwtSecret string) UserServiceInterface {
	return &UserService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
	}
}

// Login authenticates user and returns JWT token
func (s *UserService) Login(email, password string) (*models.User, string, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, "", fmt.Errorf("invalid credentials")
	}

	// Check user status
	if user.Status != 1 {
		return nil, "", fmt.Errorf("user account is inactive")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, "", fmt.Errorf("invalid credentials")
	}

	// Generate JWT token
	token, err := s.generateJWTToken(user)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate token")
	}

	// Update last login
	now := time.Now()
	user.LastLogin = &now

	return user, token, nil
}

// ValidateToken validates JWT token and returns user
func (s *UserService) ValidateToken(tokenString string) (*models.User, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("token is invalid")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("failed to extract token claims")
	}

	// Extract user ID
	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		return nil, fmt.Errorf("invalid user_id in token")
	}
	userID := uint(userIDFloat)

	// Get user from database
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Check user status
	if user.Status != 1 {
		return nil, fmt.Errorf("user account is inactive")
	}

	return user, nil
}

// generateJWTToken generates JWT token for user
func (s *UserService) generateJWTToken(user *models.User) (string, error) {
	// Set token expiration (30 days)
	expirationTime := time.Now().Add(30 * 24 * time.Hour)

	// Create claims
	claims := jwt.MapClaims{
		"user_id":    user.ID,
		"user_code":  "",
		"user_email": user.Email,
		"role":       user.Role,
		"exp":        expirationTime.Unix(),
		"iss":        fmt.Sprintf("%d", user.ID),
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign token
	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
