package services

import (
	"fmt"
	"time"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// TikTokProcessor handles processing of TikTok data from Apify
type TikTokProcessor struct {
	mediaService *MediaService
}

// NewTikTokProcessor creates a new TikTok processor
func NewTikTokProcessor(mediaService *MediaService) *TikTokProcessor {
	return &TikTokProcessor{
		mediaService: mediaService,
	}
}

// ProcessTikTokPosts processes Apify TikTok posts and converts them to our format
func (p *TikTokProcessor) ProcessTikTokPosts(apifyPosts *ApifyTikTokResponse) ([]*models.SocialPostItem, error) {
	var socialPostItems []*models.SocialPostItem

	for _, apifyPost := range *apifyPosts {
		postItem, err := p.convertApifyPostToSocialPostItem(apifyPost)
		if err != nil {
			fmt.Printf("[TikTok Processor] Error converting post %s: %v\n", apifyPost.WebVideoURL, err)
			continue
		}
		socialPostItems = append(socialPostItems, postItem)
	}

	return socialPostItems, nil
}

// convertApifyPostToSocialPostItem converts an Apify TikTok post to our SocialPostItem model
func (p *TikTokProcessor) convertApifyPostToSocialPostItem(apifyPost ApifyTikTokPost) (*models.SocialPostItem, error) {
	// Parse the timestamp
	postTime, err := time.Parse(time.RFC3339, apifyPost.CreateTimeISO)
	if err != nil {
		// Fallback to current time if parsing fails
		postTime = time.Now()
		fmt.Printf("[TikTok Processor] Warning: Failed to parse timestamp for post %s, using current time. Error: %v\n", apifyPost.WebVideoURL, err)
	}

	var videoURL string
	var images []string

	// Check if this is a slideshow post (images)
	if apifyPost.IsSlideshow && len(apifyPost.SlideshowImageLinks) > 0 {
		// Extract images from slideshowImageLinks
		for _, imageLink := range apifyPost.SlideshowImageLinks {
			if imageLink.DownloadLink != "" {
				images = append(images, imageLink.DownloadLink)
			} else if imageLink.TikTokLink != "" {
				images = append(images, imageLink.TikTokLink)
			}
		}
	} else {
		// For video posts, use cover image as the main image
		if apifyPost.VideoMeta.CoverURL != "" {
			images = append(images, apifyPost.VideoMeta.CoverURL)
		} else if apifyPost.VideoMeta.OriginalCoverURL != "" {
			images = append(images, apifyPost.VideoMeta.OriginalCoverURL)
		}
	}

	// For video posts, we don't have actual video URL from Apify, so we use the webVideoUrl
	// which is the TikTok page URL, not the actual video file
	if apifyPost.WebVideoURL != "" {
		videoURL = apifyPost.WebVideoURL
	}

	// Download and store media locally
	localImages, err := p.mediaService.DownloadAndStoreImages(images, "tiktok")
	if err != nil {
		fmt.Printf("Error downloading TikTok images for post %s: %v\n", apifyPost.ID, err)
		localImages = []string{} // Use empty array if download fails
	}

	var localVideoURL string
	if videoURL != "" {
		// For TikTok, we only store the page URL since actual video files are not accessible
		localVideoURL = videoURL // Keep the original TikTok page URL
	}

	// Create SocialPostItem
	postItem := &models.SocialPostItem{
		PostID:        apifyPost.ID, // Use the actual post ID from TikTok
		PostURL:       apifyPost.WebVideoURL,
		Caption:       apifyPost.Text,
		Images:        localImages,
		VideoURL:      localVideoURL,
		LikesCount:    apifyPost.DiggCount, // TikTok uses "diggCount" for likes
		SharesCount:   apifyPost.ShareCount,
		CommentsCount: apifyPost.CommentCount,
		ViewsCount:    apifyPost.PlayCount, // TikTok uses "playCount" for views
		PublishedAt:   postTime,
	}

	return postItem, nil
}

// GetTikTokPageURL returns the TikTok page URL for the account
func (p *TikTokProcessor) GetTikTokPageURL() string {
	// This should ideally come from a database setting or environment variable
	return "https://www.tiktok.com/@imigrasi.soekarnohatta"
}

// GetTikTokAccountID returns the TikTok account ID from database
func (p *TikTokProcessor) GetTikTokAccountID(db *gorm.DB) (uint, error) {
	var account models.SocialAccount
	err := db.Where("provider = ? AND is_active = ?", "tiktok", true).First(&account).Error
	if err != nil {
		return 0, fmt.Errorf("failed to find TikTok account: %w", err)
	}
	return account.ID, nil
}
