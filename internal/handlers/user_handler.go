package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"encoding/json"
	"net/http"
)

// -------------------------- User Handler ---------------------------

// UserHandler handles user requests
type UserHandler struct {
	userService services.UserServiceInterface
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService services.UserServiceInterface) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// Login handles user login
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var loginReq models.UserLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if err := validate.Struct(&loginReq); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Authenticate user
	user, token, err := h.userService.Login(loginReq.Email, loginReq.Password)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}

	// Prepare response data matching the required format
	responseData := map[string]interface{}{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
		"token": token,
		"role":  user.Role,
		"image": user.Image,
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Login successful",
		Data:    responseData,
	}
	respondWithJSON(w, http.StatusOK, response)
}
