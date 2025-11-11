package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"encoding/json"
	"fmt"
)

// ------------------ SocialPost ------------------

// SocialPostServiceInterface defines social post service methods
type SocialPostServiceInterface interface {
	GetInstagramPosts(page, limit int) ([]*models.SocialPost, int64, error)
	GetTwitterPosts(page, limit int) ([]*models.SocialPost, int64, error)
	GetFacebookPosts(page, limit int) ([]*models.SocialPost, int64, error)
	GetTikTokPosts(page, limit int) ([]*models.SocialPost, int64, error)
	GetTransformedInstagramPosts(page, limit int) (*models.SocialPostTransformedResponse, error)
	GetTransformedTwitterPosts(page, limit int) (*models.SocialPostTransformedResponse, error)
	GetTransformedFacebookPosts(page, limit int) (*models.SocialPostTransformedResponse, error)
	GetTransformedTikTokPosts(page, limit int) (*models.SocialPostTransformedResponse, error)
	GetTransformedInstagramPostsWithPagination(page, limit int) (*models.SocialPostTransformedResponse, int64, error)
	GetTransformedTwitterPostsWithPagination(page, limit int) (*models.SocialPostTransformedResponse, int64, error)
	GetTransformedFacebookPostsWithPagination(page, limit int) (*models.SocialPostTransformedResponse, int64, error)
	GetTransformedTikTokPostsWithPagination(page, limit int) (*models.SocialPostTransformedResponse, int64, error)
	GetPostDetailByPostsID(postsID string) (*models.SocialPostDetailResponse, error)
	CreatePost(post *models.SocialPost) error
	UpdatePost(post *models.SocialPost) error
	DeleteOldPosts(platform string, days int) error
}

// SocialPostService implements SocialPostServiceInterface
type SocialPostService struct {
	socialPostRepo    repository.SocialPostRepositoryInterface
	socialAccountRepo repository.SocialAccountRepositoryInterface
}

// NewSocialPostService creates a new social post service
func NewSocialPostService(socialPostRepo repository.SocialPostRepositoryInterface, socialAccountRepo repository.SocialAccountRepositoryInterface) SocialPostServiceInterface {
	return &SocialPostService{
		socialPostRepo:    socialPostRepo,
		socialAccountRepo: socialAccountRepo,
	}
}

// GetInstagramPosts gets Instagram posts with pagination
func (s *SocialPostService) GetInstagramPosts(page, limit int) ([]*models.SocialPost, int64, error) {
	offset := (page - 1) * limit
	return s.socialPostRepo.GetInstagramPosts(limit, offset)
}

// GetTwitterPosts gets Twitter posts with pagination
func (s *SocialPostService) GetTwitterPosts(page, limit int) ([]*models.SocialPost, int64, error) {
	offset := (page - 1) * limit
	return s.socialPostRepo.GetTwitterPosts(limit, offset)
}

// GetFacebookPosts gets Facebook posts with pagination
func (s *SocialPostService) GetFacebookPosts(page, limit int) ([]*models.SocialPost, int64, error) {
	offset := (page - 1) * limit
	return s.socialPostRepo.GetFacebookPosts(limit, offset)
}

// GetTikTokPosts gets TikTok posts with pagination
func (s *SocialPostService) GetTikTokPosts(page, limit int) ([]*models.SocialPost, int64, error) {
	offset := (page - 1) * limit
	return s.socialPostRepo.GetTikTokPosts(limit, offset)
}

// CreatePost creates a new social post
func (s *SocialPostService) CreatePost(post *models.SocialPost) error {
	return s.socialPostRepo.Create(post)
}

// UpdatePost updates social post
func (s *SocialPostService) UpdatePost(post *models.SocialPost) error {
	return s.socialPostRepo.Update(post)
}

// DeleteOldPosts deletes old posts for a specific platform
func (s *SocialPostService) DeleteOldPosts(platform string, days int) error {
	return s.socialPostRepo.DeleteOldPosts(platform, days)
}

