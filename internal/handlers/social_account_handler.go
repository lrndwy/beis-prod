package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// -------------------------- SocialAccountHandler ---------------------------

// SocialAccountHandler handles social account requests
type SocialAccountHandler struct {
	socialAccountService services.SocialAccountServiceInterface
}

// NewSocialAccountHandler creates a new social account handler
func NewSocialAccountHandler(socialAccountService services.SocialAccountServiceInterface) *SocialAccountHandler {
	return &SocialAccountHandler{
		socialAccountService: socialAccountService,
	}
}

// GetSocialAccounts gets all social accounts
func (h *SocialAccountHandler) GetSocialAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := h.socialAccountService.GetSocialAccounts()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get social accounts")
		return
	}

	total := int64(len(accounts))
	response := &models.APIResponse{
		Success: true,
		Message: "Social accounts retrieved successfully",
		Data:    accounts,
		Total:   &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetAccounts gets all social accounts (alias for GetSocialAccounts)
func (h *SocialAccountHandler) GetAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := h.socialAccountService.GetAccounts()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get social accounts")
		return
	}

	total := int64(len(accounts))
	response := &models.APIResponse{
		Success: true,
		Message: "Social accounts retrieved successfully",
		Data:    accounts,
		Total:   &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// UpdateSocialAccount updates social account
func (h *SocialAccountHandler) UpdateSocialAccount(w http.ResponseWriter, r *http.Request) {
	accountIDStr := chi.URLParam(r, "id")
	accountID, err := strconv.ParseUint(accountIDStr, 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid account ID")
		return
	}

	var account models.SocialAccount
	if err := json.NewDecoder(r.Body).Decode(&account); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	account.ID = uint(accountID)

	if err := validate.Struct(&account); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	if err := h.socialAccountService.UpdateSocialAccount(&account); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update social account")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Social account updated successfully",
		Data:    account,
	}
	respondWithJSON(w, http.StatusOK, response)
}
