package router

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	authMiddleware "backend-go-chi/internal/middleware/auth"
)

// setupAuthRoutes mengatur semua authentication routes
func setupAuthRoutes(r chi.Router, deps *RouterDependencies) {
	// Authentication endpoints
	r.Post("/auth/login", deps.UserHandler.Login)
}

// setupProtectedRoutes mengatur semua protected routes (memerlukan autentikasi)
func setupProtectedRoutes(r chi.Router, deps *RouterDependencies) {
	// Protected routes (menggunakan external authentication)
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware.AuthMiddleware(deps.ExternalAuthService))

		// Test endpoint untuk external auth (protected version)
		r.Get("/external-auth-test", func(w http.ResponseWriter, r *http.Request) {
			// Get user from context
			user, ok := authMiddleware.GetUserFromContext(r.Context())
			if !ok {
				http.Error(w, "User not found in context", http.StatusInternalServerError)
				return
			}

			response := map[string]interface{}{
				"message": "External auth successful",
				"version": "v2",
				"user": map[string]interface{}{
					"id":    user.ID,
					"name":  user.Name,
					"email": user.Email,
					"role":  user.Role,
				},
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})

		// Admin routes akan ditambahkan di setupAdminRoutes
		setupAdminRoutes(r, deps)
	})
}
