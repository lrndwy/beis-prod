package models

import (
	"time"
)

// SocialAccount represents social account model
type SocialAccount struct {
	ID           uint       `json:"id" gorm:"primaryKey"`
	Provider     string     `json:"provider" gorm:"not null;check:provider IN ('twitter', 'tiktok', 'instagram', 'facebook')"`
	Username     string     `json:"username" gorm:"not null"`
	DisplayName  string     `json:"display_name" gorm:"not null"`
	LastSyncedAt *time.Time `json:"last_synced_at"`
	IsActive     bool       `json:"is_active" gorm:"default:true"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	// Relations
	Posts []SocialPost `json:"posts,omitempty" gorm:"foreignKey:SocialAccountsID"`
}

// SocialPost represents social post model (Optimized: 1 record per platform)
type SocialPost struct {
	ID               uint      `json:"id" gorm:"primaryKey"`
	SocialAccountsID uint      `json:"social_accounts_id" gorm:"not null"`
	PostsContent     string    `json:"posts_content" gorm:"type:jsonb;not null"`
	UpdatedAt        time.Time `json:"updated_at"`

	// Relations
	SocialAccount SocialAccount `json:"-" gorm:"foreignKey:SocialAccountsID"`
}

// SocialPostItem represents individual post within posts_content array
type SocialPostItem struct {
	PostID        string    `json:"posts_id"` // Changed from post_id to posts_id
	PostURL       string    `json:"post_url"`
	Caption       string    `json:"caption"`
	Images        []string  `json:"images"`
	VideoURL      string    `json:"video_url"`
	LikesCount    int       `json:"likes_count"`
	SharesCount   int       `json:"shares_count"`
	CommentsCount int       `json:"comments_count"`
	ViewsCount    int       `json:"views_count"`
	PublishedAt   time.Time `json:"published_at"`
	Hashtags      []string  `json:"hashtags,omitempty"` // For Instagram hashtags
	Mentions      []string  `json:"mentions,omitempty"` // For Instagram mentions
}

// SocialPostsSettings represents social posts settings model
type SocialPostsSettings struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	IntervalTime int       `json:"interval_time" gorm:"not null;default:6"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// SocialAccountRequest represents social account creation/update request
type SocialAccountRequest struct {
	Provider    string `json:"provider" validate:"required,oneof=twitter tiktok instagram facebook"`
	Username    string `json:"username" validate:"required,min=1,max=255"`
	DisplayName string `json:"display_name" validate:"required,min=1,max=255"`
	IsActive    *bool  `json:"is_active" validate:"omitempty"`
}

// SocialPostRequest represents social post creation/update request
type SocialPostRequest struct {
	SocialAccountsID uint   `json:"social_accounts_id" validate:"required"`
	PostsContent     string `json:"posts_content" validate:"omitempty"`
}

// SocialPostsSettingsRequest represents social posts settings update request
type SocialPostsSettingsRequest struct {
	IntervalTime int `json:"interval_time" validate:"required,min=1,max=24"`
}

// SocialAccountResponse represents social account response for client
type SocialAccountResponse struct {
	ID          uint      `json:"id"`
	Provider    string    `json:"provider"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SocialPostResponse represents social post response for client
type SocialPostResponse struct {
	ID               uint      `json:"id"`
	SocialAccountsID uint      `json:"social_accounts_id"`
	PostsContent     string    `json:"posts_content"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// SocialPostClientResponse represents social post response for client with parsed content
type SocialPostClientResponse struct {
	PostsID  string    `json:"posts_id,omitempty"` // Include posts_id
	PostURL  string    `json:"post_url"`
	Caption  string    `json:"caption"`
	Images   []string  `json:"images"`
	VideoURL string    `json:"videoUrl"`
	Date     time.Time `json:"date"`
	Hashtags []string  `json:"hashtags,omitempty"` // For Instagram hashtags
	Mentions []string  `json:"mentions,omitempty"` // For Instagram mentions
}

// SocialPostTransformedResponse represents transformed social posts response
type SocialPostTransformedResponse struct {
	Data []SocialPostClientResponse `json:"data"`
}

// SocialPostDetailResponse represents individual social post detail response
type SocialPostDetailResponse struct {
	PostsID       string    `json:"posts_id"`
	PostURL       string    `json:"post_url"`
	Caption       string    `json:"caption"`
	Images        []string  `json:"images"`
	VideoURL      string    `json:"video_url"`
	LikesCount    int       `json:"likes_count"`
	SharesCount   int       `json:"shares_count"`
	CommentsCount int       `json:"comments_count"`
	ViewsCount    int       `json:"views_count"`
	PublishedAt   time.Time `json:"published_at"`
	Platform      string    `json:"platform"`
	Hashtags      []string  `json:"hashtags,omitempty"` // For Instagram hashtags
	Mentions      []string  `json:"mentions,omitempty"` // For Instagram mentions
}

// SocialPostsSettingsResponse represents social posts settings response for client
type SocialPostsSettingsResponse struct {
	ID           uint      `json:"id"`
	IntervalTime int       `json:"interval_time"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName specifies the table name for SocialAccount model
func (SocialAccount) TableName() string {
	return "social_accounts"
}

// TableName specifies the table name for SocialPost model
func (SocialPost) TableName() string {
	return "social_posts"
}

// TableName specifies the table name for SocialPostsSettings model
func (SocialPostsSettings) TableName() string {
	return "social_posts_settings"
}
