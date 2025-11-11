package services

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// TwitterProcessor handles processing of Twitter data from Apify
type TwitterProcessor struct {
	mediaService *MediaService
}

// NewTwitterProcessor creates a new Twitter processor
func NewTwitterProcessor(mediaService *MediaService) *TwitterProcessor {
	return &TwitterProcessor{
		mediaService: mediaService,
	}
}

// ProcessTwitterPosts processes Apify Twitter posts and converts them to our format
func (p *TwitterProcessor) ProcessTwitterPosts(apifyPosts *ApifyTwitterResponse) ([]*models.SocialPostItem, error) {
	var socialPostItems []*models.SocialPostItem

	for _, apifyPost := range *apifyPosts {
		postItem, err := p.convertApifyPostToSocialPostItem(apifyPost)
		if err != nil {
			fmt.Printf("[Twitter Processor] Error converting post %s: %v\n", apifyPost.TweetID, err)
			continue
		}
		socialPostItems = append(socialPostItems, postItem)
	}

	return socialPostItems, nil
}

// convertApifyPostToSocialPostItem converts an Apify Twitter post to our SocialPostItem model
func (p *TwitterProcessor) convertApifyPostToSocialPostItem(apifyPost ApifyTwitterPost) (*models.SocialPostItem, error) {
	// Parse the timestamp
	var postTime time.Time
	var err error

	if apifyPost.CreatedAt != "" {
		postTime, err = time.Parse(time.RubyDate, apifyPost.CreatedAt)
		if err != nil {
			// Fallback to current time if parsing fails
			postTime = time.Now()
			fmt.Printf("[Twitter Processor] Warning: Failed to parse timestamp for post %s, using current time. Error: %v\n", apifyPost.TweetID, err)
		}
	} else {
		// If CreatedAt is empty, use current time
		postTime = time.Now()
		fmt.Printf("[Twitter Processor] Warning: Empty timestamp for post %s, using current time\n", apifyPost.TweetID)
	}

	var videoURL string
	var images []string

	// Process media - handle both object and array formats
	if apifyPost.Media != nil {
		mediaData, err := p.parseMediaData(apifyPost.Media)
		if err != nil {
			fmt.Printf("[Twitter Processor] Error parsing media for post %s: %v\n", apifyPost.TweetID, err)
		} else {
			// Process photos
			for _, photo := range mediaData.Photo {
				if photo.MediaURLHTTPS != "" && !contains(images, photo.MediaURLHTTPS) {
					images = append(images, photo.MediaURLHTTPS)
				}
			}

			// Process videos
			for _, video := range mediaData.Video {
				// Get the best quality video URL
				videoURL = p.getBestVideoURL(video.Variants)

				// Add video thumbnail as image
				if video.MediaURLHTTPS != "" && !contains(images, video.MediaURLHTTPS) {
					images = append(images, video.MediaURLHTTPS)
				}
			}
		}
	}

	// Download and store media locally
	localImages, err := p.mediaService.DownloadAndStoreImages(images, "twitter")
	if err != nil {
		fmt.Printf("Error downloading Twitter images for post %s: %v\n", apifyPost.TweetID, err)
		localImages = []string{} // Use empty array if download fails
	}

	var localVideoURL string
	if videoURL != "" {
		localVideoURL, err = p.mediaService.DownloadAndStoreVideo(videoURL, "twitter")
		if err != nil {
			fmt.Printf("Error downloading Twitter video for post %s: %v\n", apifyPost.TweetID, err)
			localVideoURL = "" // Use empty string if download fails
		}
	}

	// Create SocialPostItem
	postItem := &models.SocialPostItem{
		PostID:        apifyPost.TweetID,
		PostURL:       fmt.Sprintf("https://x.com/%s/status/%s", apifyPost.Author.ScreenName, apifyPost.TweetID),
		Caption:       apifyPost.Text,
		Images:        localImages,
		VideoURL:      localVideoURL,
		LikesCount:    apifyPost.Favorites,
		SharesCount:   apifyPost.Retweets,
		CommentsCount: apifyPost.Replies,
		ViewsCount:    p.parseViewsCount(apifyPost.Views),
		PublishedAt:   postTime,
	}

	return postItem, nil
}

// getBestVideoURL selects the best quality video URL from variants
func (p *TwitterProcessor) getBestVideoURL(variants []TwitterVideoVariant) string {
	if len(variants) == 0 {
		return ""
	}

	// Filter only MP4 videos and sort by bitrate (highest first)
	var mp4Variants []TwitterVideoVariant
	for _, variant := range variants {
		if variant.ContentType == "video/mp4" {
			mp4Variants = append(mp4Variants, variant)
		}
	}

	if len(mp4Variants) == 0 {
		// If no MP4 found, return the first available URL
		return variants[0].URL
	}

	// Sort by bitrate (highest first)
	sort.Slice(mp4Variants, func(i, j int) bool {
		return mp4Variants[i].Bitrate > mp4Variants[j].Bitrate
	})

	return mp4Variants[0].URL
}

// parseMediaData parses media data from interface{} to TwitterMediaNew
func (p *TwitterProcessor) parseMediaData(media interface{}) (*TwitterMediaNew, error) {
	// Convert to JSON bytes first
	mediaBytes, err := json.Marshal(media)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal media: %v", err)
	}

	// Try to unmarshal as single TwitterMediaNew object
	var mediaObj TwitterMediaNew
	if err := json.Unmarshal(mediaBytes, &mediaObj); err == nil {
		return &mediaObj, nil
	}

	// Try to unmarshal as array of TwitterMediaNew and take the first one
	var mediaArray []TwitterMediaNew
	if err := json.Unmarshal(mediaBytes, &mediaArray); err == nil && len(mediaArray) > 0 {
		return &mediaArray[0], nil
	}

	// If both fail, return empty structure
	fmt.Printf("[Twitter Processor] Warning: Could not parse media data, using empty structure\n")
	return &TwitterMediaNew{}, nil
}

// contains checks if a string slice contains a specific string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// parseViewsCount parses views count from string to int
func (p *TwitterProcessor) parseViewsCount(views string) int {
	if views == "" {
		return 0
	}

	// Remove any non-numeric characters and parse
	var count int
	fmt.Sscanf(views, "%d", &count)
	return count
}

// GetTwitterPageURL returns the Twitter page URL for the account
func (p *TwitterProcessor) GetTwitterPageURL() string {
	// This should ideally come from a database setting or environment variable
	return "https://x.com/imigrasi_soetta"
}

// GetTwitterAccountID returns the Twitter account ID from database
func (p *TwitterProcessor) GetTwitterAccountID(db *gorm.DB) (uint, error) {
	var account models.SocialAccount
	err := db.Where("provider = ? AND is_active = ?", "twitter", true).First(&account).Error
	if err != nil {
		return 0, fmt.Errorf("failed to find Twitter account: %w", err)
	}
	return account.ID, nil
}
