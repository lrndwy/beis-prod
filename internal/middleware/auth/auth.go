package auth

import (
	"context"
	"net/http"
	"strings"

	"backend-go-chi/internal/auth"
)

// ExternalUserClaims represents user data from external auth service
type ExternalUserClaims struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
	Image string `json:"image"`
}

// ContextKey for storing user data in context
type ContextKey string

const UserContextKey ContextKey = "user"

// AuthMiddleware validates tokens with external auth service
func AuthMiddleware(authService *auth.ExternalAuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get token from Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Authorization header required", http.StatusUnauthorized)
				return
			}

			// Check Bearer format
			tokenParts := strings.Split(authHeader, " ")
			if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
				http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
				return
			}

			tokenString := tokenParts[1]

			// Validate token with external service
			userData, err := authService.ValidateToken(tokenString)
			if err != nil {
				http.Error(w, "Invalid token: "+err.Error(), http.StatusUnauthorized)
				return
			}

			// Convert external user data to our claims format
			claims := &ExternalUserClaims{
				ID:    userData.ID,
				Name:  userData.Name,
				Email: userData.Email,
				Role:  userData.Role,
				Image: userData.Image,
			}

			// Add user info to context
			ctx := context.WithValue(r.Context(), UserContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole checks if user has required role
func RequireRole(requiredRole string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(UserContextKey).(*ExternalUserClaims)
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if claims.Role != requiredRole {
				http.Error(w, "Insufficient permissions", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireRoles checks if user has one of the required roles
func RequireRoles(requiredRoles []string) func(http.Handler) http.Handler {
	roleMap := make(map[string]bool)
	for _, role := range requiredRoles {
		roleMap[role] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(UserContextKey).(*ExternalUserClaims)
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if !roleMap[claims.Role] {
				http.Error(w, "Insufficient permissions", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// GetUserFromContext gets user claims from request context
func GetUserFromContext(ctx context.Context) (*ExternalUserClaims, bool) {
	claims, ok := ctx.Value(UserContextKey).(*ExternalUserClaims)
	return claims, ok
}