// GetTransformedFacebookPosts gets transformed Facebook posts
func (s *SocialPostService) GetTransformedFacebookPosts(page, limit int) (*models.SocialPostTransformedResponse, error) {
	posts, _, err := s.GetFacebookPosts(page, limit)
	if err != nil {
		return nil, err
	}

	return s.transformPostsToClientResponse(posts, "facebook")
}

// GetTransformedInstagramPosts gets transformed Instagram posts
func (s *SocialPostService) GetTransformedInstagramPosts(page, limit int) (*models.SocialPostTransformedResponse, error) {
	posts, _, err := s.GetInstagramPosts(page, limit)
	if err != nil {
		return nil, err
	}

	return s.transformPostsToClientResponse(posts, "instagram")
}

// GetTransformedTwitterPosts gets transformed Twitter posts
func (s *SocialPostService) GetTransformedTwitterPosts(page, limit int) (*models.SocialPostTransformedResponse, error) {
	posts, _, err := s.GetTwitterPosts(page, limit)
	if err != nil {
		return nil, err
	}

	return s.transformPostsToClientResponse(posts, "twitter")
}

// GetTransformedTikTokPosts gets transformed TikTok posts
func (s *SocialPostService) GetTransformedTikTokPosts(page, limit int) (*models.SocialPostTransformedResponse, error) {
	posts, _, err := s.GetTikTokPosts(page, limit)
	if err != nil {
		return nil, err
	}

	return s.transformPostsToClientResponse(posts, "tiktok")
}

// GetTransformedInstagramPostsWithPagination gets transformed Instagram posts with proper pagination
func (s *SocialPostService) GetTransformedInstagramPostsWithPagination(page, limit int) (*models.SocialPostTransformedResponse, int64, error) {
	// Get all posts from database first to count individual posts correctly
	allPosts, _, err := s.GetInstagramPosts(1, 1000) // Get all posts from DB
	if err != nil {
		return nil, 0, err
	}

	// Transform all posts to get the real count
	allTransformed, totalPosts, err := s.transformPostsToClientResponseWithPagination(allPosts, "instagram", 1, 999999)
	if err != nil {
		return nil, 0, err
	}

	// Now apply pagination to the transformed posts
	start := (page - 1) * limit
	end := start + limit

	if start >= len(allTransformed.Data) {
		return &models.SocialPostTransformedResponse{
			Data: []models.SocialPostClientResponse{},
		}, totalPosts, nil
	}

	if end > len(allTransformed.Data) {
		end = len(allTransformed.Data)
	}

	paginatedPosts := allTransformed.Data[start:end]

	return &models.SocialPostTransformedResponse{
		Data: paginatedPosts,
	}, totalPosts, nil
}

// GetTransformedTwitterPostsWithPagination gets transformed Twitter posts with proper pagination
func (s *SocialPostService) GetTransformedTwitterPostsWithPagination(page, limit int) (*models.SocialPostTransformedResponse, int64, error) {
	// Get all posts from database first to count individual posts correctly
	allPosts, _, err := s.GetTwitterPosts(1, 1000) // Get all posts from DB
	if err != nil {
		return nil, 0, err
	}

	// Transform all posts to get the real count
	allTransformed, totalPosts, err := s.transformPostsToClientResponseWithPagination(allPosts, "twitter", 1, 999999)
	if err != nil {
		return nil, 0, err
	}

	// Now apply pagination to the transformed posts
	start := (page - 1) * limit
	end := start + limit

	if start >= len(allTransformed.Data) {
		return &models.SocialPostTransformedResponse{
			Data: []models.SocialPostClientResponse{},
		}, totalPosts, nil
	}

	if end > len(allTransformed.Data) {
		end = len(allTransformed.Data)
	}

	paginatedPosts := allTransformed.Data[start:end]

	return &models.SocialPostTransformedResponse{
		Data: paginatedPosts,
	}, totalPosts, nil
}

