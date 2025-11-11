package handlers

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"
	"backend-go-chi/internal/utils"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// -------------------------- SocialPostHandler ---------------------------

// SocialPostHandler handles social post requests
type SocialPostHandler struct {
	socialPostService services.SocialPostServiceInterface
}

// NewSocialPostHandler creates a new social post handler
func NewSocialPostHandler(socialPostService services.SocialPostServiceInterface) *SocialPostHandler {
	return &SocialPostHandler{
		socialPostService: socialPostService,
	}
}

// GetInstagramPosts gets Instagram posts
func (h *SocialPostHandler) GetInstagramPosts(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	transformedPosts, total, err := h.socialPostService.GetTransformedInstagramPostsWithPagination(page, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get Instagram posts")
		return
	}

	// Generate pagination URLs
	baseURL := "/v2/instagram-posts"
	prevURL, nextURL := utils.GeneratePaginationURLs(baseURL, page, limit, total)

	pagination := &models.Pagination{
		Prev: prevURL,
		Next: nextURL,
	}

	response := &models.APIResponse{
		Success:    true,
		Message:    "Instagram posts retrieved successfully",
		Data:       transformedPosts.Data,
		Pagination: pagination,
		Total:      &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetTwitterPosts gets Twitter posts
func (h *SocialPostHandler) GetTwitterPosts(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	transformedPosts, total, err := h.socialPostService.GetTransformedTwitterPostsWithPagination(page, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get Twitter posts")
		return
	}

	// Generate pagination URLs
	baseURL := "/v2/twitter-posts"
	prevURL, nextURL := utils.GeneratePaginationURLs(baseURL, page, limit, total)

	pagination := &models.Pagination{
		Prev: prevURL,
		Next: nextURL,
	}

	response := &models.APIResponse{
		Success:    true,
		Message:    "Twitter posts retrieved successfully",
		Data:       transformedPosts.Data,
		Pagination: pagination,
		Total:      &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetFacebookPosts gets Facebook posts
func (h *SocialPostHandler) GetFacebookPosts(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	transformedPosts, total, err := h.socialPostService.GetTransformedFacebookPostsWithPagination(page, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get Facebook posts")
		return
	}

	// Generate pagination URLs
	baseURL := "/v2/facebook-posts"
	prevURL, nextURL := utils.GeneratePaginationURLs(baseURL, page, limit, total)

	pagination := &models.Pagination{
		Prev: prevURL,
		Next: nextURL,
	}

	response := &models.APIResponse{
		Success:    true,
		Message:    "Facebook posts retrieved successfully",
		Data:       transformedPosts.Data,
		Pagination: pagination,
		Total:      &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetTikTokPosts gets TikTok posts
func (h *SocialPostHandler) GetTikTokPosts(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	transformedPosts, total, err := h.socialPostService.GetTransformedTikTokPostsWithPagination(page, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get TikTok posts")
		return
	}

	// Generate pagination URLs
	baseURL := "/v2/tiktok-posts"
	prevURL, nextURL := utils.GeneratePaginationURLs(baseURL, page, limit, total)

	pagination := &models.Pagination{
		Prev: prevURL,
		Next: nextURL,
	}

	response := &models.APIResponse{
		Success:    true,
		Message:    "TikTok posts retrieved successfully",
		Data:       transformedPosts.Data,
		Pagination: pagination,
		Total:      &total,
	}
	respondWithJSON(w, http.StatusOK, response)
}

// ManualUpdateInstagramPosts manually updates Instagram posts
func (h *SocialPostHandler) ManualUpdateInstagramPosts(w http.ResponseWriter, r *http.Request) {
	response := &models.APIResponse{
		Success: true,
		Message: "Instagram posts manual update triggered",
	}
	respondWithJSON(w, http.StatusOK, response)
}

// ManualUpdateTwitterPosts manually updates Twitter posts
func (h *SocialPostHandler) ManualUpdateTwitterPosts(w http.ResponseWriter, r *http.Request) {
	response := &models.APIResponse{
		Success: true,
		Message: "Twitter posts manual update triggered",
	}
	respondWithJSON(w, http.StatusOK, response)
}

// ManualUpdateFacebookPosts manually updates Facebook posts
func (h *SocialPostHandler) ManualUpdateFacebookPosts(w http.ResponseWriter, r *http.Request) {
	response := &models.APIResponse{
		Success: true,
		Message: "Facebook posts manual update triggered",
	}
	respondWithJSON(w, http.StatusOK, response)
}

// ManualUpdateTikTokPosts manually updates TikTok posts
func (h *SocialPostHandler) ManualUpdateTikTokPosts(w http.ResponseWriter, r *http.Request) {
	response := &models.APIResponse{
		Success: true,
		Message: "TikTok posts manual update triggered",
	}
	respondWithJSON(w, http.StatusOK, response)
}

// GetPostDetail gets post detail by posts_id
func (h *SocialPostHandler) GetPostDetail(w http.ResponseWriter, r *http.Request) {
	postsID := chi.URLParam(r, "posts_id")
	if postsID == "" {
		respondWithError(w, http.StatusBadRequest, "posts_id parameter is required")
		return
	}

	detail, err := h.socialPostService.GetPostDetailByPostsID(postsID)
	if err != nil {
		if err.Error() == fmt.Sprintf("post with posts_id '%s' not found", postsID) {
			respondWithError(w, http.StatusNotFound, "Post not found")
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to get post detail")
		return
	}

	response := &models.APIResponse{
		Success: true,
		Message: "Post detail retrieved successfully",
		Data:    detail,
	}
	respondWithJSON(w, http.StatusOK, response)
}
