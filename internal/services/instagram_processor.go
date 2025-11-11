package services

import (
	"fmt"
	"time"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// InstagramProcessor handles processing of Instagram data from Apify
type InstagramProcessor struct {
	mediaService *MediaService
}

// NewInstagramProcessor creates a new Instagram processor
func NewInstagramProcessor(mediaService *MediaService) *InstagramProcessor {
	return &InstagramProcessor{
		mediaService: mediaService,
	}
}

// ProcessInstagramPosts processes Apify Instagram posts and converts them to our format
func (p *InstagramProcessor) ProcessInstagramPosts(apifyPosts *ApifyInstagramResponse) ([]*models.SocialPostItem, error) {
	var socialPostItems []*models.SocialPostItem

	for _, apifyPost := range *apifyPosts {
		postItem, err := p.convertApifyPostToSocialPostItem(apifyPost)
		if err != nil {
			fmt.Printf("[Instagram Provider] Error converting post %s: %v\n", apifyPost.ID, err)
			continue
		}
		socialPostItems = append(socialPostItems, postItem)
	}

	return socialPostItems, nil
}

// convertApifyPostToSocialPostItem converts an Apify Instagram post to our SocialPostItem model
func (p *InstagramProcessor) convertApifyPostToSocialPostItem(apifyPost ApifyInstagramPost) (*models.SocialPostItem, error) {
	// Parse the timestamp
	postTime, err := time.Parse(time.RFC3339, apifyPost.Timestamp)
	if err != nil {
		// Fallback to current time if parsing fails
		postTime = time.Now()
	}

	// Process media to extract images and videos
	images, videoURL := p.processMedia(apifyPost)

	// Download and store media locally
	localImages, err := p.mediaService.DownloadAndStoreImages(images, "instagram")
	if err != nil {
		fmt.Printf("Error downloading Instagram images for post %s: %v\n", apifyPost.ID, err)
		localImages = []string{} // Use empty array if download fails
	}

	var localVideoURL string
	if videoURL != "" {
		localVideoURL, err = p.mediaService.DownloadAndStoreVideo(videoURL, "instagram")
		if err != nil {
			fmt.Printf("Error downloading Instagram video for post %s: %v\n", apifyPost.ID, err)
			localVideoURL = "" // Use empty string if download fails
		}
	}

	// Create SocialPostItem
	postItem := &models.SocialPostItem{
		PostID:        apifyPost.ID,
		PostURL:       apifyPost.URL,
		Caption:       apifyPost.Caption,
		Images:        localImages,
		VideoURL:      localVideoURL,
		LikesCount:    apifyPost.LikesCount,
		SharesCount:   0, // Not available in Instagram response
		CommentsCount: apifyPost.CommentsCount,
		ViewsCount:    0, // Not available in Instagram response
		PublishedAt:   postTime,
		Hashtags:      apifyPost.Hashtags, // Add hashtags from Apify response
		Mentions:      apifyPost.Mentions, // Add mentions from Apify response
	}

	return postItem, nil
}

// processMedia processes Instagram post to extract images and video URL
func (p *InstagramProcessor) processMedia(apifyPost ApifyInstagramPost) ([]string, string) {
	var images []string
	var videoURL string

	// Add images from the images array
	images = append(images, apifyPost.Images...)

	// Check if it's a video post and extract video URL
	if apifyPost.Type == "Video" && apifyPost.VideoURL != "" {
		videoURL = apifyPost.VideoURL
	}

	return images, videoURL
}

// GetInstagramPageURL returns the Instagram page URL for the account
func (p *InstagramProcessor) GetInstagramPageURL() string {
	return "https://www.instagram.com/imigrasi.soekarnohatta/"
}

// GetInstagramAccountID returns the Instagram account ID from database
func (p *InstagramProcessor) GetInstagramAccountID(db *gorm.DB) (uint, error) {
	var account models.SocialAccount
	err := db.Where("provider = ? AND is_active = ?", "instagram", true).First(&account).Error
	if err != nil {
		return 0, fmt.Errorf("failed to find Instagram account: %w", err)
	}
	return account.ID, nil
}
