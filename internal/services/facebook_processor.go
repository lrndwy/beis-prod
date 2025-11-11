package services

import (
	"fmt"
	"time"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// FacebookProcessor handles processing of Facebook data from Apify
type FacebookProcessor struct {
	mediaService *MediaService
}

// NewFacebookProcessor creates a new Facebook processor
func NewFacebookProcessor(mediaService *MediaService) *FacebookProcessor {
	return &FacebookProcessor{
		mediaService: mediaService,
	}
}

// ProcessFacebookPosts processes Apify Facebook posts and converts them to our format
func (p *FacebookProcessor) ProcessFacebookPosts(apifyPosts *ApifyResponse) ([]*models.SocialPostItem, error) {
	var socialPostItems []*models.SocialPostItem

	for _, apifyPost := range *apifyPosts {
		postItem, err := p.convertApifyPostToSocialPostItem(apifyPost)
		if err != nil {
			fmt.Printf("Error converting post %s: %v\n", apifyPost.PostID, err)
			continue
		}
		socialPostItems = append(socialPostItems, postItem)
	}

	return socialPostItems, nil
}

// convertApifyPostToSocialPostItem converts an Apify Facebook post to our SocialPostItem model
func (p *FacebookProcessor) convertApifyPostToSocialPostItem(apifyPost ApifyFacebookPost) (*models.SocialPostItem, error) {
	// Parse the timestamp
	postTime, err := time.Parse(time.RFC3339, apifyPost.Time)
	if err != nil {
		// Fallback to Unix timestamp if RFC3339 parsing fails
		postTime = time.Unix(apifyPost.Timestamp, 0)
	}

	// Process media to extract images and videos
	images, videoURL := p.processMedia(apifyPost.Media)

	// Download and store media locally
	localImages, err := p.mediaService.DownloadAndStoreImages(images, "facebook")
	if err != nil {
		fmt.Printf("Error downloading Facebook images for post %s: %v\n", apifyPost.PostID, err)
		localImages = []string{} // Use empty array if download fails
	}

	var localVideoURL string
	if videoURL != "" {
		localVideoURL, err = p.mediaService.DownloadAndStoreVideo(videoURL, "facebook")
		if err != nil {
			fmt.Printf("Error downloading Facebook video for post %s: %v\n", apifyPost.PostID, err)
			localVideoURL = "" // Use empty string if download fails
		}
	}

	// Create SocialPostItem
	postItem := &models.SocialPostItem{
		PostID:        apifyPost.PostID,
		PostURL:       apifyPost.URL,
		Caption:       apifyPost.Text,
		Images:        localImages,
		VideoURL:      localVideoURL,
		LikesCount:    apifyPost.Likes,
		SharesCount:   apifyPost.Shares,
		CommentsCount: 0, // Not available in Apify response
		ViewsCount:    apifyPost.ViewsCount,
		PublishedAt:   postTime,
	}

	return postItem, nil
}

// processMedia processes media array to extract images and video URL
func (p *FacebookProcessor) processMedia(media []ApifyMedia) ([]string, string) {
	var images []string
	var videoURL string

	for _, m := range media {
		switch m.TypeName {
		case "Photo":
			// Extract image URL
			if m.PhotoImage != nil && m.PhotoImage.URI != "" {
				images = append(images, m.PhotoImage.URI)
			} else if m.Image != nil && m.Image.URI != "" {
				images = append(images, m.Image.URI)
			}
		case "Video":
			// Extract video URL with quality priority: HD → SD → fallback URL
			if m.BrowserNativeHDURL != "" {
				videoURL = m.BrowserNativeHDURL
			} else if m.BrowserNativeSDURL != "" {
				videoURL = m.BrowserNativeSDURL
			} else if m.URL != "" {
				videoURL = m.URL
			}
		}
	}

	return images, videoURL
}

// GetFacebookPageURL returns the Facebook page URL for the account
func (p *FacebookProcessor) GetFacebookPageURL() string {
	return "https://www.facebook.com/imigrasi.soekarnohatta/"
}

// GetFacebookAccountID returns the Facebook account ID from database
func (p *FacebookProcessor) GetFacebookAccountID(db *gorm.DB) (uint, error) {
	var account models.SocialAccount
	err := db.Where("provider = ? AND is_active = ?", "facebook", true).First(&account).Error
	if err != nil {
		return 0, fmt.Errorf("failed to find Facebook account: %w", err)
	}
	return account.ID, nil
}