// GetTransformedFacebookPostsWithPagination gets transformed Facebook posts with proper pagination
func (s *SocialPostService) GetTransformedFacebookPostsWithPagination(page, limit int) (*models.SocialPostTransformedResponse, int64, error) {
	// Get all posts from database first to count individual posts correctly
	allPosts, _, err := s.GetFacebookPosts(1, 1000) // Get all posts from DB
	if err != nil {
		return nil, 0, err
	}

	// Transform all posts to get the real count
	allTransformed, totalPosts, err := s.transformPostsToClientResponseWithPagination(allPosts, "facebook", 1, 999999)
	if err != nil {
		return nil, 0, err
	}

	// Now apply pagination to the transformed posts
	start := (page - 1) * limit
	end := start + limit

	if start >= len(allTransformed.Data) {
		return &models.SocialPostTransformedResponse{
			Data: []models.SocialPostClientResponse{},
		}, totalPosts, nil
	}

	if end > len(allTransformed.Data) {
		end = len(allTransformed.Data)
	}

	paginatedPosts := allTransformed.Data[start:end]

	return &models.SocialPostTransformedResponse{
		Data: paginatedPosts,
	}, totalPosts, nil
}

// GetTransformedTikTokPostsWithPagination gets transformed TikTok posts with proper pagination
func (s *SocialPostService) GetTransformedTikTokPostsWithPagination(page, limit int) (*models.SocialPostTransformedResponse, int64, error) {
	// Get all posts from database first to count individual posts correctly
	allPosts, _, err := s.GetTikTokPosts(1, 1000) // Get all posts from DB
	if err != nil {
		return nil, 0, err
	}

	// Transform all posts to get the real count
	allTransformed, totalPosts, err := s.transformPostsToClientResponseWithPagination(allPosts, "tiktok", 1, 999999)
	if err != nil {
		return nil, 0, err
	}

	// Now apply pagination to the transformed posts
	start := (page - 1) * limit
	end := start + limit

	if start >= len(allTransformed.Data) {
		return &models.SocialPostTransformedResponse{
			Data: []models.SocialPostClientResponse{},
		}, totalPosts, nil
	}

	if end > len(allTransformed.Data) {
		end = len(allTransformed.Data)
	}

	paginatedPosts := allTransformed.Data[start:end]

	return &models.SocialPostTransformedResponse{
		Data: paginatedPosts,
	}, totalPosts, nil
}

// GetPostDetailByPostsID gets post detail by posts_id from all platforms
func (s *SocialPostService) GetPostDetailByPostsID(postsID string) (*models.SocialPostDetailResponse, error) {
	// Get all social posts from all platforms
	allPosts, err := s.socialPostRepo.GetAllSocialPosts()
	if err != nil {
		return nil, fmt.Errorf("failed to get social posts: %w", err)
	}

	// Search through all posts for the matching posts_id
	for _, post := range allPosts {
		// Parse posts_content JSON
		var postsData []models.SocialPostItem
		if err := json.Unmarshal([]byte(post.PostsContent), &postsData); err != nil {
			fmt.Printf("Error parsing posts content for post ID %d: %v\n", post.ID, err)
			continue
		}

		// Search for matching posts_id in the posts array
		for _, item := range postsData {
			if item.PostID == postsID {
				// Get platform from social account
				account, err := s.socialAccountRepo.GetByID(post.SocialAccountsID)
				if err != nil {
					return nil, fmt.Errorf("failed to get social account: %w", err)
				}

				// Create detailed response
				detail := &models.SocialPostDetailResponse{
					PostsID:       item.PostID,
					PostURL:       item.PostURL,
					Caption:       item.Caption,
					Images:        item.Images,
					VideoURL:      item.VideoURL,
					LikesCount:    item.LikesCount,
					SharesCount:   item.SharesCount,
					CommentsCount: item.CommentsCount,
					ViewsCount:    item.ViewsCount,
					PublishedAt:   item.PublishedAt,
					Platform:      account.Provider,
					Hashtags:      item.Hashtags,
					Mentions:      item.Mentions,
				}

				return detail, nil
			}
		}
	}

	return nil, fmt.Errorf("post with posts_id '%s' not found", postsID)
}

