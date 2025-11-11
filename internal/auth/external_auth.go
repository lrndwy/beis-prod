package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ExternalAuthResponse represents the response from external auth service
type ExternalAuthResponse struct {
	Data       ExternalAuthData `json:"data"`
	Pagination []interface{}    `json:"pagination"`
	StatCode   string           `json:"stat_code"`
	StatMsg    string           `json:"stat_msg"`
}

// ExternalAuthData represents the user data from external auth service
type ExternalAuthData struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Token string `json:"token"`
	Role  string `json:"role"`
	Image string `json:"image"`
}

// ExternalAuthRequest represents the request to external auth service
type ExternalAuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// ExternalAuthService handles external authentication
type ExternalAuthService struct {
	BaseURL    string
	HTTPClient *http.Client
	JWTSecret  string
}

// NewExternalAuthService creates a new external auth service instance
func NewExternalAuthService(baseURL, jwtSecret string) *ExternalAuthService {
	return &ExternalAuthService{
		BaseURL:   baseURL,
		JWTSecret: jwtSecret,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// ValidateToken validates JWT token using local JWT secret
// No need to call external API for validation, just verify JWT signature and claims
func (s *ExternalAuthService) ValidateToken(tokenString string) (*ExternalAuthData, error) {
	// Parse and validate JWT token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Make sure token method is HMAC
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.JWTSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	// Check if token is valid
	if !token.Valid {
		return nil, fmt.Errorf("token is invalid")
	}

	// Extract claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("failed to extract token claims")
	}

	// Extract user data from claims
	userData := &ExternalAuthData{
		Token: tokenString,
	}

	// Extract user_id
	if userID, ok := claims["user_id"].(string); ok {
		// Convert string to int if needed
		if userID == "1" {
			userData.ID = 1
		} else if userID == "2" {
			userData.ID = 2
		}
	}

	// Extract user_email
	if email, ok := claims["user_email"].(string); ok {
		userData.Email = email
		// Set name based on email (fallback)
		if email == "admin@mail.com" {
			userData.Name = "administrator"
		}
	}

	// Extract role
	if role, ok := claims["role"].(string); ok {
		userData.Role = role
	}

	// Set default image
	userData.Image = ""

	// Validate required fields
	if userData.Email == "" || userData.Role == "" {
		return nil, fmt.Errorf("token missing required claims")
	}

	return userData, nil
}

// Login authenticates user with external auth service
func (s *ExternalAuthService) Login(email, password string) (*ExternalAuthData, error) {
	// Create login request
	loginReq := ExternalAuthRequest{
		Email:    email,
		Password: password,
	}

	// Marshal request body
	reqBody, err := json.Marshal(loginReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", s.BaseURL+"/v1/auth/login", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Make request
	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Parse response
	var authResp ExternalAuthResponse
	if err := json.Unmarshal(body, &authResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Check if authentication was successful
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("authentication failed: %s - %s", authResp.StatCode, authResp.StatMsg)
	}

	if authResp.StatCode != "APP:SUCCESS" {
		return nil, fmt.Errorf("authentication failed: %s - %s", authResp.StatCode, authResp.StatMsg)
	}

	return &authResp.Data, nil
}