func (s *SocialPostService) transformPostsToClientResponse(posts []*models.SocialPost, platform string) (*models.SocialPostTransformedResponse, error) {
	var clientPosts []models.SocialPostClientResponse

	for _, post := range posts {
		// Parse posts_content JSON
		var postsData []models.SocialPostItem
		if err := json.Unmarshal([]byte(post.PostsContent), &postsData); err != nil {
			fmt.Printf("Error parsing posts content for post ID %d: %v\n", post.ID, err)
			continue
		}

		// Transform each post item based on platform
		for _, item := range postsData {
			clientPost := models.SocialPostClientResponse{
				PostsID:  item.PostID,
				PostURL:  item.PostURL,
				Caption:  item.Caption,
				Images:   item.Images,
				VideoURL: item.VideoURL,
				Date:     item.PublishedAt,
				Hashtags: item.Hashtags,
				Mentions: item.Mentions,
			}

			// Platform-specific transformations if needed
			switch platform {
			case "facebook":
				// Facebook-specific handling - show all posts including text-only posts
			case "instagram":
				// Instagram-specific handling if needed
			case "twitter":
				// Twitter-specific handling if needed
			case "tiktok":
				// TikTok-specific handling
				if item.VideoURL == "" && len(item.Images) == 0 {
					// For TikTok, try to get video from webVideoUrl if available
					continue
				}
			}

			clientPosts = append(clientPosts, clientPost)
		}
	}

	return &models.SocialPostTransformedResponse{
		Data: clientPosts,
	}, nil
}

// transformPostsToClientResponseWithPagination transforms SocialPost array to client response format with pagination support
func (s *SocialPostService) transformPostsToClientResponseWithPagination(posts []*models.SocialPost, platform string, page, limit int) (*models.SocialPostTransformedResponse, int64, error) {
	var allClientPosts []models.SocialPostClientResponse

	for _, post := range posts {
		// Parse posts_content JSON
		var postsData []models.SocialPostItem
		if err := json.Unmarshal([]byte(post.PostsContent), &postsData); err != nil {
			fmt.Printf("Error parsing posts content for post ID %d: %v\n", post.ID, err)
			continue
		}

		// Transform each post item based on platform
		for _, item := range postsData {
			clientPost := models.SocialPostClientResponse{
				PostsID:  item.PostID,
				PostURL:  item.PostURL,
				Caption:  item.Caption,
				Images:   item.Images,
				VideoURL: item.VideoURL,
				Date:     item.PublishedAt,
				Hashtags: item.Hashtags,
				Mentions: item.Mentions,
			}

			// Platform-specific transformations if needed
			switch platform {
			case "facebook":
				// Facebook-specific handling - show all posts including text-only posts
			case "instagram":
				// Instagram-specific handling if needed
			case "twitter":
				// Twitter-specific handling if needed
			case "tiktok":
				// TikTok-specific handling
				if item.VideoURL == "" && len(item.Images) == 0 {
					// For TikTok, try to get video from webVideoUrl if available
					continue
				}
			}

			allClientPosts = append(allClientPosts, clientPost)
		}
	}

	// Calculate total
	total := int64(len(allClientPosts))

	// If this is for getting total count only (limit=999999), return all posts
	if limit >= 999999 {
		return &models.SocialPostTransformedResponse{
			Data: allClientPosts,
		}, total, nil
	}

	// Apply pagination to individual posts
	start := (page - 1) * limit
	end := start + limit

	if start >= len(allClientPosts) {
		return &models.SocialPostTransformedResponse{
			Data: []models.SocialPostClientResponse{},
		}, total, nil
	}

	if end > len(allClientPosts) {
		end = len(allClientPosts)
	}

	paginatedPosts := allClientPosts[start:end]

	return &models.SocialPostTransformedResponse{
		Data: paginatedPosts,
	}, total, nil
}
